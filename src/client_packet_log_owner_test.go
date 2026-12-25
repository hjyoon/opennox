package opennox

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/server"
)

func TestClientDatagramLogsUseTheReceivingNetwork(t *testing.T) {
	consoleCommandTestFlags(t)
	previousClient, previousServer, previousLog := noxClient, noxServer, netstr.Log
	t.Cleanup(func() {
		noxClient, noxServer, netstr.Log = previousClient, previousServer, previousLog
	})
	noxClient = nil

	for _, tc := range []struct {
		name                                  string
		hasActive, activeDebug, receiverDebug bool
	}{
		{"receiver enables logging", true, false, true},
		{"only active world enables logging", true, true, false},
		{"receiver runs without an active world", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.hasActive {
				noxServer = &Server{Server: &server.Server{NetStr: &netstr.Streams{Debug: tc.activeDebug}}}
			} else {
				noxServer = nil
			}
			var activeLog, ownerLog bytes.Buffer
			netstr.Log = noxlog.NewSlog(slog.New(slog.NewTextHandler(&activeLog, nil)))
			network := &netstr.Streams{
				Debug: tc.receiverDebug,
				Log:   noxlog.NewSlog(slog.New(slog.NewTextHandler(&ownerLog, nil))),
			}
			world := &Server{Server: &server.Server{NetStr: network}}
			c := &Client{Client: new(client.Client), srv: world}
			packet := [5]byte{byte(netmsg.MSG_FULL_TIMESTAMP), 42}
			if got := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, packet[:]); got != 1 || world.Frame() != 42 {
				t.Fatalf("full timestamp returned %d at frame %d, want 1 at frame 42", got, world.Frame())
			}
			if logged := strings.Contains(ownerLog.String(), "CLIENT: op=40 (MSG_FULL_TIMESTAMP)"); logged != tc.receiverDebug {
				t.Errorf("receiver log = %q, expected packet logged = %t", ownerLog.String(), tc.receiverDebug)
			}
			if activeLog.Len() != 0 {
				t.Errorf("another world's packet reached the global log: %q", activeLog.String())
			}
		})
	}
}
