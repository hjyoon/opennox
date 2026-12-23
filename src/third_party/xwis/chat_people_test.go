package xwis

import (
	"context"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFindAndPageOnAccountConnection(t *testing.T) {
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

	steps := []struct{ command, response string }{
		{"SETOPT 16,33", ""},
		{"FINDUSEREX alice 0", ":server 398 TestNox 0 :#Lob_37_1,0\r\n"},
		{"FINDUSEREX noone 0", ":server 398 TestNox 1 :\r\n"},
		{"PAGE alice :  Meet in Ix  ", ":Alice!w@host PAGE :See you there\r\n:server 389 TestNox 0 :\r\n"},
		{"PAGE alice :   ", ":server 389 TestNox 0 :\r\n"},
		{"PAGE bob :Hello", ":server 421 TestNox PAGE :Unknown Command\r\n"},
	}
	result := make(chan error, 1)
	go func() {
		reader := newReader(peer)
		for _, step := range steps {
			line, err := reader.ReadLine()
			if err != nil || line != step.command {
				result <- fmt.Errorf("got %q, want %q: %v", line, step.command, err)
				return
			}
			if _, err := io.WriteString(peer, step.response); err != nil {
				result <- err
				return
			}
		}
		result <- nil
	}()

	require.NoError(t, chat.SetFindPage(ctx, false, true))
	room, err := chat.FindUser(ctx, "Alice")
	require.NoError(t, err)
	require.Equal(t, "#Lob_37_1", room)
	_, err = chat.FindUser(ctx, "NoOne")
	require.ErrorIs(t, err, ErrChatUserUnavailable)
	require.ErrorIs(t, chat.Page(ctx, "0", "Hello"), ErrChatUserUnavailable)
	require.ErrorIs(t, chat.Page(ctx, "Alice", "Hello\r\nQUIT"), ErrChatUserUnavailable)
	require.NoError(t, chat.Page(ctx, "Alice", "  Meet in Ix  "))
	require.NoError(t, chat.Page(ctx, "Alice", "   "))
	require.ErrorIs(t, chat.Page(ctx, "Bob", "Hello"), ErrChatQueryUnavailable)
	require.NoError(t, <-result)
	state, _ := chat.Snapshot(^uint64(0))
	require.Equal(t, []ChatMessage{{Sequence: 1, From: "Alice", Text: "See you there", Page: true}}, state.Messages)
}

func TestPageWhileCanceledFindReplyIsPending(t *testing.T) {
	conn, peer := net.Pipe()
	t.Cleanup(func() { _ = conn.Close(); _ = peer.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	require.NoError(t, peer.SetDeadline(deadline))
	client := &Client{login: "TestNox", c: conn, w: newWriter(conn), r: newReader(conn), stop: make(chan struct{}), done: make(chan struct{})}
	chat := &Chat{client: client}
	client.chat = chat
	go client.readLoop()

	reader := newReader(peer)
	expect := func(want string) {
		t.Helper()
		line, err := reader.ReadLine()
		require.NoError(t, err)
		require.Equal(t, want, line)
	}
	findCtx, stopFind := context.WithCancel(ctx)
	defer stopFind()
	first := make(chan error, 1)
	go func() {
		_, err := chat.FindUser(findCtx, "First")
		first <- err
	}()
	expect("FINDUSEREX first 0")
	stopFind()
	require.ErrorIs(t, <-first, context.Canceled)
	_, err := chat.FindUser(ctx, "Second")
	require.ErrorIs(t, err, ErrChatQueryUnavailable)

	page := make(chan error, 1)
	go func() { page <- chat.Page(ctx, "Bob", "Hello") }()
	expect("PAGE bob :Hello")
	_, err = io.WriteString(peer, ":wol 398 TestNox 0 :#Lob_37_0,0\r\n:wol 389 TestNox 0 :\r\n")
	require.NoError(t, err)
	require.NoError(t, <-page)

	second := make(chan string, 1)
	go func() {
		room, _ := chat.FindUser(ctx, "Second")
		second <- room
	}()
	expect("FINDUSEREX second 0")
	_, err = io.WriteString(peer, ":wol 398 TestNox 0 :#Lob_37_1,0\r\n")
	require.NoError(t, err)
	require.Equal(t, "#Lob_37_1", <-second)
}
