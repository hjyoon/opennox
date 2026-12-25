//go:build !server

package opennox

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/server"
)

func TestNetworkFrameUsesItsClientStream(t *testing.T) {
	consoleCommandTestFlags(t)
	previousClient, previousServer, previousClock := noxClient, noxServer, platform.Get()
	t.Cleanup(func() {
		noxClient, noxServer = previousClient, previousServer
		platform.Set(previousClock)
	})
	const now = 5 * time.Second
	platform.Set(&frameLimitTestClock{Platform: previousClock, now: now})

	newClient := func(frame uint32) (*Client, string) {
		t.Helper()
		world := &Server{Server: server.New(nil, nil, nil)}
		t.Cleanup(world.Server.Close)
		world.SetFrame(frame)
		world.NetList.Init()
		t.Cleanup(world.NetList.Free)
		stream, err := world.NetStr.NewClient(&netstr.Options{BufferSize: 128})
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "input.jsonl")
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		trace := inputtrace.New(file)
		t.Cleanup(func() { _ = trace.Close() })
		return &Client{
			Client:          &client.Client{Conn: stream},
			srv:             world,
			mouseInputTrace: &mouseInputTrace{Recorder: trace},
		}, path
	}
	active, activeTrace := newClient(100)
	other, otherTrace := newClient(500)
	noxClient, noxServer = active, active.srv

	queueInput := func(c *Client, id uint64, code player.CtrlCode) {
		t.Helper()
		if !c.srv.NetList.AddTracedPlayerInput(server.HostPlayerIndex, []byte{byte(code)},
			[]inputtrace.ControlMark{{ID: id}}) {
			t.Fatal("unable to queue input")
		}
	}
	queueInput(active, 1, player.CCAction)
	queueInput(other, 2, player.CCMoveForward)

	other.processClientNetworkFrame_43CCA0()

	if got := active.connectionLiveness.lastClientPingProbeTick_69B800; got != 0 {
		t.Errorf("active client ping probe tick = %d, want 0", got)
	}
	if got := other.connectionLiveness.lastClientPingProbeTick_69B800; got != uint64(now/time.Millisecond) {
		t.Errorf("separate client ping probe tick = %d, want %d", got, now/time.Millisecond)
	}
	if got := active.srv.NetList.ByInd(server.HostPlayerIndex, netlist.Kind0).Count(); got != 1 {
		t.Errorf("active client's queue has %d packets, want 1", got)
	}
	if got := other.srv.NetList.ByInd(server.HostPlayerIndex, netlist.Kind0).Count(); got != 0 {
		t.Errorf("separate client's queue has %d packets, want 0", got)
	}

	transportEvents := func(c *Client, path string) []inputtrace.Event {
		t.Helper()
		if err := c.mouseInputTrace.Close(); err != nil {
			t.Fatal(err)
		}
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		decoder := json.NewDecoder(file)
		var events []inputtrace.Event
		for {
			var event inputtrace.Event
			if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
				return events
			} else if err != nil {
				t.Fatal(err)
			}
			if event.ID != 0 {
				events = append(events, event)
			}
		}
	}
	if got := transportEvents(active, activeTrace); len(got) != 0 {
		t.Errorf("active client's transport trace = %+v, want no control events", got)
	}
	// The fixture has no socket, so the flush reports a transport error.
	if got := transportEvents(other, otherTrace); len(got) != 1 ||
		got[0].ID != 2 || got[0].Frame != 500 || got[0].Control != player.CCMoveForward.String() ||
		got[0].Stage != "control_transport_flush_failed" {
		t.Errorf("separate client's transport trace = %+v, want control 2 at frame 500", got)
	}
}
