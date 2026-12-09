package xwis

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAccountPasswordToken(t *testing.T) {
	// WOLAPI.dll 21001391 uses both ends of the original password and
	// includes its trailing NUL in the first character pair.
	for password, want := range map[string]string{
		"12345678": "akMcGcIk",
		"password": "WaIMMsbf",
	} {
		got, ok := PasswordToken(password)
		require.True(t, ok)
		require.Equal(t, want, got)
	}
	for _, bad := range []string{"", "short", "longer123", "abc\ndefg", "한글ab"} {
		_, ok := PasswordToken(bad)
		require.False(t, ok)
	}
}

func TestAccountLoginHandshake(t *testing.T) {
	for _, tc := range []struct {
		name, reply string
		wantMOTD    []string
		wantError   bool
		nickInUse   bool
	}{
		{
			name: "success with XWIS welcome text",
			reply: ":wol 001 TestNox :welcome\r\n" +
				":wol 375 TestNox :- Welcome to XWIS!\r\n" +
				":wol 372 TestNox :- \r\n" +
				":wol 372 TestNox :- 12 players are online\r\n" +
				":wol 376 TestNox :End of MOTD\r\n",
			wantMOTD: []string{"Welcome to XWIS!", "", "12 players are online"},
		},
		{
			name: "no welcome text",
			reply: ":wol 375 TestNox :Start of MOTD\r\n" +
				":wol 376 TestNox :End of MOTD\r\n",
		},
		{
			name:  "no message of the day available",
			reply: ":wol 422 TestNox :MOTD missing\r\n",
		},
		{
			name: "incorrect password in MOTD",
			reply: ":wol 375 TestNox :- Welcome to XWIS!\r\n" +
				":wol 372 TestNox :- Login failed, incorrect password\r\n",
			wantError: true,
		},
		{
			name:      "nick already in use",
			reply:     ":wol 433 * TestNox :Nick in use\r\n",
			wantError: true,
			nickInUse: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, peer := net.Pipe()
			defer client.Close()
			defer peer.Close()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			deadline, _ := ctx.Deadline()
			require.NoError(t, peer.SetDeadline(deadline))
			seen := make(chan string, 1)
			go func() {
				reader := bufio.NewReader(peer)
				var request strings.Builder
				for range 5 {
					line, err := reader.ReadString('\n')
					if err != nil {
						break
					}
					request.WriteString(line)
				}
				seen <- request.String()
				_, _ = fmt.Fprint(peer, tc.reply)
			}()
			c := &Client{c: client, w: newWriter(client), r: newReader(client), login: "TestNox"}
			err := c.handshake(ctx, "localhost", "akMcGcIk", true)
			if tc.wantError {
				require.ErrorIs(t, err, ErrLoginRejected)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.nickInUse, errors.Is(err, ErrNicknameInUse))
			require.Equal(t, tc.wantMOTD, c.MessageOfTheDay())
			request := <-seen
			require.Contains(t, request, "NICK TestNox\n")
			require.Contains(t, request, "apgar akMcGcIk 0\n")
			require.NotContains(t, request, "12345678")
		})
	}
}
