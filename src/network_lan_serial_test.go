package opennox

import (
	"bytes"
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
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

func TestLANSerialAdmissionAcrossReconnect(t *testing.T) {
	const child = "OPENNOX_TEST_LAN_SERIAL_CHILD"
	if os.Getenv(child) == "" {
		// Both player departure and the connection mode update legacy globals.
		cmd := exec.Command(os.Args[0], "-test.run=^TestLANSerialAdmissionAcrossReconnect$", "-test.timeout=15s")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("LAN reconnect: %v\n%s", err, out)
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
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameModeArena)
	legacy.SetConnectionMode_43AF50(0)
	*getServerSettings() = server.Settings{
		RestrictedPingMin: [2]byte{0xff, 0xff},
		RestrictedPingMax: [2]byte{0xff, 0xff},
	}
	world.NetStr.GetMaxPlayers = func() int { return 3 }
	world.NetStr.Xor = false

	probe, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero})
	if err != nil {
		t.Fatal(err)
	}
	port := probe.LocalAddr().(*net.UDPAddr).Port
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	var accepted int
	options := &netstr.Options{
		Port: port, Max: 3, BufferSize: 2048, OnJoin: world.checkGameJoin_553607,
		OnReceive: func(peer netlib.StreamID, packet []byte) int {
			switch netmsg.Op(packet[0]) {
			case netmsg.MSG_CLIENT_ACCEPT:
				var playerOptions PlayerOpts
				if err := playerOptions.UnmarshalBinary(packet[1:]); err != nil {
					t.Fatal(err)
				}
				accepted++
				player := world.Players.ResetInd(peer.Player())
				player.SetSerial(playerOptions.Serial)
				player.JoinFlags = playerOptions.JoinFlags
				player.NetCodeVal = uint32(accepted)
				player.PlayerUnit = &server.Object{
					NetCode:    player.NetCodeVal,
					ObjClass:   object.ClassPlayer,
					UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: player}),
				}
			case netmsg.MSG_CLIENT_CLOSE_ACK:
				world.processClientPacket_51BAD0(peer.Player(), packet)
			}
			return len(packet)
		},
	}
	listener, err := world.NetStr.Listen(options)
	if err != nil {
		t.Fatal(err)
	}
	poll := func() {
		world.NetStr.Update()
		listener.RecvLoop(false)
	}

	const serial = "S000000000000000000001"
	endpoint := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: options.Port}
	lobbySocket, err := net.DialUDP("udp4", nil, endpoint)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lobbySocket.Close() })
	request := &noxnet.MsgServerTryJoin{PlayerName: "LAN Player", Serial: serial, Version: uint32(NOX_CLIENT_VERS_CODE)}
	wire, err := netmsg.Append([]byte{0, 0x36}, request)
	if err != nil {
		t.Fatal(err)
	}
	tryJoin := func(reply ...byte) {
		t.Helper()
		if _, err := lobbySocket.Write(wire); err != nil {
			t.Fatal(err)
		}
		want := append([]byte{0, 0x36}, reply...)
		var buf [32]byte
		for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
			poll()
			if err := lobbySocket.SetReadDeadline(time.Now().Add(5 * time.Millisecond)); err != nil {
				t.Fatal(err)
			}
			n, err := lobbySocket.Read(buf[:])
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			if err != nil || !bytes.Equal(buf[:n], want) {
				t.Fatalf("join reply %x, want %x: %v", buf[:n], want, err)
			}
			return
		}
		t.Fatal("listener did not reply to the LAN join request")
	}

	for attempt := 1; attempt <= 2; attempt++ {
		tryJoin(byte(netmsg.MSG_SERVER_JOIN_OK))
		streams := netstr.NewStreams(nil)
		streams.Xor = false
		streams.Sleep = func(time.Duration) {
			poll()
			time.Sleep(time.Millisecond)
		}
		conn, err := streams.NewClient(&netstr.Options{BufferSize: 2048})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		if err := conn.Dial("127.0.0.1", options.Port, 0, &PlayerOpts{Serial: serial}); err != nil {
			t.Fatal(err)
		}
		for deadline := time.Now().Add(2 * time.Second); accepted < attempt && time.Now().Before(deadline); {
			poll()
			streams.Update()
			time.Sleep(time.Millisecond)
		}
		if accepted != attempt {
			t.Fatalf("connection %d did not complete acceptance", attempt)
		}
		tryJoin(byte(netmsg.MSG_SERVER_ERROR), byte(noxnet.ErrDupSerial))

		conn.SendClientClose()
		for deadline := time.Now().Add(2 * time.Second); world.NetStr.ConnByPlayerInd(0) != nil && time.Now().Before(deadline); {
			poll()
			time.Sleep(time.Millisecond)
		}
		departed := world.Players.ByIndRaw(0)
		if world.NetStr.ConnByPlayerInd(0) != nil || departed.PlayerUnit != nil {
			t.Fatal("expected both the departed stream and its unit to be released")
		}
		if wantActive := !isDedicatedServer; departed.IsActive() != wantActive {
			t.Fatalf("departed roster entry active = %t, want %t", departed.IsActive(), wantActive)
		}
	}
}
