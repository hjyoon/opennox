package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestServerTimestampIntervalsKeepClockHighWord(t *testing.T) {
	const rollover = uint64(1) << 32
	oldSamples, oldClock := serverTimestampSamples, PlatformTicks
	t.Cleanup(func() {
		serverTimestampSamples, PlatformTicks = oldSamples, oldClock
	})

	serverTimestampSamples = ServerTimestampHistory{lastArrivalTick_69B810: rollover - 3}
	var ticks uint64
	PlatformTicks = func() uint64 { return ticks }
	for i, sample := range []struct{ arrival, interval uint64 }{
		{rollover - 1, 2}, {rollover, 1}, {rollover + 3, 3},
	} {
		ticks = sample.arrival
		RecordServerTimestampInterval_43C650()
		if recordedTick, interval := LastServerTimestampTick_69B810(), serverTimestampSamples.intervals_69B608[i]; recordedTick != sample.arrival || interval != sample.interval {
			t.Errorf("arrival %d recorded tick %d and interval %d, want tick %d and interval %d",
				ticks, recordedTick, interval, sample.arrival, sample.interval)
		}
	}
}

type originalServerTimestampSample struct {
	Tick               uint32
	Previous           uint64
	Index, High, Count uint32
	Ring               [serverTimestampIntervalCapacity]uint64
	Return             int64
	Delta              uint64
	NextIndex          uint64 `json:"next_index"`
	Average            uint64
}

func TestServerTimestampIntervalsOriginal43C650(t *testing.T) {
	data, err := os.ReadFile("testdata/game1_split_scalar_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Kind string
		originalServerTimestampSample
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	total := 0
	for i, row := range rows {
		if row.Kind != "timer" {
			continue
		}
		total++
		t.Run(fmt.Sprintf("%03d", i), func(t *testing.T) {
			checkOriginalServerTimestampSample(t, row.originalServerTimestampSample,
				recordServerTimestampInterval, RecomputeServerTimestampInterval_43CEB0)
		})
	}
	if total != 220 {
		t.Fatalf("compared %d timestamp samples, want 220", total)
	}
}

func checkOriginalServerTimestampSample(t *testing.T, row originalServerTimestampSample, record func() int32, recompute func()) {
	t.Helper()
	oldSamples, oldClock := serverTimestampSamples, PlatformTicks
	t.Cleanup(func() {
		serverTimestampSamples, PlatformTicks = oldSamples, oldClock
	})
	// The reference corpus supplies a zero high word for the input clock tick.
	PlatformTicks = func() uint64 { return uint64(row.Tick) }
	serverTimestampSamples = ServerTimestampHistory{
		intervals_69B608:       row.Ring,
		lastArrivalTick_69B810: row.Previous,
		sampleCount_69B818:     row.Count,
		nextSample_69B820:      uint64(row.High)<<32 | uint64(row.Index),
	}
	if got := record(); uint32(got) != uint32(row.Return) {
		t.Fatalf("counter return %x, GAME.EXE %x", uint32(got), uint32(row.Return))
	}
	if tick, next := LastServerTimestampTick_69B810(), serverTimestampSamples.nextSample_69B820; tick != uint64(row.Tick) || next != row.NextIndex {
		t.Fatalf("arrival tick %x and cursor %x, GAME.EXE %x and %x", tick, next, row.Tick, row.NextIndex)
	}
	if got := serverTimestampSamples.sampleCount_69B818; got != uint32(row.Return) {
		t.Fatalf("stored sample count %x, GAME.EXE %x", got, uint32(row.Return))
	}
	row.Ring[row.Index] = row.Delta
	for i, got := range serverTimestampSamples.intervals_69B608 {
		if got != row.Ring[i] {
			t.Fatalf("ring slot %d: %x, GAME.EXE %x", i, got, row.Ring[i])
		}
	}
	recompute()
	if got := MeanServerTimestampInterval_59D6E8(); got != row.Average {
		t.Fatalf("average %x, GAME.EXE %x", got, row.Average)
	}
}
