package xwis

import (
	"bufio"
	"context"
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
		wantError   bool
	}{
		{"success", ":wol 001 TestNox :welcome\r\n:wol 376 TestNox :End of MOTD\r\n", false},
		{"incorrect password in MOTD", ":wol 372 TestNox :Login failed, incorrect password\r\n:wol 376 TestNox :End of MOTD\r\n", true},
		{"nick already in use", ":wol 433 * TestNox :Nick in use\r\n", true},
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
			request := <-seen
			require.Contains(t, request, "NICK TestNox\n")
			require.Contains(t, request, "apgar akMcGcIk 0\n")
			require.NotContains(t, request, "12345678")
		})
	}
}
