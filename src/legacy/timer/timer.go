package timer

import (
	"unsafe"
)

type Timer struct {
	Flags        uint32 // PE32 +0x00. Mask 0x01 selects raw assignment. Mask 0x02 records an update.
	Current      uint32 // PE32 +0x04. Current fixed-point value.
	Target       uint32 // PE32 +0x08. Target shifted left by 16 at 00486332 and 00486378.
	DeltaPerTick uint32 // PE32 +0x0C. Interpolation step stored at 00486398.
	MaxTickDelta uint64 // PE32 +0x10. Elapsed-tick limit stored at 00486394 and 0048639F.
	LastUpdated  uint64 // PE32 +0x18. Tick of the last interpolation update.
}

var _ = [1]struct{}{}[32-unsafe.Sizeof(Timer{})]

func (timer *Timer) C() unsafe.Pointer {
	return unsafe.Pointer(timer)
}

type TimerGroup struct {
	// GAME.EXE 0043F060 uses gain at PE32 +0x00, playback-rate percentage
	// at +0x20, and stereo pan at +0x40. Center pan is 0x2000.
	Timers [3]Timer
}

var _ = [1]struct{}{}[96-unsafe.Sizeof(TimerGroup{})]

func (timerGroup *TimerGroup) C() unsafe.Pointer {
	return unsafe.Pointer(timerGroup)
}

func (t *Timer) Init(target int32) bool {
	return t.Initialize_4862E0(target)
}

func (t *Timer) Initialize_4862E0(target int32) bool {
	t.Flags = 0
	t.LastUpdated = uint64(PlatformTicks())
	t.SetInterpolationParams_486380(0x3E8, 0, 0x4000)
	t.SetRawTarget_486320(uint32(target))
	return t.Advance_4863B0()
}

func (t *Timer) SetParams(maxTickDelta, interpolationRange uint32) {
	t.SetInterpolationParams_486380(maxTickDelta, 0, interpolationRange)
}

func (t *Timer) SetInterpolationParams_486380(maxTickDeltaLow uint32, maxTickDeltaHigh int32, interpolationRange uint32) {
	delta := (interpolationRange << 16) / maxTickDeltaLow
	t.MaxTickDelta = uint64(maxTickDeltaLow) | uint64(uint32(maxTickDeltaHigh))<<32
	t.DeltaPerTick = delta
}

func (t *Timer) SetRaw(target uint32) {
	t.SetRawTarget_486320(target)
}

func (t *Timer) SetRawTarget_486320(target uint32) {
	t.Flags |= 1
	t.Target = target << 16
}

func (t *Timer) SetInterp(target uint32) {
	t.SetInterpolatedTarget_486350(target)
}

func (t *Timer) SetInterpolatedTarget_486350(target uint32) uint32 {
	previousTarget := t.Target
	result := previousTarget
	t.Flags &= 0xFFFFFFFE
	if t.Current == previousTarget {
		t.LastUpdated = PlatformTicks()
		result = uint32(t.LastUpdated)
	}
	t.Target = target << 16
	return result
}

func (t *Timer) Update() bool {
	return t.Advance_4863B0()
}

// Advance_4863B0 applies the raw target or advances the interpolated value to the current tick.
func (t *Timer) Advance_4863B0() bool {
	diff := int32(t.Target) - int32(t.Current)
	if diff == 0 {
		return false
	}
	if (t.Flags & 1) != 0 {
		t.Current = t.Target
		t.Flags = t.Flags | 2
		return true
	}

	currentTick := PlatformTicks()
	tickDelta := currentTick - t.LastUpdated
	t.LastUpdated = currentTick
	if tickDelta > t.MaxTickDelta {
		tickDelta = t.MaxTickDelta
	}
	// GAME.EXE compares the wrapped interpolation step as a signed DWORD at 00486423 and 00486459.
	valueDelta := int32(uint32(tickDelta) * t.DeltaPerTick)
	if diff >= 0 {
		t.Current += uint32(min(valueDelta, diff))
	} else {
		t.Current -= uint32(min(valueDelta, -diff))
	}
	t.Flags |= 2
	return true
}

func (t *TimerGroup) Init() {
	t.Initialize_4864A0()
}

func (t *TimerGroup) Initialize_4864A0() {
	t.Timers[0].Initialize_4862E0(0x4000)
	t.Timers[1].Initialize_4862E0(100)
	t.Timers[2].Initialize_4862E0(0x2000)
	t.Timers[1].SetInterpolationParams_486380(0x3E8, 0, 10)
	t.Timers[0].SetInterpolationParams_486380(0x3E8, 0, 0x4000)
	t.Timers[2].SetInterpolationParams_486380(0x3E8, 0, 0x4000)
	t.Timers[0].SetRawTarget_486320(0x4000)
}

// SetAudioEventTimerInterpolationLimit_453000 changes all three event timers.
// The regular initializer above uses a different range for playback rate.
func (t *TimerGroup) SetAudioEventTimerInterpolationLimit_453000(limit uint64) {
	for i := range t.Timers {
		t.Timers[i].SetInterpolationParams_486380(uint32(limit), int32(limit>>32), 0x4000)
	}
}

func (t *TimerGroup) Update() {
	t.Advance_486520()
}

func (t *TimerGroup) Advance_486520() bool {
	t.Timers[0].Advance_4863B0()
	t.Timers[1].Advance_4863B0()
	return t.Timers[2].Advance_4863B0()
}

func (t *TimerGroup) IsUpdated() bool {
	return t.HasUpdates_486550()
}

func (t *TimerGroup) HasUpdates_486550() bool {
	return t.Timers[0].Flags&2 != 0 || t.Timers[1].Flags&2 != 0 || t.Timers[2].Flags&2 != 0
}

func (t *TimerGroup) Mix(source *TimerGroup) {
	t.Mix_486570(source)
}

// Mix_486570 applies the source gain, playback-rate percentage, and pan in order.
func (t *TimerGroup) Mix_486570(source *TimerGroup) {
	t.Timers[0].SetRawTarget_486320(((source.Timers[0].Current) >> 16) * ((t.Timers[0].Current) >> 16) / 0x4000)
	t.Timers[0].Advance_4863B0()
	rateProduct := (source.Timers[1].Current >> 16) * (t.Timers[1].Current >> 16)
	// 004865B1 divides the wrapped product as a signed DWORD.
	t.Timers[1].SetRawTarget_486320(uint32(int32(rateProduct) / 100))
	t.Timers[1].Advance_4863B0()
	if source.Timers[2].Current>>16 == 0x2000 {
		t.Timers[2].Advance_4863B0()
		return
	}
	mixedPan := int32((t.Timers[2].Current >> 16) + (source.Timers[2].Current >> 16) - 0x2000)
	if mixedPan >= 0 {
		if mixedPan > 0x4000 {
			mixedPan = 0x4000
		}
	} else {
		mixedPan = 0
	}
	t.Timers[2].SetRawTarget_486320(uint32(mixedPan))
	t.Timers[2].Advance_4863B0()
}

func TimerGroupClearUpdated(self *TimerGroup) {
	self.ClearUpdates_486620()
}

func (t *TimerGroup) ClearUpdated() {
	t.ClearUpdates_486620()
}

func (t *TimerGroup) ClearUpdates_486620() {
	t.Timers[0].Flags &= 0xFFFFFFFD
	t.Timers[2].Flags &= 0xFFFFFFFD
	t.Timers[1].Flags &= 0xFFFFFFFD
}
