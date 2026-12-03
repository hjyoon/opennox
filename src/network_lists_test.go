package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestLocalClientReceiveAcceptsEmptyQueues(t *testing.T) {
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	c := &Client{srv: &Server{Server: &server.Server{NetList: list}}}

	if got := c.nox_netlist_receiveCli_494E90(); got != 1 {
		t.Fatalf("local receive with empty queues = %d, want 1 so the host can draw", got)
	}
}
