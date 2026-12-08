//go:build !server

package opennox

import (
	"testing"
	"time"

	"github.com/opennox/libs/platform"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestRoundEndDisplayAcrossClockRollover(t *testing.T) {
	startTick := memmap.PtrUint64(0x5D4594, legacy.RoundEndDisplayStartTicksOffset_69A918)
	oldStart, oldFlags, oldClock, oldPlatform := *startTick, noxflags.GetGame(), legacy.PlatformTicks, platform.Get()
	t.Cleanup(func() {
		*startTick, legacy.PlatformTicks = oldStart, oldClock
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		platform.Set(oldPlatform)
	})
	legacy.PlatformTicks = platformTicks
	for _, start := range []time.Duration{1<<32 - 2, 1<<32 + 2} {
		platform.Set(clientLinkTestClock{Platform: oldPlatform, tick: start * time.Millisecond})
		legacy.ResetRoundEndDisplayTimer_435570()
		for _, mode := range []noxflags.GameFlag{0, noxflags.GameHost} {
			for _, elapsed := range []time.Duration{5, 10_000, 10_001} {
				noxflags.ResetGame()
				noxflags.SetGame(noxflags.GameRoundEnded | mode)
				platform.Set(clientLinkTestClock{Platform: oldPlatform, tick: (start + elapsed) * time.Millisecond})
				expireRoundEndDisplay_43638E()
				if displayed := noxflags.HasGame(noxflags.GameRoundEnded); displayed != (mode == noxflags.GameHost || elapsed <= 10_000) {
					t.Fatalf("round started at %d has display flag %t after %d ms with game flags %v", start, displayed, elapsed, mode)
				}
			}
		}
	}
}
