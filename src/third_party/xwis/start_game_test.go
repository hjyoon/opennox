package xwis

import (
	"bufio"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gopkg.in/irc.v3"
)

func TestStartRoundUsesGameRosterAndWaitsForMatchingID(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	deadline, _ := ctx.Deadline()
	require.NoError(t, peer.SetDeadline(deadline))
	cli := &Client{login: "Alice", c: conn, r: newReader(conn), w: newWriter(conn), stop: make(chan struct{}), done: make(chan struct{})}
	go cli.readLoop()
	info := GameInfo{Name: "Round Test", Map: "estate", MaxPlayers: 8}
	type registration struct {
		game *Game
		err  error
	}
	registered := make(chan registration, 1)
	go func() {
		game, err := cli.RegisterWestwoodGame(ctx, info)
		registered <- registration{game: game, err: err}
	}()
	r := bufio.NewReader(peer)
	line, err := r.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "JOINGAME #Alice's_game 1 8 37 3 1 1 13893824\r\n", line)
	_, err = io.WriteString(peer, ""+
		":Bob!relay@localhost JOINGAME 1 8 37 3 1 1 13893824 :#Alice's_game\r\n"+
		":relay 366 Alice #Alice's_game :End of NAMES\r\n"+
		":Alice!relay@localhost JOINGAME 2 16 37 3 1 1 13893824 :#Alice's_game\r\n")
	require.NoError(t, err)
	line, err = r.ReadString('\n')
	require.NoError(t, err)
	require.Truef(t, strings.HasPrefix(line, "TOPIC #Alice's_game :g2@"), "unexpected opening TOPIC: %q", line)
	require.True(t, strings.HasSuffix(line, "\r\n"))
	opened := <-registered
	require.NoError(t, opened.err)
	game := opened.game

	type result struct {
		id  uint32
		err error
	}
	started := make(chan result, 1)
	go func() {
		id, err := game.StartRound(ctx, info)
		started <- result{id: id, err: err}
	}()

	line, err = r.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "NAMES #Alice's_game\r\n", line)
	_, err = io.WriteString(peer, ""+
		":relay 353 Alice = #Lob_37_0 :LobUser\r\n"+
		":relay 366 Alice #Lob_37_0 :End of NAMES\r\n"+
		":relay 353 Alice = #Alice's_game :zed +Bob,0,0 @Aaron @Alice,0,0\r\n"+
		":relay 353 Alice = #Alice's_game :dUnMiR\r\n"+
		":relay 366 Alice #Alice's_game :End of NAMES\r\n")
	require.NoError(t, err)
	line, err = r.ReadString('\n')
	require.NoError(t, err)
	topic, ok := strings.CutPrefix(line, "TOPIC #Alice's_game ")
	require.True(t, ok)
	topic, ok = strings.CutSuffix(topic, "\r\n")
	require.True(t, ok)
	info.setDefaults()
	expectedTopic, err := encodeAndEncrypt(&info)
	require.NoError(t, err)
	expectedTopic[2], expectedTopic[3] = '2', '@'
	require.Equal(t, string(expectedTopic), topic)
	line, err = r.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "STARTG #Alice's_game Alice,Bob,dUnMiR,zed\r\n", line)

	_, err = io.WriteString(peer, ""+
		":relay STARTG #previous :Alice 192.0.2.10 :8\r\n"+
		":relay STARTG #Alice's_game :Alice 192.0.2.10 :invalid\r\n"+
		":relay STARTG #Alice's_game :Alice 192.0.2.10 Bob 192.0.2.20 :2530167\r\n")
	require.NoError(t, err)
	got := <-started
	require.NoError(t, got.err)
	require.Equal(t, uint32(2530167), got.id)

	updated := make(chan error, 1)
	go func() { updated <- game.Update(ctx, info) }()
	line, err = r.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "TOPIC #Alice's_game "+string(expectedTopic)+"\r\n", line)
	require.NoError(t, <-updated)

	go func() { updated <- game.Close() }()
	line, err = r.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "PART #Alice's_game\r\n", line)
	require.NoError(t, <-updated)
}

func TestStartRoundReplyID(t *testing.T) {
	for input, want := range map[string]uint32{"0": 0, "1": 1, "2530167": 2530167, "4294967295": ^uint32(0), "-1": ^uint32(0)} {
		t.Run(input, func(t *testing.T) {
			msg, err := irc.ParseMessage(":relay STARTG #Alice's_game :Alice 192.0.2.10 :" + input)
			require.NoError(t, err)
			id, ok := startGameReplyID(msg, "#Alice's_game")
			require.True(t, ok)
			require.Equal(t, want, id)
		})
	}
}
