package sdl

import (
	"time"

	"github.com/opennox/libs/client/seat"
)

const maxMouseTimingBatch = 128

type mouseTimingEdge struct {
	button  seat.MouseButton
	pressed bool
}

type nativeMouseSample struct {
	mouseTimingEdge
	at, dispatch time.Time
}

type sdlMouseSample struct {
	mouseTimingEdge
	timing *seat.NativeMouseTiming
}

type nativeMouseTrace struct {
	remove     func()
	polling    bool
	incomplete bool
	native     []nativeMouseSample
	sdl        []sdlMouseSample
}

// EnableNativeMouseTiming observes the application's native dispatch events
// when the active window backend supports it.
func (win *Window) EnableNativeMouseTiming() {
	if win.nativeMouseTrace != nil || win.win == nil {
		return
	}
	trace := new(nativeMouseTrace)
	trace.remove = observeNativeMouse(trace.nativeEvent)
	if trace.remove != nil {
		win.nativeMouseTrace = trace
	}
}

func (t *nativeMouseTrace) begin(hasQueuedButtons bool) {
	t.polling = true
	t.incomplete = hasQueuedButtons
}

func (t *nativeMouseTrace) nativeEvent(button seat.MouseButton, pressed bool, at, dispatch time.Time) {
	if !t.polling || t.incomplete {
		return
	}
	if len(t.native) == maxMouseTimingBatch {
		t.incomplete = true
		return
	}
	t.native = append(t.native, nativeMouseSample{
		mouseTimingEdge{button, pressed}, at, dispatch,
	})
}

func (t *nativeMouseTrace) sdlEvent(button seat.MouseButton, pressed bool) *seat.NativeMouseTiming {
	if len(t.sdl) == maxMouseTimingBatch {
		t.incomplete = true
		return nil
	}
	timing := new(seat.NativeMouseTiming)
	t.sdl = append(t.sdl, sdlMouseSample{mouseTimingEdge{button, pressed}, timing})
	return timing
}

func (t *nativeMouseTrace) finish() {
	// The two systems do not share an event ID. Require a complete one-to-one
	// sequence from this poll, including the button and direction.
	match := !t.incomplete && len(t.native) == len(t.sdl)
	for i := 0; match && i < len(t.sdl); i++ {
		match = t.sdl[i].mouseTimingEdge == t.native[i].mouseTimingEdge
	}
	for i, event := range t.sdl {
		if notify := event.timing.Resolve; notify != nil {
			if match {
				notify(t.native[i].at, t.native[i].dispatch)
			} else {
				notify(time.Time{}, time.Time{})
			}
		}
	}
	clear(t.sdl)
	t.sdl = t.sdl[:0]
	t.native = t.native[:0]
	t.polling = false
}
