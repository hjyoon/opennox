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
	t.Flags = 0
	t.LastUpdated = uint64(PlatformTicks())
	t.SetParams(uint32(0x3E8), uint32(0x4000))
	t.SetRaw(uint32(target))
	return t.Update()
}

func (t *Timer) SetParams(maxTickDelta, interpolationRange uint32) {
	t.MaxTickDelta = uint64(maxTickDelta)
	t.DeltaPerTick = (uint32(interpolationRange) << 16) / maxTickDelta
}

func (t *Timer) SetRaw(target uint32) {
	t.Flags |= 1
	t.Target = target << 16
}

func (t *Timer) SetInterp(target uint32) {
	t.Flags &= 0xFFFFFFFE
	if t.Current == t.Target {
		ticks := uint64(PlatformTicks())
		t.LastUpdated = ticks
	}
	t.Target = target << 16
}

// Based on self's mode(raw or interp), it will update the value to be current tick
func (t *Timer) Update() bool {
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
	valueDelta := uint32(tickDelta) * t.DeltaPerTick
	if diff >= 0 {
		if valueDelta < uint32(diff) {
			t.Current += valueDelta
		} else {
			t.Current += uint32(diff)
		}
	} else {
		if valueDelta <= uint32(-diff) {
			t.Current -= valueDelta
		} else {
			t.Current += uint32(diff)
		}
	}
	t.Flags |= 2
	return true
}

func (t *TimerGroup) Init() {
	t.Timers[0].Init(int32(0x4000))
	t.Timers[1].Init(int32(100))
	t.Timers[2].Init(int32(0x2000))
	t.Timers[0].SetParams(uint32(0x3E8), uint32(0x4000))
	t.Timers[1].SetParams(uint32(0x3E8), uint32(10))
	t.Timers[2].SetParams(uint32(0x3E8), uint32(0x4000))
	t.Timers[0].SetRaw(uint32(0x4000))
}

func (t *TimerGroup) Update() {
	t.Timers[0].Update()
	t.Timers[1].Update()
	t.Timers[2].Update()
}

// Return true if any of self has been updated
func (t *TimerGroup) IsUpdated() bool {
	return t.Timers[0].Flags&2 != 0 || t.Timers[1].Flags&2 != 0 || t.Timers[2].Flags&2 != 0
}

// Mix applies the gain, playback-rate percentage, and pan from source as in GAME.EXE 00486570.
func (t *TimerGroup) Mix(source *TimerGroup) {
	t.Timers[0].SetRaw(((source.Timers[0].Current) >> 16) * ((t.Timers[0].Current) >> 16) / 0x4000)
	t.Timers[0].Update()
	t.Timers[1].SetRaw(((source.Timers[1].Current) >> 16) * ((t.Timers[1].Current) >> 16) / 100)
	t.Timers[1].Update()
	if source.Timers[2].Current>>16 == 0x2000 {
		t.Timers[2].Update()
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
	t.Timers[2].SetRaw(uint32(mixedPan))
	t.Timers[2].Update()
}

func TimerGroupClearUpdated(self *TimerGroup) {
	self.ClearUpdated()
}

// Remove clear bit of all timers in self
func (t *TimerGroup) ClearUpdated() {
	t.Timers[0].Flags &= 0xFFFFFFFD
	t.Timers[2].Flags &= 0xFFFFFFFD
	t.Timers[1].Flags &= 0xFFFFFFFD
}
