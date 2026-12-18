package opennox

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodSelectedLadderUpdatesRosterOnMapChange(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	chat := listenWestwoodLadderTest(t, deadline)
	ladder := listenWestwoodLadderTest(t, deadline)
	chatDone := make(chan error, 1)
	go func() {
		peer, err := chat.Accept()
		if err != nil {
			chatDone <- err
			return
		}
		defer peer.Close()
		chatDone <- serveWestwoodLadderTestChat(peer, deadline)
	}()
	queried := make(chan error, 1)
	go func() {
		peer, err := ladder.Accept()
		if err != nil {
			queried <- err
			return
		}
		defer peer.Close()
		queried <- serveWestwoodLadderTestRanks(peer, deadline)
	}()

	selected := xwis.LobbyServer{Addr: chat.Addr().String(), LadderAddr: ladder.Addr().String()}
	login := authenticateWestwoodLogin(ctx, selected, westwoodProfile{Name: "TestNox", Token: "akMcGcIk"}, 0, westwoodChatOptions{})
	if login.err != nil {
		t.Fatal(login.err)
	}
	defer login.client.Close()

	core := server.NewHigh(nil, nil, strman.New())
	defer core.Close()
	oldLobby, oldServer, oldMode, oldFlags := winWestwoodLobby, noxServer, legacy.ConnectionMode_43AF70(), noxflags.GetGame()
	defer func() {
		legacy.CancelWOLLadderRequests()
		winWestwoodLobby, noxServer = oldLobby, oldServer
		legacy.SetConnectionMode_43AF50(int(oldMode))
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	}()
	winWestwoodLobby = &westwoodLobbyScreen{client: login.client, ladderAddr: login.ladderAddr}
	noxServer = &Server{Server: core}
	legacy.SetConnectionMode_43AF50(0)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeArena)
	player := core.Players.ListSlots()[0]
	player.Active = 1
	player.SetWOLLoginName("TestNox")

	if westwoodLadderAddress() != "" {
		t.Fatal("a Network match used the Westwood directory")
	}
	noxServer.Announce = true
	noxServer.updateWOLMapTransitionState_4D29CF()
	legacy.PumpWOLLadder_40DF90()
	if err := <-queried; err != nil {
		t.Fatal(err)
	}
	for player.WOLLadderRankWord != 23 && ctx.Err() == nil {
		legacy.PumpWOLLadder_40DF90()
		time.Sleep(time.Millisecond)
	}
	if player.WOLLadderRankWord != 23 {
		t.Fatal("the active Westwood roster did not receive the rank")
	}
	if err := login.client.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-login.client.Done():
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := <-chatDone; err != nil {
		t.Fatal(err)
	}
	if westwoodLadderAddress() != "" {
		t.Fatal("the disconnected Westwood session kept its LAD service")
	}
}

func listenWestwoodLadderTest(t *testing.T, deadline time.Time) *net.TCPListener {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	if err := listener.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	return listener
}

func serveWestwoodLadderTestChat(peer net.Conn, deadline time.Time) error {
	if err := peer.SetDeadline(deadline); err != nil {
		return err
	}
	reader := bufio.NewReader(peer)
	for range 5 {
		if _, err := reader.ReadString('\n'); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(peer, ":wol 422 TestNox :MOTD missing\r\n"); err != nil {
		return err
	}
	_, err := io.Copy(io.Discard, reader)
	return err
}

func serveWestwoodLadderTestRanks(peer net.Conn, deadline time.Time) error {
	if err := peer.SetDeadline(deadline); err != nil {
		return err
	}
	reader := bufio.NewReader(peer)
	request, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	lastLine, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	if request != "LISTSEARCH 9472 -1 0 0 0 :testnox:\n" || lastLine != "\n" {
		return fmt.Errorf("unexpected ladder request %q", request+lastLine)
	}
	_, err = io.WriteString(peer, "TIMESTAMP 18\nTOTAL 42\n23 TESTNOX 1 2 3 4 5\n")
	return err
}
