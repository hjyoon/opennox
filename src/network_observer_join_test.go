package opennox

import (
	"bytes"
	"errors"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

const observerJoinChildEnv = "OPENNOX_TEST_OBSERVER_JOIN_CHILD"

func TestObserverReplacementReleasesLiveSeat(t *testing.T) {
	if os.Getenv(observerJoinChildEnv) == "" {
		// Disconnecting a player updates the game's process-wide legacy state.
		cmd := exec.Command(os.Args[0], "-test.run=^TestObserverReplacementReleasesLiveSeat$", "-test.timeout=15s")
		cmd.Env = append(os.Environ(), observerJoinChildEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("observer replacement: %v\n%s", err, out)
		}
		return
	}

	handles.Init()
	t.Cleanup(handles.Release)
	world := NewServer(nil, nil, strman.New())
	t.Cleanup(world.Close)
	t.Cleanup(world.Server.Close)
	noxServer = world
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeChat | noxflags.GameClanLadder)
	legacy.SetActiveGameSettingsIndex_62F17C(0)
	gameSettingsRecord_416590(0).GameFlags = uint16(noxflags.GameClanLadder | noxflags.GameModeChat)
	*getServerSettings() = server.Settings{
		PrivateTeamLimit:         2,
		PrivateObserverLimit:     2,
		AllowObserverReplacement: [4]byte{0, 0, 0, 0x80},
		RestrictedPingMin:        [2]byte{0xff, 0xff},
		RestrictedPingMax:        [2]byte{0xff, 0xff},
	}
	remoteLimit := 2
	world.NetStr.GetMaxPlayers = func() int { return 1 + remoteLimit }
	world.NetStr.Xor = false

	probeSocket, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero})
	if err != nil {
		t.Fatal(err)
	}
	port := probeSocket.LocalAddr().(*net.UDPAddr).Port
	if err := probeSocket.Close(); err != nil {
		t.Fatal(err)
	}
	var accepted []ntype.PlayerInd
	var joinRequests int
	options := &netstr.Options{
		Port:       port,
		Max:        3,
		BufferSize: 2048,
		OnJoin: func(request *noxnet.MsgServerTryJoin, atCapacity bool, hasAcceptedPeer func(ntype.PlayerInd) bool) netmsg.Message {
			joinRequests++
			return world.checkGameJoin_553607(request, atCapacity, hasAcceptedPeer)
		},
		OnReceive: func(peer netlib.StreamID, packet []byte) int {
			if netmsg.Op(packet[0]) == netmsg.MSG_CLIENT_ACCEPT {
				accepted = append(accepted, peer.Player())
			}
			return len(packet)
		},
	}
	listener, err := world.NetStr.Listen(options)
	if err != nil {
		t.Fatal(err)
	}
	pollListener := func() {
		world.NetStr.Update()
		listener.RecvLoop(false)
	}
	dial := func() error {
		streams := netstr.NewStreams(nil)
		streams.Xor = false
		streams.Sleep = func(time.Duration) {
			pollListener()
			time.Sleep(time.Millisecond)
		}
		conn, err := streams.NewClient(&netstr.Options{BufferSize: 2048})
		if err != nil {
			return err
		}
		t.Cleanup(func() { _ = conn.Close() })
		before := len(accepted)
		if err := conn.Dial("127.0.0.1", options.Port, 0, &PlayerOpts{}); err != nil {
			return err
		}
		for deadline := time.Now().Add(2 * time.Second); len(accepted) == before && time.Now().Before(deadline); {
			pollListener()
			streams.Update()
			time.Sleep(time.Millisecond)
		}
		return nil
	}
	for _, slot := range []ntype.PlayerInd{0, 1} {
		if err := dial(); err != nil {
			t.Fatal(err)
		}
		if len(accepted) != int(slot)+1 || accepted[slot] != slot {
			t.Fatalf("accepted slots %v, expected slot %d next", accepted, slot)
		}
		player := world.Players.ResetInd(slot)
		player.Active = 1
		player.StatusFlags = server.PlayerStatusObserver
		player.PlayerUnit = &server.Object{
			NetCode:    uint32(slot) + 1,
			ObjClass:   object.ClassPlayer,
			UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: player}),
		}
	}

	// The first observer's transport is already closed while its record still
	// exists. The second observer occupies the one remaining remote seat.
	world.NetStr.ConnByPlayerInd(0).SendServerClose()
	remoteLimit = 1
	request := &noxnet.MsgServerTryJoin{PlayerName: "Local player", Version: uint32(NOX_CLIENT_VERS_CODE), PrivateTeamID: 4}
	requestWire, err := netmsg.Append([]byte{0, 0x36}, request)
	if err != nil {
		t.Fatal(err)
	}
	clientSocket, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = clientSocket.Close() })
	serverAddress := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: options.Port}
	tryJoin := func(reply ...byte) {
		t.Helper()
		before := joinRequests
		if _, err := clientSocket.WriteToUDP(requestWire, serverAddress); err != nil {
			t.Fatal(err)
		}
		for deadline := time.Now().Add(2 * time.Second); joinRequests == before && time.Now().Before(deadline); {
			pollListener()
			time.Sleep(time.Millisecond)
		}
		if joinRequests == before {
			t.Fatal("listener did not receive the join request")
		}
		if err := clientSocket.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatal(err)
		}
		var buf [32]byte
		n, from, err := clientSocket.ReadFromUDP(buf[:])
		want := append([]byte{0, 0x36}, reply...)
		if err != nil || from.Port != options.Port || !bytes.Equal(buf[:n], want) {
			t.Fatalf("try join reply %x from %v, error %v, want %x", buf[:n], from, err, want)
		}
	}
	tryJoin(byte(netmsg.MSG_SERVER_JOIN_FAIL))
	if world.Players.ByInd(1).IsActive() || world.NetStr.ConnByPlayerInd(1) != nil {
		t.Fatal("the connected observer still occupies the seat")
	}
	if !world.Players.ByInd(0).IsActive() {
		t.Fatal("the replacement acted on the inactive transport's player record")
	}
	tryJoin(byte(netmsg.MSG_SERVER_JOIN_OK))
	if err := dial(); err != nil || len(accepted) != 3 || accepted[2] != 0 {
		t.Fatalf("client did not take the released seat: accepted %v, error %v", accepted, err)
	}
	world.Players.ByInd(0).StatusFlags = 0
	disconnected := world.Players.ResetInd(1)
	disconnected.Active = 1
	disconnected.StatusFlags = server.PlayerStatusObserver
	tryJoin(byte(netmsg.MSG_SERVER_ERROR), byte(noxnet.ErrFull))
	var full *netstr.ConnectFailErr
	if err := dial(); !errors.As(err, &full) || full.Code != -18 || len(accepted) != 3 {
		t.Fatalf("listener admitted beyond the room's capacity: accepted %v, error %v", accepted, err)
	}
}
