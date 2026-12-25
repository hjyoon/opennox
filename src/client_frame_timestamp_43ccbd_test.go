//go:build !server

package opennox

import (
	"math"
	"testing"
	"time"

	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestAdvanceEstimatedServerFrameOriginal43CCBD(t *testing.T) {
	consoleCommandTestFlags(t)
	previousClient, previousServer, previousPlayer := noxClient, noxServer, getCurPlayer()
	previousClock, previousRecorderClock := platform.Get(), legacy.PlatformTicks
	previousMode := legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxClient, noxServer = previousClient, previousServer
		setCurPlayer(previousPlayer)
		platform.Set(previousClock)
		legacy.PlatformTicks = previousRecorderClock
		legacy.SetInternetGameFlag_85B7B0(previousMode)
	})
	setCurPlayer(nil)
	clock := &frameLimitTestClock{Platform: previousClock}
	platform.Set(clock)
	legacy.PlatformTicks = func() uint64 { return uint64(clock.now / time.Millisecond) }

	// GAME.EXE 0043CCFB uses a signed DWORD gate, then 0043CD36/0043CD3C
	// compare the unsigned 64-bit deadline. The connection type 1 default is 1.
	for _, tc := range []struct {
		name            string
		host            bool
		internet        int
		before, current uint32
		rate            uint32
		sampleCount     int
		elapsedMillis   int
		wantFrame       uint32
	}{
		{"frame did not change", false, 1, 100, 100, 2, 11, 45, 100},
		{"LAN frame", false, 0, 100, 101, 2, 11, 45, 101},
		{"non-internet flag", false, 2, 100, 101, 2, 11, 45, 101},
		{"local host", true, 1, 100, 101, 2, 11, 45, 101},
		{"zero interval", false, 1, 100, 101, 0, 11, 45, 101},
		{"default interval", false, 1, 100, 101, 1, 11, 45, 101},
		{"fallback before deadline", false, 1, 100, 101, 2, 10, 15, 101},
		{"fallback at deadline", false, 1, 100, 101, 2, 10, 16, 102},
		{"average before deadline", false, 1, 100, 101, 2, 11, 44, 101},
		{"average at deadline", false, 1, 100, 101, 2, 11, 45, 102},
		{"maximum wire interval", false, 1, 100, 101, 255, 11, 0, 102},
		{"largest signed interval", false, 1, 100, 101, math.MaxInt32, 11, 0, 102},
		{"sign bit set", false, 1, 100, 101, math.MaxInt32 + 1, 11, 45, 101},
		{"all bits set", false, 1, 100, 101, math.MaxUint32, 11, 45, 101},
		{"synthetic frame wraps", false, 1, math.MaxUint32 - 1, math.MaxUint32, 2, 11, 45, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.UnsetGame(noxflags.GameHost)
			if tc.host {
				noxflags.SetGame(noxflags.GameHost)
			}
			legacy.SetInternetGameFlag_85B7B0(tc.internet)
			world := &Server{Server: &server.Server{NetStr: new(netstr.Streams)}}
			c := &Client{Client: new(client.Client), srv: world}
			noxClient, noxServer = c, world
			world.SetFrame(tc.current)
			c.setReceivedServerUpdateInterval_43C7A0(tc.rate)
			for i := 1; i <= tc.sampleCount; i++ {
				clock.now = time.Duration(i) * 90 * time.Millisecond
				c.serverTimestamps.Record_43C650()
			}
			clock.now += time.Duration(tc.elapsedMillis) * time.Millisecond

			c.advanceEstimatedServerFrame_43CCBD(tc.before)

			if got := world.Frame(); got != tc.wantFrame {
				t.Errorf("server frame = %d, want %d", got, tc.wantFrame)
			}
			if tc.wantFrame != tc.current {
				if got := c.lastAppliedServerTimestamp_6F9834; got != tc.wantFrame {
					t.Errorf("full timestamp applied the frame %d, want %d", got, tc.wantFrame)
				}
			}
		})
	}
}
