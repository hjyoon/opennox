package sdl

import (
	"testing"
	"time"

	"github.com/opennox/libs/client/seat"
)

func TestNativeMouseTimingRequiresCompleteMatchingPoll(t *testing.T) {
	for _, test := range []struct {
		name       string
		queued     bool
		button     seat.MouseButton
		extraEvent bool
		matches    bool
	}{
		{name: "matched", button: seat.MouseButtonRight, matches: true},
		{name: "foreign buttons", button: seat.MouseButtonLeft},
		{name: "leftover SDL buttons", queued: true, button: seat.MouseButtonRight},
		{name: "extra AppKit edge", button: seat.MouseButtonRight, extraEvent: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var trace nativeMouseTrace
			dispatch := time.Now()
			at := dispatch.Add(-800 * time.Millisecond)
			trace.nativeEvent(seat.MouseButtonRight, true, at, dispatch) // Outside the poll.
			trace.begin(test.queued)
			trace.nativeEvent(test.button, true, at, dispatch)
			if test.extraEvent {
				trace.nativeEvent(test.button, false, at, dispatch)
			}
			called := false
			trace.sdlEvent(seat.MouseButtonRight, true).Resolve = func(eventAt, dispatchAt time.Time) {
				called = true
				if test.matches && (eventAt != at || dispatchAt != dispatch) {
					t.Fatalf("timing = %v, %v, want %v, %v", eventAt, dispatchAt, at, dispatch)
				}
				if !test.matches && (!eventAt.IsZero() || !dispatchAt.IsZero()) {
					t.Fatalf("unexpected association: %v, %v", eventAt, dispatchAt)
				}
			}
			trace.finish()
			if !called {
				t.Fatal("missing poll result")
			}
		})
	}
}
