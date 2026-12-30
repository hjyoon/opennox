package opennox

import (
	"bufio"
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/opennox/libs/console"
	"github.com/opennox/xwis"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodIncomingPageRoutesAcrossGameAndLobby_40C7D0(t *testing.T) {
	const child = "OPENNOX_TEST_WESTWOOD_PAGE"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWestwoodIncomingPageRoutesAcrossGameAndLobby_40C7D0$", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), child+"=1")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", output)
		return
	}

	legacy.InitBlobData()
	catalog := filepath.Join(t.TempDir(), "page.json")
	require.NoError(t, os.WriteFile(catalog, []byte(`{"entries":[
		{"id":"netclint.c:WolPage","vals":[{"str":"page:%S:%S"}]},
		{"id":"WolChat.c:PageMsg","vals":[{"str":"lobby:%S:%s"}]},
		{"id":"guimsg.c:systemmsg","vals":[{"str":"system:%s"}]}
	]}`), 0600))
	require.NoError(t, strMan.ReadJSON(catalog))
	world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strMan)}
	t.Cleanup(world.Server.Close)
	legacy.GetServer = func() legacy.Server { return world }
	hudConsole := new(castResultTestPrinter)
	sink := console.New(hudConsole)
	legacy.GetConsole = func() *console.Console { return sink }
	world.SetFrame(40)
	world.SetTickRate(30)
	legacy.ResetCenterMessages_445450()

	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	account, peer := startWestwoodPageTestRelay(t, ctx)
	st, _, _ := newWestwoodRosterTestScreen(t)
	st.client, st.chat = account, account.Chat()
	st.profile.Name = "TestNox"
	list := st.root.ChildByID(1907)
	messages := (*gui.ScrollListBoxData)(list.WidgetData)
	send := func(wire string, ready func(xwis.ChatSnapshot) bool) xwis.ChatSnapshot {
		t.Helper()
		_, err := io.WriteString(peer, wire)
		require.NoError(t, err)
		var snap xwis.ChatSnapshot
		require.Eventually(t, func() bool {
			snap, _ = st.chat.Snapshot(^uint64(0))
			return ready(snap)
		}, time.Second, time.Millisecond)
		return snap
	}
	lastSequence := func(want uint64) func(xwis.ChatSnapshot) bool {
		return func(snap xwis.ChatSnapshot) bool {
			return len(snap.Messages) > 0 && snap.Messages[len(snap.Messages)-1].Sequence == want
		}
	}

	legacy.SetWOLStateWord_655408(westwoodPhaseChat)
	send(":Peer!u@h PAGE TestNox :Lobby only\r\n", lastSequence(1))
	st.pollWestwoodPagesOutsideLobby_40C7D0()
	st.updateChat()
	require.Equal(t, uint16(1), messages.ItemCount)
	require.Equal(t, "lobby:Peer:Lobby only", alloc.GoString16S(messages.Items.Text[:]))
	require.Empty(t, hudConsole.lines)

	legacy.SetWOLStateWord_655408(westwoodPhaseGames)
	send(":Peer!u@h PAGE TestNox :Browser only\r\n", lastSequence(2))
	st.pollWestwoodPagesOutsideLobby_40C7D0()
	require.Empty(t, hudConsole.lines)

	noxflags.SetGame(noxflags.GameSessionLoopActive)
	snapshot := send(":Peer!u@h PRIVMSG TestNox :Private chat\r\n"+
		":Peer!u@h PAGE TestNox :한글 호출\r\n"+
		":TestNox!u@h JOIN :#game\r\n", func(snap xwis.ChatSnapshot) bool {
		return snap.Channel == "#game"
	})
	for _, line := range snapshot.Messages {
		require.True(t, line.Page, "channel change retained non-Page chat")
	}
	st.pollWestwoodPagesOutsideLobby_40C7D0()
	st.pollWestwoodPagesOutsideLobby_40C7D0()
	require.Equal(t, uint16(1), messages.ItemCount)
	require.Equal(t, []castResultConsoleLine{{Color: console.ColorRed, Text: "system:page:Peer:한글 호출"}}, hudConsole.lines)
	const slot = 0x69D790 - 0x5D4594 + 0x284
	hud := memmap.PtrT[[318]uint16](0x5D4594, slot)
	require.Equal(t, "page:Peer:한글 호출", alloc.GoString16S(hud[:]))
	require.Equal(t, uint32(190), memmap.Uint32(0x5D4594, slot+0x27c))

	st.profiles.Chat.IgnorePages = true
	send(":Peer!u@h PAGE TestNox :Ignored\r\n", lastSequence(5))
	st.pollWestwoodPagesOutsideLobby_40C7D0()
	require.Len(t, hudConsole.lines, 1)

	noxflags.UnsetGame(noxflags.GameSessionLoopActive)
	legacy.SetWOLStateWord_655408(westwoodPhaseChat)
	st.profiles.Chat.IgnorePages = false
	st.channel, st.lastLine, st.revision = "#game", 0, ^uint64(0)
	list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	st.updateChat()
	require.Zero(t, messages.ItemCount)
	send(":Peer!u@h PAGE TestNox :Back in the lobby\r\n", lastSequence(6))
	st.updateChat()
	require.Equal(t, uint16(1), messages.ItemCount)
	require.Equal(t, "lobby:Peer:Back in the lobby", alloc.GoString16S(messages.Items.Text[:]))
}

func startWestwoodPageTestRelay(t *testing.T, ctx context.Context) (*xwis.Client, net.Conn) {
	t.Helper()
	deadline, ok := ctx.Deadline()
	require.True(t, ok)
	listener := listenWestwoodLadderTest(t, deadline)
	result := make(chan westwoodLoginResult, 1)
	go func() {
		client, err := xwis.NewAccountClientWithAddress(ctx, listener.Addr().String(), "TestNox", "akMcGcIk")
		result <- westwoodLoginResult{client: client, err: err}
	}()
	peer, err := listener.Accept()
	require.NoError(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	require.NoError(t, peer.SetDeadline(deadline))
	input := bufio.NewReader(peer)
	for range 5 {
		_, err := input.ReadString('\n')
		require.NoError(t, err)
	}
	_, err = io.WriteString(peer, ":wol 422 TestNox :MOTD missing\r\n")
	require.NoError(t, err)
	select {
	case login := <-result:
		require.NoError(t, login.err)
		t.Cleanup(func() { _ = login.client.Close() })
		return login.client, peer
	case <-ctx.Done():
		t.Fatal(ctx.Err())
		return nil, nil
	}
}
