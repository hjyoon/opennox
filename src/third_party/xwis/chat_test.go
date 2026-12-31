package xwis

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gopkg.in/irc.v3"
)

func TestAccountChatAcrossRoomListAndChannelSwitch(t *testing.T) {
	conn, peer := net.Pipe()
	t.Cleanup(func() { _ = conn.Close(); _ = peer.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	require.NoError(t, peer.SetDeadline(deadline))

	client := &Client{login: "TestNox", c: conn, w: newWriter(conn), r: newReader(conn), stop: make(chan struct{}), done: make(chan struct{})}
	chat := &Chat{client: client}
	client.chat = chat
	go client.readLoop()

	type exchange struct{ command, response string }
	server := []exchange{
		{"SETLOCALE 20", ""},
		{"JOIN #Lob_37_0", ":Alice!chat@host JOIN 0 :#unrelated\r\n:TestNox!chat@host JOIN :0,0 #Lob_37_0\r\n"},
		{"NAMES #Lob_37_0", ":server 353 u * #Lob_37_0  :@Alice,0,0 TestNox,0,0\r\n:server 353 u * #Lob_37_0  :+Bob!chat@host\r\n:server 366 u #Lob_37_0 :\r\n"},
		{"LIST -1 37", "PING :alive\r\n"},
		{"PONG :alive", ":Alice!chat@host PRIVMSG #Lob_37_0 :Hello\r\n:server 327 TestNox #Lob_37_0 3 0 388\r\n:server 323 TestNox :End of list\r\n"},
		{"PRIVMSG #Lob_37_0 :Hello lobby", ""},
		{"PRIVMSG Alice :\x01ACTION waves\x01", ":TestNox!chat@host PRIVMSG Alice :\x01ACTION waves\x01\r\n:Alice!chat@host PRIVMSG TestNox :Private reply\r\n"},
		{"PART #Lob_37_0", ":TestNox!chat@host PART #Lob_37_0\r\n"},
		{"JOIN #Lob_37_1", ":TestNox!chat@host JOIN :#Lob_37_1\r\n"},
		{"NAMES #Lob_37_1", ":server 353 TestNox = #Lob_37_1 :TestNox Carol\r\n:server 366 TestNox #Lob_37_1 :End\r\n:Alice!chat@host PRIVMSG #Lob_37_0 :Old channel\r\n:Carol!chat@host PRIVMSG #Lob_37_1 :\x01ACTION bows\x01\r\n"},
		{"PART #Lob_37_1", ""}, // some servers omit a PART echo to the departing user
		{"LIST -1 37", ":server 327 TestNox #Lob_37_1 1 0 388\r\n:server 323 TestNox :End of list\r\n"},
		{"JOIN #Lob_37_1", ":TestNox!chat@host JOIN :#Lob_37_1\r\n"},
		{"NAMES #Lob_37_1", ":server 353 TestNox = #Lob_37_1 :TestNox Carol\r\n"},
	}
	serverResult := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(peer)
		for _, step := range server {
			if !sc.Scan() {
				serverResult <- fmt.Errorf("read %q: %v", step.command, sc.Err())
				return
			}
			if sc.Text() != step.command {
				serverResult <- fmt.Errorf("got %q, want %q", sc.Text(), step.command)
				return
			}
			if _, err := io.WriteString(peer, step.response); err != nil {
				serverResult <- err
				return
			}
		}
		serverResult <- nil
	}()
	require.NoError(t, client.SetLocale(ctx, 20))
	require.NoError(t, chat.Join(ctx, "#Lob_37_0"))
	require.Eventually(t, func() bool {
		s, _ := chat.Snapshot(^uint64(0))
		return strings.Join(s.Users, ",") == "Alice,Bob,TestNox"
	}, time.Second, time.Millisecond)
	rooms, err := client.ListRooms(ctx)
	require.NoError(t, err)
	require.Equal(t, []Room{{ID: "#Lob_37_0", Name: "Brin", Users: 3}}, rooms)
	s, _ := chat.Snapshot(^uint64(0))
	require.Equal(t, map[string]int{"#lob_37_0": 3}, s.RoomUsers)
	require.Equal(t, []ChatMessage{{Sequence: 1, From: "Alice", Text: "Hello"}}, s.Messages)
	require.Error(t, chat.Send(ctx, "", "hello\r\nPART #Lob_37_0", false))
	require.NoError(t, chat.Send(ctx, "", "Hello lobby", false))
	require.NoError(t, chat.Send(ctx, "Alice", "waves", true))
	require.Eventually(t, func() bool {
		s, _ := chat.Snapshot(^uint64(0))
		return len(s.Messages) == 4
	}, time.Second, time.Millisecond)
	s, _ = chat.Snapshot(^uint64(0))
	for i := range s.Messages {
		s.Messages[i].Sequence = 0
	}
	require.Contains(t, s.Messages, ChatMessage{From: "TestNox", Text: "Hello lobby"})
	require.Contains(t, s.Messages, ChatMessage{From: "TestNox", To: "Alice", Text: "waves", Action: true})
	require.Contains(t, s.Messages, ChatMessage{From: "Alice", To: "TestNox", Text: "Private reply"})

	require.ErrorIs(t, chat.Join(ctx, "#Lob_37_1\nJOIN #other"), ErrChatJoinDenied)
	require.NoError(t, chat.Join(ctx, "#Lob_37_1"))
	require.Eventually(t, func() bool {
		s, _ := chat.Snapshot(^uint64(0))
		return len(s.Messages) == 1 && s.Messages[0].Text == "bows"
	}, time.Second, time.Millisecond)
	s, _ = chat.Snapshot(^uint64(0))
	require.Equal(t, "#Lob_37_1", s.Channel)
	require.Equal(t, map[string]int{"#lob_37_0": 2}, s.RoomUsers)
	require.Equal(t, []string{"Carol", "TestNox"}, s.Users)
	require.NoError(t, chat.Leave(ctx))
	s, _ = chat.Snapshot(^uint64(0))
	require.Empty(t, s.Channel)
	require.Empty(t, s.Users)
	require.Empty(t, s.Messages)
	require.ErrorIs(t, chat.Send(ctx, "", "outside lobby", false), ErrChatNotJoined)
	rooms, err = client.ListRooms(ctx)
	require.NoError(t, err)
	require.Equal(t, []Room{{ID: "#Lob_37_1", Name: "Ix", Users: 1}}, rooms)
	require.NoError(t, chat.Join(ctx, rooms[0].ID))
	require.NoError(t, <-serverResult)
	s, _ = chat.Snapshot(^uint64(0))
	require.Equal(t, "#Lob_37_1", s.Channel)
	require.NoError(t, peer.Close())
	select {
	case <-client.Done():
	case <-ctx.Done():
		t.Fatal("server disconnect left the reader running")
	}
}

func TestChatRosterReportsResetsAndOperators(t *testing.T) {
	ch := &Chat{client: &Client{login: "TestNox"}}
	receive := func(line string) ChatSnapshot {
		t.Helper()
		ch.receive(irc.MustParseMessage(line))
		snap, _ := ch.Snapshot(^uint64(0))
		return snap
	}
	joined := receive(":TestNox!user@local JOIN #Brin")
	arrived := receive(":Alice!user@local JOIN #Brin")
	require.Equal(t, joined.RosterResetRevision, arrived.RosterResetRevision)
	require.Equal(t, []string{"Alice", "TestNox"}, arrived.Users)

	ch.newNames = true
	foreign := receive(":relay 353 TestNox = #Ix :@Wrong")
	require.Equal(t, arrived.RosterResetRevision, foreign.RosterResetRevision)
	reloaded := receive(":relay 353 TestNox = #Brin :@zMod,0,0 TestNox")
	require.Greater(t, reloaded.RosterResetRevision, arrived.RosterResetRevision)
	require.Equal(t, []string{"TestNox", "zMod"}, reloaded.Users)
	require.Equal(t, map[string]bool{"zmod": true}, reloaded.Operators)
	chunk := receive(":relay 353 TestNox = #Brin :+Alice")
	require.Equal(t, reloaded.RosterResetRevision, chunk.RosterResetRevision)
	require.Equal(t, []string{"Alice", "TestNox", "zMod"}, chunk.Users)
	require.Equal(t, reloaded.Operators, chunk.Operators)
	end := receive(":relay 366 TestNox #Brin :End")
	require.Equal(t, reloaded.RosterResetRevision, end.RosterResetRevision)
	newName := receive(":zMod!user@local NICK :zOther")
	require.Equal(t, map[string]bool{"zother": true}, newName.Operators)

	ch.newNames = true
	empty := receive(":relay 366 TestNox #Brin :End")
	require.Greater(t, empty.RosterResetRevision, end.RosterResetRevision)
	require.Equal(t, []string{"TestNox"}, empty.Users)
	require.Empty(t, empty.Operators)
}

func TestChatIgnoreFiltersNicknamesLocally(t *testing.T) {
	ch := &Chat{client: &Client{login: "TestNox"}}
	receive := func(lines ...string) {
		for _, line := range lines {
			ch.receive(irc.MustParseMessage(line))
		}
	}
	receive(":TestNox!user@local JOIN #Brin", ":Bob!user@local JOIN #Brin")
	ch.ToggleIgnore("bOB")
	ch.ToggleIgnore("testnox")
	receive(":Bob!user@local PRIVMSG #Brin :public message",
		":BOB!user@local PRIVMSG TestNox :private message",
		":bob!user@local PRIVMSG #Brin :\x01ACTION waves\x01",
		":Bob!user@local PAGE TestNox :private page",
		":Carol!user@local PRIVMSG #Brin :another user")
	snap, _ := ch.Snapshot(^uint64(0))
	require.Equal(t, map[string]bool{"bob": true}, snap.Ignored)
	require.Equal(t, []string{"Bob", "TestNox"}, snap.Users)
	require.Equal(t, []ChatMessage{{Sequence: 1, From: "Carol", Text: "another user"}}, snap.Messages)

	receive(":TestNox!user@local PART #Brin", ":TestNox!user@local JOIN #Ix", ":Bob!user@local JOIN #Ix",
		":Bob!user@local PRIVMSG #Ix :still ignored")
	snap, _ = ch.Snapshot(^uint64(0))
	require.Equal(t, map[string]bool{"bob": true}, snap.Ignored)
	require.Empty(t, snap.Messages)
	ch.ToggleIgnore("Bob")
	receive(":Bob!user@local PAGE TestNox :page after unmuting")
	snap, _ = ch.Snapshot(^uint64(0))
	require.Empty(t, snap.Ignored)
	require.Equal(t, []ChatMessage{{Sequence: 2, From: "Bob", Text: "page after unmuting", Page: true}}, snap.Messages)
}

func TestChatUTF8AcrossMessagesAndPages(t *testing.T) {
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	require.NoError(t, peer.SetDeadline(deadline))
	cli := &Client{login: "TestNox", c: conn, w: newWriter(conn), stop: make(chan struct{}), done: make(chan struct{})}
	ch := &Chat{client: cli, channel: "#Brin"}
	command := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(peer).ReadString('\n')
		command <- line
	}()
	require.NoError(t, ch.Send(ctx, "", "Brin 로비", false))
	require.Equal(t, "PRIVMSG #Brin :Brin 로비\n", <-command)
	for _, line := range []string{
		":Bob!user@local PRIVMSG #Brin :A한글B",
		":Bob!user@local PAGE TestNox :가",
		":Bob!user@local PRIVMSG TestNox :한\xff글",
		":Bob!user@local PAGE TestNox :A\xffB",
	} {
		ch.receive(irc.MustParseMessage(line))
	}
	snap, _ := ch.Snapshot(^uint64(0))
	require.Equal(t, []ChatMessage{
		{Sequence: 1, From: "TestNox", Text: "Brin 로비"},
		{Sequence: 2, From: "Bob", Text: "A한글B"},
		{Sequence: 3, From: "Bob", Text: "가", Page: true},
		{Sequence: 4, From: "Bob", To: "TestNox", Text: "한\uFFFD글"},
		{Sequence: 5, From: "Bob", Text: "A\uFFFDB", Page: true},
	}, snap.Messages)
}

func TestChatIgnorePreservesOutgoingPrivateMessage(t *testing.T) {
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	commands := make(chan string, 1)
	go func() {
		command, _ := bufio.NewReader(peer).ReadString('\n')
		commands <- command
	}()
	cli := &Client{login: "TestNox", c: conn, w: newWriter(conn), stop: make(chan struct{}), done: make(chan struct{})}
	ch := &Chat{client: cli, channel: "#Brin"}
	ch.ToggleIgnore("Bob")
	require.NoError(t, ch.Send(ctx, "Bob", "outbound", false))
	select {
	case got := <-commands:
		require.Equal(t, "PRIVMSG Bob :outbound\n", got)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	snap, _ := ch.Snapshot(^uint64(0))
	require.Empty(t, snap.Messages)
}

func TestChatRoomUserCountsFollowListAndMembership(t *testing.T) {
	ch := &Chat{client: &Client{login: "TestNox"}}
	receive := func(lines ...string) {
		for _, line := range lines {
			ch.receive(irc.MustParseMessage(line))
		}
	}
	check := func(brin, ix, dunMir int) {
		t.Helper()
		snap, _ := ch.Snapshot(^uint64(0))
		require.Equal(t, map[string]int{"#lob_37_0": brin, "#lob_37_1": ix, "#lob_37_2": dunMir}, snap.RoomUsers)
	}

	receive(":server 321 u :", ":server 327 u #Lob_37_0 12 0 388",
		":server 327 u #Lob_37_1 0 0 388", ":server 327 u #Lob_37_2 1 0 388")
	snap, _ := ch.Snapshot(^uint64(0))
	require.Empty(t, snap.RoomUsers)
	receive(":server 323 u :")
	check(12, 0, 1)

	receive(":TestNox!u@h JOIN :0,0 #Lob_37_0",
		":server 353 u * #Lob_37_0 :Alice,0,0 TestNox,0,0", ":server 366 u #Lob_37_0 :")
	check(13, 0, 1)
	receive(":Bob!u@h JOIN :0,0 #Lob_37_0", ":Bob!u@h JOIN :0,0 #Lob_37_0")
	check(14, 0, 1)
	receive(":Bob!u@h PART #Lob_37_0")
	check(13, 0, 1)

	receive(":server 321 u :", ":server 327 u #Lob_37_0 4 0 388", ":Carol!u@h JOIN :0,0 #Lob_37_0",
		":server 327 u #Lob_37_1 0 0 388", ":server 327 u #Lob_37_2 10 0 388", ":server 323 u :")
	check(5, 0, 10)
	receive(":TestNox!u@h PART #Lob_37_0", ":TestNox!u@h JOIN :0,0 #LOB_37_1")
	check(4, 1, 10)
	receive(":Alice!u@h JOIN #Lob_37_1", ":Alice!u@h QUIT :Disconnected")
	check(4, 1, 10)
	receive(":owner!u@h KICK #Lob_37_1 TestNox :Removed")
	check(4, 0, 10)
}
