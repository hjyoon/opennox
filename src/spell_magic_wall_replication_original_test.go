package opennox

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004FF7B0, 004FF990, and 004FF900 produce the recorded payloads.
// The receiver runs the 0048EA70 dispatcher with the original wall grid.
//
//go:embed testdata/magic_wall_replication_original.json
var magicWallReplicationOriginal []byte

type magicWallOriginalReplicationStep struct {
	Name      string
	Operation string
	Player    byte
	Status    uint32
	Record    int
	Masks     [2]uint32
	Packets   []magicWallOriginalPacket
}

type magicWallOriginalClientFrame struct {
	Advances []int
	Walls    [2][]byte
}

type magicWallOriginalReplicationFixture struct {
	Base     []byte
	Active   [2][]byte
	Steps    []magicWallOriginalReplicationStep
	WideSlot []magicWallOriginalReplicationStep
	Clients  []struct {
		Player int
		Frames []magicWallOriginalClientFrame
	}
	Disconnected magicWallOriginalClientFrame
	Reloaded     struct {
		Packet      []byte
		PacketAfter []byte
		Create      [2]int
		Advances    []int
		Wall        []byte
	}
}

func loadMagicWallReplicationFixture(t *testing.T) magicWallOriginalReplicationFixture {
	t.Helper()
	var fixture magicWallOriginalReplicationFixture
	if err := json.Unmarshal(magicWallReplicationOriginal, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Steps) != 9 || len(fixture.WideSlot) != 2 || len(fixture.Clients) != 2 {
		t.Fatal("incomplete original replication fixture")
	}
	return fixture
}

func TestMagicWallReplicationAgainstGAMEEXE(t *testing.T) {
	fixture := loadMagicWallReplicationFixture(t)
	s, walls := newMagicWallFixtureServer(t)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })
	previousConnected := legacy.ClientConnectionWord_43C700()
	t.Cleanup(func() { legacy.SwapClientConnectionWord_69B828(previousConnected) })

	var record [2]server.MagicWall
	var grid [2]image.Point
	for i, fields := range fixture.Active {
		grid[i] = image.Pt(int(fields[5]), int(fields[6]))
		installMagicWallFixture(t, s, grid[i], fields)
		record[i].Wall = s.Walls.GetWallAtGrid(grid[i])
	}
	record[0].OverlaysExistingWall = 1
	record[0].RestoreTileIndex, record[0].RestoreDirection, record[0].RestoreVariation =
		fixture.Base[1], fixture.Base[0], fixture.Base[2]
	record[0].Next = &record[1]
	walls.activeMagicWalls_75396C = &record[0]

	var packets []magicWallOriginalPacket
	s.NetSendPacketXxx = func(player int, payload []byte, related *server.Object, remove, sequence int) int {
		if related != nil || remove != 1 || sequence != server.ImportantPacketUnsequenced {
			t.Errorf("queue arguments = %p/%d/%d", related, remove, sequence)
		}
		packets = append(packets, magicWallOriginalPacket{Player: player, Data: bytes.Clone(payload)})
		return 0 // The delivery bit is set even when the queue reports failure.
	}
	replaySteps := func(steps []magicWallOriginalReplicationStep) [][]magicWallOriginalPacket {
		t.Helper()
		transmissions := make([][]magicWallOriginalPacket, 0, len(steps))
		for _, step := range steps {
			packets = nil
			switch step.Operation {
			case "replicate":
				walls.replicateMagicWallsToPlayer_4FF7B0(&server.Player{PlayerInd: step.Player, StatusFlags: step.Status})
			case "clear":
				walls.clearMagicWallRecipientBits_4FF990(uint32(1) << step.Player)
			case "expire":
				walls.sendMagicWallRestoreOrRemove_4FF900(&record[step.Record])
			default:
				t.Fatalf("unknown operation %q", step.Operation)
			}
			gotMasks := [2]uint32{record[0].ReplicatedPlayers, record[1].ReplicatedPlayers}
			if gotMasks != step.Masks || !slices.EqualFunc(packets, step.Packets, func(a, b magicWallOriginalPacket) bool {
				return a.Player == b.Player && bytes.Equal(a.Data, b.Data)
			}) {
				t.Errorf("%s got masks %#x and packets %v, want %#x and %v", step.Name, gotMasks, packets, step.Masks, step.Packets)
			}
			transmissions = append(transmissions, packets)
		}
		return transmissions
	}
	transmissions := replaySteps(fixture.Steps)
	record[0].ReplicatedPlayers, record[1].ReplicatedPlayers = 0, 0
	replaySteps(fixture.WideSlot)

	verifyFrame := func(t *testing.T, client *Client, payload []byte, want magicWallOriginalClientFrame) {
		t.Helper()
		if len(payload) != 0 {
			if len(want.Advances) == 0 || want.Advances[len(want.Advances)-1] != len(payload) {
				t.Fatalf("packet length %d, original consumed offsets %v", len(payload), want.Advances)
			}
			if got := client.receiveClientDatagram_48EA70(server.HostPlayerIndex, payload); got != 1 {
				t.Fatalf("datagram was rejected: % x", payload)
			}
		}
		for i, pos := range grid {
			got := magicWallFixtureBytes(client.srv.Walls.GetWallAtGrid(pos))
			if !bytes.Equal(got, want.Walls[i]) {
				t.Errorf("wall at %v = %v, want %v", pos, got, want.Walls[i])
			}
		}
	}
	for _, replay := range fixture.Clients {
		t.Run(fmt.Sprintf("recipient_%d", replay.Player), func(t *testing.T) {
			remote, _ := newMagicWallFixtureServer(t)
			client := &Client{srv: remote}
			legacy.SwapClientConnectionWord_69B828(1)
			installMagicWallFixture(t, remote, grid[0], fixture.Base)
			for i, step := range fixture.Steps {
				t.Run(step.Name, func(t *testing.T) {
					if step.Operation == "clear" && int(step.Player) == replay.Player {
						remote.Walls.Reset()
						installMagicWallFixture(t, remote, grid[0], fixture.Base)
					}
					var payload []byte
					for _, packet := range transmissions[i] {
						if packet.Player == replay.Player {
							payload = append(payload, packet.Data...)
						}
					}
					verifyFrame(t, client, payload, replay.Frames[i])
				})
			}
		})
	}
	t.Run("disconnected", func(t *testing.T) {
		remote, _ := newMagicWallFixtureServer(t)
		installMagicWallFixture(t, remote, grid[0], fixture.Base)
		var payload []byte
		for _, packet := range transmissions[0] {
			payload = append(payload, packet.Data...)
		}
		legacy.SwapClientConnectionWord_69B828(0)
		verifyFrame(t, &Client{srv: remote}, payload, fixture.Disconnected)
	})
}

func TestMagicWallReceiveReadsLiveDatagramAgainstGAMEEXE(t *testing.T) {
	fixture := loadMagicWallReplicationFixture(t)
	sample := fixture.Reloaded
	s, _ := newMagicWallFixtureServer(t)
	packet := bytes.Clone(sample.Packet)
	start := image.Pt(int(packet[4]), int(packet[5]))
	destination := image.Pt(sample.Create[0], sample.Create[1])
	hooks := wallStateHooks48EA70{
		connected: func() bool { return true },
		wallAtGrid: func(pos image.Point) *server.Wall {
			if pos != start {
				t.Fatalf("lookup coordinates = %v, want %v", pos, start)
			}
			wallTile := s.Walls.GetWallAtGrid(pos)
			copy(packet[4:6], sample.PacketAfter[4:6])
			return wallTile
		},
		createAtGrid: func(pos image.Point) *server.Wall {
			if pos != destination {
				t.Fatalf("create coordinates = %v, want %v", pos, destination)
			}
			wallTile := s.Walls.CreateAtGrid(pos)
			copy(packet[1:4], sample.PacketAfter[1:4])
			return wallTile
		},
	}
	if got := handleWallStateNative48EA70(netmsg.MSG_CHANGE_OR_ADD_WALL_MAGIC, packet, hooks); got != sample.Advances[0] {
		t.Fatalf("consumed = %d, want %v", got, sample.Advances)
	}
	if got := magicWallFixtureBytes(s.Walls.GetWallAtGrid(destination)); !bytes.Equal(got, sample.Wall) {
		t.Fatalf("new wall: %v, want %v", got, sample.Wall)
	}
}
