package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestServerTimestampIntervalsKeepClockHighWord(t *testing.T) {
	const rollover = uint64(1) << 32
	lastTick := memmap.PtrUint64(0x5D4594, lastServerTimestampTickOffset_69B810)
	cursor := memmap.PtrUint64(0x5D4594, serverTimestampIntervalCursorOffset_69B820)
	ring := memmap.PtrT[[serverTimestampIntervalCapacity]uint64](0x5D4594, serverTimestampIntervalsOffset_69B608)
	sampleCount := &clientItemStorageNative.timestampIntervalSampleCount_69B818
	oldLast, oldCursor, oldRing, oldCount, oldClock := *lastTick, *cursor, *ring, *sampleCount, PlatformTicks
	t.Cleanup(func() {
		*lastTick, *cursor, *ring, *sampleCount, PlatformTicks = oldLast, oldCursor, oldRing, oldCount, oldClock
	})

	*lastTick, *cursor, *sampleCount = rollover-3, 0, 0
	var ticks uint64
	PlatformTicks = func() uint64 { return ticks }
	for i, sample := range []struct{ arrival, interval uint64 }{
		{rollover - 1, 2}, {rollover, 1}, {rollover + 3, 3},
	} {
		ticks = sample.arrival
		RecordServerTimestampInterval_43C650()
		if recordedTick, interval := LastServerTimestampTick_69B810(), ring[i]; recordedTick != sample.arrival || interval != sample.interval {
			t.Errorf("arrival %d recorded tick %d and interval %d, want tick %d and interval %d",
				ticks, recordedTick, interval, sample.arrival, sample.interval)
		}
	}
}
