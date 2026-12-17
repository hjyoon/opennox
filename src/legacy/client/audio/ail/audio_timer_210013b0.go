//go:build !server

package ail

import (
	"sync"
	"time"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

const (
	milesTimerSlotCount       = 16     // Default preference 13 at 21001335.
	milesTimerDefaultPeriodUS = 10_000 // 21001901 initializes the period.
	milesTimerMaxElapsedMS    = 100    // 21001434 caps a single service pass.
)

type audioTimer struct {
	handle    Timer
	callback  func(uint32)
	user      uint32
	periodUS  uint32
	elapsedUS uint32
	running   bool
}

type audioTimerPool struct {
	sync.Mutex
	slots       [milesTimerSlotCount]audioTimer
	lastMS      uint32
	allocated   bool
	dispatching bool
}

var (
	audioTimers     audioTimerPool
	audioTimerEpoch = time.Now()
)

func RegisterTimer(f func(uint32)) Timer {
	if audioDebug {
		audioLog.Println("AIL_register_timer")
	}
	if useE2EMockAudio() {
		return Timer(handles.New())
	}
	audioTimers.Lock()
	defer audioTimers.Unlock()
	for i := range audioTimers.slots {
		slot := &audioTimers.slots[i]
		if slot.handle == 0 {
			*slot = audioTimer{
				handle:   Timer(handles.New()),
				callback: f,
				periodUS: milesTimerDefaultPeriodUS,
				user:     slot.user,
			}
			audioTimers.allocated = true
			return slot.handle
		}
	}
	return InvalidTimer
}

func (p *audioTimerPool) timer(h Timer) *audioTimer {
	if h == 0 || h == InvalidTimer {
		return nil
	}
	for i := range p.slots {
		if p.slots[i].handle == h {
			return &p.slots[i]
		}
	}
	return nil
}

func (h Timer) Release() {
	if audioDebug {
		audioLog.Println("AIL_release_timer_handle")
	}
	audioTimers.Lock()
	defer audioTimers.Unlock()
	if t := audioTimers.timer(h); t != nil {
		// Miles 21001AB0 frees the slot and leaves its user word at +8.
		*t = audioTimer{user: t.user}
	}
}

func (h Timer) Start() {
	if audioDebug {
		audioLog.Println("AIL_start_timer")
	}
	audioTimers.Lock()
	defer audioTimers.Unlock()
	if t := audioTimers.timer(h); t != nil {
		t.running = true
	}
}

func (h Timer) Stop() {
	if audioDebug {
		audioLog.Println("AIL_stop_timer")
	}
	audioTimers.Lock()
	defer audioTimers.Unlock()
	if t := audioTimers.timer(h); t != nil {
		t.running = false
	}
}

func (h Timer) SetFrequency(hertz uint) {
	if audioDebug {
		audioLog.Println("AIL_set_timer_frequency")
	}
	if hertz == 0 || hertz > 1_000_000 {
		return
	}
	audioTimers.Lock()
	defer audioTimers.Unlock()
	if t := audioTimers.timer(h); t != nil {
		t.periodUS = uint32(1_000_000 / hertz)
		t.elapsedUS = 0
	}
}

// SetUserData replaces the timer's Miles user word and returns the old value.
func (h Timer) SetUserData(value uint32) uint32 {
	audioTimers.Lock()
	defer audioTimers.Unlock()
	if t := audioTimers.timer(h); t != nil {
		previous := t.user
		t.user = value
		return previous
	}
	return 0
}

func (p *audioTimerPool) reset() {
	p.Lock()
	defer p.Unlock()
	clear(p.slots[:])
	p.lastMS = 0
	p.allocated = false
}

// ServiceTimers runs the callbacks due on Miles' clock.
func ServiceTimers() {
	audioTimers.service_210013B0(uint32(time.Since(audioTimerEpoch).Milliseconds()))
}

// service_210013B0 uses the Miles millisecond clock and microsecond periods.
// Delivery runs on the caller's thread so game callbacks can update engine state.
func (p *audioTimerPool) service_210013B0(nowMS uint32) {
	p.Lock()
	defer p.Unlock()
	if p.dispatching || !p.allocated {
		return
	}
	p.dispatching = true
	defer func() { p.dispatching = false }()

	var elapsedUS uint32
	if p.lastMS != 0 {
		elapsedUS = min(nowMS-p.lastMS, milesTimerMaxElapsedMS) * 1000
	}
	p.lastMS = nowMS
	for i := range p.slots {
		t := &p.slots[i]
		if !t.running {
			continue
		}
		t.elapsedUS += elapsedUS
		handle := t.handle
		// Stopping preserves the remainder and finishes this pass. Releasing
		// invalidates the callback owner even if the slot was reallocated.
		for t.handle == handle && t.elapsedUS >= t.periodUS {
			t.elapsedUS -= t.periodUS
			if f := t.callback; f != nil {
				p.call(f, t.user)
			}
		}
	}
}

func (p *audioTimerPool) call(f func(uint32), user uint32) {
	p.Unlock()
	defer p.Lock()
	f(user)
}
