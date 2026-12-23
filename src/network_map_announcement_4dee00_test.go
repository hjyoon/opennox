package opennox

import (
	"bytes"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapAnnouncementDrainsByUnitOwnerAndKeepsQueueStorage4DEE00(t *testing.T) {
	oldFlags := noxflags.GetGame()
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	legacy.SetConnectionMode_43AF50(2)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})

	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Server.Close)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	const host = server.HostPlayerIndex
	const queue = netlist.ServerMessageQueue
	const frame, checksum = 0x80456789, 0x10293847
	s.SetFrame(frame)
	missingUnit := s.Players.ResetInd(1)
	rosterSlot := s.Players.ResetInd(2)
	for _, index := range []ntype.PlayerInd{7, 8, host} {
		player := s.Players.ResetInd(index)
		unit, update := playerObjectTestUnit518C30(server.PlayerState0)
		update.Player = player
		player.GoldVal = 1
		if index == 7 {
			// The first unit comes from slot 2 and its own record points to slot 7.
			rosterSlot.PlayerUnit = unit
		} else {
			player.PlayerUnit = unit
		}
	}
	previous := []byte{0x27, 0x34, 0x12}
	for _, index := range []ntype.PlayerInd{1, 2, 7, 8, host} {
		if !s.NetList.AddToMsgListCli(index, queue, previous) {
			t.Fatalf("failed to stage a packet for slot %d", index)
		}
	}
	announcement := mapAnnouncementPacket_4DEE00("so_lod.map", checksum, frame)
	var reported []int
	s.NetSendPacketXxx = func(recipient int, _ []byte, _ *server.Object, _, _ int) int {
		reported = append(reported, recipient)
		pending := s.NetList.ByInd(ntype.PlayerInd(recipient), queue)
		if pending.Count() != 2 || pending.Size() != len(previous)+len(announcement) {
			t.Fatalf("slot %d should already hold its prior message and map at self-report time", recipient)
		}
		return 1
	}

	s.announceMapToPlayers_4DEE00("so_lod.map", checksum)
	if want := []int{7, 8, host}; !slices.Equal(reported, want) {
		t.Fatalf("self-report order = %v, want %v", reported, want)
	}
	for _, index := range []ntype.PlayerInd{missingUnit.PlayerIndex(), rosterSlot.PlayerIndex()} {
		if got := s.NetList.CopyPacketsA(index, queue); !bytes.Equal(got, previous) {
			t.Fatalf("slot %d queue = %x, want its prior packet %x", index, got, previous)
		}
	}
	playerObject := []byte{0xc3, 0x45, 0x23, 0x34, 0x12, 0x0a, 0, 0x0b, 0, 0x40, 0xff, 0x04}
	wantHost := slices.Concat(previous, announcement[:], playerObject)
	if got := s.NetList.CopyPacketsA(host, queue); !bytes.Equal(got, wantHost) {
		t.Fatalf("local batch = %x, want %x", got, wantHost)
	}
	for _, index := range []ntype.PlayerInd{7, 8} {
		if s.NetList.ByInd(index, queue).Count() != 0 {
			t.Fatalf("remote slot %d still has queued messages after sending", index)
		}
		remaining := make([]byte, len(netlist.PacketBuffer{})-len(wantHost))
		if !s.NetList.AddToMsgListCli(index, queue, remaining) || s.NetList.AddToMsgListCli(index, queue, []byte{0x27}) {
			t.Fatalf("remote slot %d reused storage before the queue reset", index)
		}
	}
}

func TestExplicitServerMessageFlushResetsAfterMissingConnection4DDDC0(t *testing.T) {
	oldClient := noxflags.HasGame(noxflags.GameClient)
	noxflags.SetGame(noxflags.GameClient)
	t.Cleanup(func() {
		if !oldClient {
			noxflags.UnsetGame(noxflags.GameClient)
		}
	})

	const remote, local = 6, server.HostPlayerIndex
	const queue = netlist.ServerMessageQueue
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	s := &server.Server{NetList: list, NetStr: new(netstr.Streams)}
	packet := make([]byte, 0x7f0)
	if !list.AddToMsgListCli(remote, queue, packet) || !list.AddToMsgListCli(local, queue, packet) {
		t.Fatal("failed to stage the ordinary queues")
	}
	s.FlushPlayerServerMessages_4DDDC0(local)
	if list.ByInd(local, queue).Size() != len(packet) {
		t.Fatal("explicit flush consumed the local host's messages")
	}
	s.FlushPlayerServerMessages_4DDDC0(remote)
	if list.ByInd(remote, queue).Size() != 0 || !list.AddToMsgListCli(remote, queue, packet) {
		t.Fatal("explicit remote flush should drain the queue and allow its storage to be reused")
	}
}
