package timer

import (
	"testing"
	"time"

	"github.com/opennox/libs/noxtest"
	"github.com/opennox/libs/platform"
	"github.com/stretchr/testify/require"
)

func platformTicks() uint64 {
	return uint64(platform.Ticks() / time.Millisecond)
}

func TestAudioEventTimerLimit_453000(t *testing.T) {
	oldTicks := PlatformTicks
	t.Cleanup(func() { PlatformTicks = oldTicks })
	PlatformTicks = func() uint64 { return 77 }
	var group TimerGroup
	group.Initialize_4864A0()
	initial := group.Timers
	for i, step := range [...]uint32{1073741, 655, 1073741} {
		if timer := initial[i]; timer.DeltaPerTick != step || timer.MaxTickDelta != 1000 || timer.LastUpdated != 77 {
			t.Fatalf("initial timer %d: %+v", i, timer)
		}
	}
	for _, tc := range []struct {
		limit uint64
		step  uint32
	}{
		{1, 0x40000000}, {1000, 1073741}, {5<<32 | 3, 357913941}, {1<<32 | 0x40000001, 0}, {^uint64(0), 0},
	} {
		group.SetAudioEventTimerInterpolationLimit_453000(tc.limit)
		for i, want := range initial {
			want.DeltaPerTick, want.MaxTickDelta = tc.step, tc.limit
			if got := group.Timers[i]; got != want {
				t.Fatalf("limit %#x timer %d: %+v, want %+v", tc.limit, i, got, want)
			}
		}
	}
}

func TestMixOriginalSignedRateProduct_486570(t *testing.T) {
	for _, tc := range []struct {
		destination, source [3]uint32
		want                [3]uint32
	}{
		{[3]uint32{0x4000, 100, 0x2000}, [3]uint32{0x2000, 85, 0x2000}, [3]uint32{0x20000000, 0x00550000, 0x20000000}},
		{[3]uint32{0x4000, 0xffff, 0x3000}, [3]uint32{0x2000, 0xffff, 0x3fff}, [3]uint32{0x20000000, 0xfae20000, 0x40000000}},
		{[3]uint32{0x2200, 0xc000, 0x0100}, [3]uint32{0x3000, 0xc000, 0}, [3]uint32{0x19800000, 0x47af0000, 0}},
		{[3]uint32{0x1234, 0xa000, 0x2aaa}, [3]uint32{0x1000, 0xa001, 0x1555}, [3]uint32{0x048d0000, 0x01990000, 0x1fff0000}},
	} {
		var gainAndPan, source TimerGroup
		for index, value := range tc.destination {
			gainAndPan.Timers[index] = Timer{Flags: 1, Current: value << 16, Target: value << 16}
			sourceValue := tc.source[index] << 16
			source.Timers[index] = Timer{Flags: 1, Current: sourceValue, Target: sourceValue}
		}
		gainAndPan.Mix_486570(&source)
		for index, want := range tc.want {
			if got := gainAndPan.Timers[index].Current; got != want {
				t.Errorf("mix %v with %v, timer %d = %#x, want %#x", tc.destination, tc.source, index, got, want)
			}
		}
	}
}

func TestInterpolationParamsFaultBeforeStores_486380(t *testing.T) {
	want := Timer{Flags: 2, Current: 0x12340000, Target: 0x24680000, DeltaPerTick: 7, MaxTickDelta: 0x900000008, LastUpdated: 0xb0000000a}
	state := want
	require.Panics(t, func() { state.SetInterpolationParams_486380(0, 4, 0x4000) })
	require.Equal(t, want, state)
}

func TestUpdateOriginalSignedStep(t *testing.T) {
	oldTicks := PlatformTicks
	t.Cleanup(func() { PlatformTicks = oldTicks })
	for _, tc := range []struct {
		name            string
		current, target uint32
		step, want      uint32
		elapsed, limit  uint64
	}{
		{"rising with signed step", 100, 200, 0x80000001, 0x80000065, 1, 1000},
		{"falling with signed step", 200, 100, 0x80000001, 0x800000c7, 1, 1000},
		{"elapsed fits in wide limit", 100, 1000, 2, 346, 0x10000007b, 0x200000001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			PlatformTicks = func() uint64 { return tc.elapsed }
			timer := Timer{Current: tc.current, Target: tc.target, DeltaPerTick: tc.step, MaxTickDelta: tc.limit}
			require.True(t, timer.Update())
			require.Equal(t, tc.want, timer.Current)
			require.Equal(t, uint32(2), timer.Flags)
			require.Equal(t, tc.elapsed, timer.LastUpdated)
		})
	}
}

func TestInterpolation(t *testing.T) {
	PlatformTicks = platformTicks
	p := noxtest.MockPlatform{}
	platform.Set(&p)

	timer := &Timer{}
	timer.Init(1)
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x10000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	platform.Sleep(10100000)
	require.Equal(t, uint64(10), platformTicks())
	timer.Update()
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x10000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	timer.SetInterp(0x2000)
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000,
		Target:       0x20000000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  10,
	}, *timer)
	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000,
		Target:       0x20000000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  10,
	}, *timer)

	platform.Sleep(900000)
	require.Equal(t, uint64(11), platformTicks())

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 1073741,
		Target:       0x20000000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  11,
	}, *timer)

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 1073741,
		Target:       0x20000000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  11,
	}, *timer)

	platform.Sleep(2000000)
	require.Equal(t, uint64(13), platformTicks())

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 1073741*3,
		Target:       0x20000000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  13,
	}, *timer)
}

func TestInterpolation2(t *testing.T) {
	PlatformTicks = platformTicks
	p := noxtest.MockPlatform{}
	platform.Set(&p)

	timer := &Timer{}
	timer.Init(0x20)
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x200000,
		Target:       0x200000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	platform.Sleep(10100000)
	require.Equal(t, uint64(10), platformTicks())
	timer.Update()
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x200000,
		Target:       0x200000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	timer.SetInterp(5)
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x200000,
		Target:       0x50000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  10,
	}, *timer)
	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x200000,
		Target:       0x50000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  10,
	}, *timer)

	platform.Sleep(900000)
	require.Equal(t, uint64(11), platformTicks())

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x200000 - 1073741,
		Target:       0x50000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  11,
	}, *timer)

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x200000 - 1073741,
		Target:       0x50000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  11,
	}, *timer)

	platform.Sleep(2000000)
	require.Equal(t, uint64(13), platformTicks())

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x50000,
		Target:       0x50000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  13,
	}, *timer)
}

func TestInterpolation3(t *testing.T) {
	PlatformTicks = platformTicks
	p := noxtest.MockPlatform{}
	platform.Set(&p)

	timer := &Timer{}
	timer.Init(1)
	timer.SetParams(10, 10)
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x10000,
		DeltaPerTick: 0x10000,
		MaxTickDelta: 10,
		LastUpdated:  0,
	}, *timer)

	platform.Sleep(10100000)
	require.Equal(t, uint64(10), platformTicks())
	timer.Update()
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x10000,
		DeltaPerTick: 0x10000,
		MaxTickDelta: 10,
		LastUpdated:  0,
	}, *timer)

	timer.SetInterp(0x2000)
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000,
		Target:       0x20000000,
		DeltaPerTick: 0x10000,
		MaxTickDelta: 10,
		LastUpdated:  10,
	}, *timer)
	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000,
		Target:       0x20000000,
		DeltaPerTick: 0x10000,
		MaxTickDelta: 10,
		LastUpdated:  10,
	}, *timer)

	platform.Sleep(20000000000)
	require.Equal(t, uint64(20010), platformTicks())

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 10*0x10000,
		Target:       0x20000000,
		DeltaPerTick: 0x10000,
		MaxTickDelta: 10,
		LastUpdated:  20010,
	}, *timer)

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 10*0x10000,
		Target:       0x20000000,
		DeltaPerTick: 0x10000,
		MaxTickDelta: 10,
		LastUpdated:  20010,
	}, *timer)

	platform.Sleep(2000000)
	require.Equal(t, uint64(20012), platformTicks())

	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 12*0x10000,
		Target:       0x20000000,
		DeltaPerTick: 0x10000,
		MaxTickDelta: 10,
		LastUpdated:  20012,
	}, *timer)
}

func TestRawSet(t *testing.T) {
	PlatformTicks = platformTicks
	p := noxtest.MockPlatform{}
	platform.Set(&p)

	timer := &Timer{}
	timer.Init(1)
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x10000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	platform.Sleep(10100000)
	require.Equal(t, uint64(10), platformTicks())

	timer.Update()
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x10000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	timer.SetRaw(0x2000)
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x20000000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	timer.Update()
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x20000000,
		Target:       0x20000000,
		DeltaPerTick: 1073741,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)
}

func TestSetParams(t *testing.T) {
	PlatformTicks = platformTicks
	p := noxtest.MockPlatform{}
	platform.Set(&p)

	timer := &Timer{}
	timer.Init(1)
	// So Current will increase 0x10000(65536) per 1000 tick
	// Due to integer division, it will increase 65 per tick
	timer.SetParams(1000, 1)
	require.Equal(t, Timer{
		Flags:        3,
		Current:      0x10000,
		Target:       0x10000,
		DeltaPerTick: 65,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)
	timer.SetInterp(0x2000)
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000,
		Target:       0x20000000,
		DeltaPerTick: 65,
		MaxTickDelta: 1000,
		LastUpdated:  0,
	}, *timer)

	platform.Sleep(1100000)
	require.Equal(t, uint64(1), platformTicks())
	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 65,
		Target:       0x20000000,
		DeltaPerTick: 65,
		MaxTickDelta: 1000,
		LastUpdated:  1,
	}, *timer)

	platform.Sleep(9000000)
	require.Equal(t, uint64(10), platformTicks())
	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 65*10,
		Target:       0x20000000,
		DeltaPerTick: 65,
		MaxTickDelta: 1000,
		LastUpdated:  10,
	}, *timer)

	platform.Sleep(990100000)
	require.Equal(t, uint64(1000), platformTicks())
	timer.Update()
	require.Equal(t, Timer{
		Flags:        2,
		Current:      0x10000 + 65*1000,
		Target:       0x20000000,
		DeltaPerTick: 65,
		MaxTickDelta: 1000,
		LastUpdated:  1000,
	}, *timer)
}
