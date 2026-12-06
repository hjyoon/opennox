package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestBriefingPlaybackTimerAcrossClockRollover(t *testing.T) {
	const rollover = uint64(1) << 32
	const minimumDisplayMillis = 15_000
	startTick := memmap.PtrUint64(0x5D4594, BriefingPlaybackStartedAtOffset_69F4D0)
	oldStart, oldClock, oldMinimum := *startTick, PlatformTicks, Nox_client_getBriefDuration
	t.Cleanup(func() {
		*startTick, PlatformTicks, Nox_client_getBriefDuration = oldStart, oldClock, oldMinimum
	})
	var now uint64
	PlatformTicks = func() uint64 { return now }
	Nox_client_getBriefDuration = func() int { return minimumDisplayMillis }
	for _, start := range []uint64{rollover - 10, rollover + 10} {
		now = start
		startBriefingPlaybackTimer_450519()
		if *startTick != start {
			t.Errorf("briefing recorded %d as its start, want %d", *startTick, start)
		}
		for _, elapsed := range []uint64{0, 10, minimumDisplayMillis, minimumDisplayMillis + 1} {
			now = start + elapsed
			if got := briefingPlaybackCanFinish_44E7D3(0); got != (elapsed > minimumDisplayMillis) {
				t.Errorf("briefing started at %d, completion at %d ms = %t", start, elapsed, got)
			}
		}
	}
}
