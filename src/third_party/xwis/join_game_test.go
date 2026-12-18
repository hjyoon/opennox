package xwis

import (
	"bufio"
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestJoinWestwoodGame(t *testing.T) {
	for _, scenario := range []string{"plain", "squad", "cancel", "full"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			conn, peer := net.Pipe()
			defer conn.Close()
			defer peer.Close()
			deadline, _ := ctx.Deadline()
			require.NoError(t, peer.SetDeadline(deadline))
			cli := &Client{login: "Alice", c: conn, r: newReader(conn), w: newWriter(conn), stop: make(chan struct{}), done: make(chan struct{})}
			cli.chat = &Chat{client: cli}
			go cli.readLoop()

			r := bufio.NewReader(peer)
			expect := func(want string) {
				t.Helper()
				line, err := r.ReadString('\n')
				require.NoError(t, err)
				require.Equal(t, want, line)
			}
			write := func(lines string) {
				t.Helper()
				_, err := io.WriteString(peer, lines)
				require.NoError(t, err)
			}
			type result struct {
				game *JoinedGame
				err  error
			}
			joined := make(chan result, 1)
			go func() {
				game, err := cli.JoinWestwoodGame(ctx, "#Bob's_game")
				joined <- result{game: game, err: err}
			}()
			assertPending := func() {
				t.Helper()
				write("PING :pending\r\n")
				expect("PONG :pending\n")
				select {
				case got := <-joined:
					t.Fatalf("join completed before the matching reply: %+v", got)
				default:
				}
			}
			expect("JOINGAME #Bob's_game 1 \r\n")
			write(":Bob!u@relay JOIN :0,0 #Bob's_game\r\n" +
				":Alice!u@relay JOIN :0,0 #othergame\r\n" +
				":relay 366 Alice #Bob's_game :End of NAMES\r\n" +
				":relay 471 Alice #othergame :Channel is full\r\n")
			assertPending()
			switch scenario {
			case "cancel":
				cancel()
				expect("PART #Bob's_game\r\n")
				require.ErrorIs(t, (<-joined).err, context.Canceled)
				write(":Alice!u@relay JOIN :0,0 #Bob's_game\r\n") // late own echo
			case "full":
				write(":relay 471 Alice #Bob's_game :Channel is full\r\n")
				require.ErrorIs(t, (<-joined).err, ErrGameFull)
			default:
				if scenario == "plain" {
					write(":aLiCe!u@relay JOIN :0,0 #bOB's_game\r\n")
				} else {
					write(":aLiCe!u@relay JOINGAME 1 16 37 3 17 2130706433 1 :#bOB's_game\r\n")
					expect("SQUADINFO 17\r\n")
					write(":relay 358 Alice 18`Other Squad`OTHER`0\r\n" +
						":relay 358 Bob 17`Another Squad`BOB`0\r\n")
					assertPending()
					write(":relay 358 Alice :17`Test Squad`0123456789`0\r\n")
				}
				got := <-joined
				require.NoError(t, got.err)
				require.Equal(t, "aLiCe", got.game.Nickname)
				if scenario == "squad" {
					require.Equal(t, uint32(17), got.game.SquadID)
					require.Equal(t, "012345678", got.game.SquadAbbrev)
				} else {
					require.Zero(t, got.game.SquadID)
					require.Empty(t, got.game.SquadAbbrev)
					write(":relay STARTG #othergame :Alice 127.0.0.1 :39\r\n" +
						":relay STARTG #Bob's_game :Alice 127.0.0.1 :bad\r\nPING :wrong\r\n")
					expect("PONG :wrong\n")
					_, ok := got.game.TakeRoundID()
					require.False(t, ok)
					write(":relay STARTG #bOB's_game :Alice 127.0.0.1 :4294967295\r\nPING :game\r\n")
					expect("PONG :game\n")
					id, ok := got.game.TakeRoundID()
					require.True(t, ok)
					require.Equal(t, ^uint32(0), id)
					_, ok = got.game.TakeRoundID()
					require.False(t, ok)
				}
				closed := make(chan error, 1)
				go func() { closed <- got.game.Close() }()
				expect("PART #Bob's_game\r\n")
				require.NoError(t, <-closed)
				require.NoError(t, got.game.Close())
			}
			write("PING :still-signed-in\r\n")
			expect("PONG :still-signed-in\n")
			require.Empty(t, cli.chat.currentChannel())
		})
	}
}
