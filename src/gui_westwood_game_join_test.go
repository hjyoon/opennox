package opennox

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func testWestwoodNoxWorldJoin(t *testing.T, mode string, core *server.Server, gamePeer *net.UDPConn, receive func(netmsg.Op, ...byte)) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	relay := listenWestwoodLadderTest(t, deadline)
	type loginResult struct {
		client *xwis.Client
		err    error
	}
	loggedIn := make(chan loginResult, 1)
	go func() {
		cli, err := xwis.NewAccountClientWithAddress(ctx, relay.Addr().String(), "TestNox", "akMcGcIk")
		loggedIn <- loginResult{client: cli, err: err}
	}()
	ircPeer, err := relay.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer ircPeer.Close()
	if err := ircPeer.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(ircPeer)
	expect := func(want string) {
		t.Helper()
		if got, err := r.ReadString('\n'); err != nil || got != want {
			t.Fatalf("IRC command = %q, %v, want %q", got, err, want)
		}
	}
	write := func(lines string) {
		t.Helper()
		if _, err := io.WriteString(ircPeer, lines); err != nil {
			t.Fatal(err)
		}
	}
	for range 5 {
		if _, err := r.ReadString('\n'); err != nil {
			t.Fatal(err)
		}
	}
	write(":relay 422 TestNox :MOTD missing\r\n")
	login := <-loggedIn
	if login.err != nil {
		t.Fatal(login.err)
	}
	defer login.client.Close()
	noxClient.westwoodJoin.selectChannel(login.client, "#Host's_game")
	if err := startSelectedLobbyJoin(); err != nil {
		t.Fatal(err)
	}
	expect("JOINGAME #Host's_game 1 \r\n")

	noUDP := func() {
		t.Helper()
		if err := gamePeer.SetReadDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		var packet [100]byte
		if n, _, err := gamePeer.ReadFromUDP(packet[:]); !os.IsTimeout(err) {
			t.Fatalf("expected no UDP packet, got %d bytes, err = %v", n, err)
		}
	}
	updateUntil := func(state int) {
		t.Helper()
		for legacy.ClientJoinState_43AF80() != state && ctx.Err() == nil {
			core.Update2()
			time.Sleep(time.Millisecond)
		}
		if got := legacy.ClientJoinState_43AF80(); got != state {
			t.Fatalf("join state = %d, want %d", got, state)
		}
	}
	write(":Host!u@relay JOIN :0,0 #Host's_game\r\n" +
		":relay 366 TestNox #Host's_game :End of NAMES\r\n")
	receive(netmsg.MSG_SERVER_JOIN_FAIL) // a stale UDP reply from this endpoint
	if !core.Update2() || legacy.ClientJoinState_43AF80() != legacy.LobbyJoinBrowsing {
		t.Fatal("join advanced before the Westwood channel was authorized")
	}
	noUDP()

	switch mode {
	case "westwood-cancel":
		legacy.BindLobbyBrowser_69B518(noxClient.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 60, nil), nil)
		noxWorldJoinDialogCancel()
		expect("PART #Host's_game\r\n")
		write(":TestNox!u@relay JOIN :0,0 #Host's_game\r\n")
		noUDP()
	case "westwood-full":
		var shown string
		legacy.SetModalDialogText_449E30 = func(text string) int { shown = text; return 1 }
		write(":relay 471 TestNox #Host's_game :Channel is full\r\n")
		updateUntil(legacy.LobbyJoinResultShown)
		if want := core.Strings().GetStringInFile("ErrFull", noxWorldStringsFile); shown != want {
			t.Fatalf("full Westwood channel error = %q, want %q", shown, want)
		}
		noUDP()
	default:
		write(":Testnox!u@relay JOINGAME 1 16 37 3 17 2130706433 1 :#Host's_game\r\n")
		expect("SQUADINFO 17\r\n")
		core.Update2()
		noUDP()
		write(":relay 358 TestNox 17`Test Squad`ABCD12345`0`0`0`0`0`0`0`0`0`0`Full Name`Region`Country\r\n")
		updateUntil(legacy.LobbyJoinWaitingForReply)
		readJoin := func() {
			t.Helper()
			if err := gamePeer.SetReadDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			var packet [100]byte
			n, _, err := gamePeer.ReadFromUDP(packet[:])
			if n != len(packet) || err != nil || packet[2] != byte(netmsg.MSG_SERVER_TRY_JOIN) {
				t.Fatalf("game join packet size=%d op=%d err=%v", n, packet[2], err)
			}
			if binary.LittleEndian.Uint32(packet[84:88]) != 17 || !bytes.Equal(packet[88:98], []byte("Testnox\x00\x00\x00")) {
				t.Fatalf("game join account fields = % x", packet[84:98])
			}
		}
		readJoin()
		if requestLobbyJoin_438A90() != 1 {
			t.Fatal("game retry failed")
		}
		readJoin()
		if mode == "westwood-udp-error" {
			receive(netmsg.MSG_SERVER_ERROR, byte(noxnet.ErrWrongVer))
			updateUntil(legacy.LobbyJoinResultShown)
		} else {
			receive(netmsg.MSG_SERVER_JOIN_OK)
			updateUntil(legacy.LobbyJoinResultShown)
			write(":relay STARTG #Host's_game :TestNox 127.0.0.1 :123\r\nPING :round\r\n")
			expect("PONG :round\n")
			noxClient.westwoodJoin.applyRoundID()
			if got := getServerSettings().WOLGameID; got != 123 {
				t.Fatalf("participant's round ID = %d, want 123", got)
			}
			write(":relay STARTG #Host's_game :TestNox 127.0.0.1 :0\r\nPING :zero\r\n")
			expect("PONG :zero\n")
			noxClient.westwoodJoin.applyRoundID()
			if got := getServerSettings().WOLGameID; got != 0 {
				t.Fatalf("participant's round ID = %d, want 0", got)
			}
			options := prepareGameSessionPlayerOptions_435A28()
			wire, err := options.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(wire[128:138], []byte("TestNox\x00\x00\x00")) || binary.LittleEndian.Uint32(wire[138:142]) != 17 ||
				!bytes.Equal(wire[142:152], []byte("ABCD12345\x00")) {
				t.Fatalf("player options account fields = % x", wire[128:152])
			}
			noxClient.srv = noxServer
			noxClient.r = &NoxRender{NoxRender: &noxrender.NoxRender{}}
			noxClient.releaseClientSession_437190()
		}
		expect("PART #Host's_game\r\n")
	}
	write("PING :still-signed-in\r\n")
	expect("PONG :still-signed-in\n")
	if noxClient.westwoodJoin.game != nil || noxClient.westwoodJoin.request != nil {
		t.Fatal("the account retained a finished game membership")
	}
}
