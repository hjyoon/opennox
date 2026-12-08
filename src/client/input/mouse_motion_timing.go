package input

import (
	"image"
	"time"

	"github.com/opennox/opennox/v1/internal/inputtrace"
)

type mouseMotionTiming struct {
	id, pressID    uint64
	source, queued time.Time
	recorded       bool
}

// MouseMotionID identifies the movement currently reflected in the cursor.
// A reset, warp or position change without a motion sample has no ID.
func (h *Handler) MouseMotionID() uint64 {
	return h.m.appliedMotionID
}

func (h *mouseHandler) traceMotionArrival(motion *mouseMotionTiming) {
	if motion == nil || motion.recorded {
		return
	}
	motion.recorded = true
	event := inputtrace.Event{MotionID: motion.id, PressID: motion.pressID}
	if !motion.source.IsZero() {
		event.Stage, event.At = "motion_sdl_event", motion.source
		h.trace.Record(event)
	}
	event.Stage, event.At = "motion_queued", motion.queued
	h.trace.Record(event)
}

func (h *mouseHandler) traceMotionBatch(batch []noxMouseEvent, oldPosition image.Point, tick uint) {
	// Record the newest arrival even if clicks are keeping it in the queue.
	// Also retain the sample responsible for the position this tick exposes.
	h.traceMotionArrival(h.recentMotion)
	h.recentMotion = nil
	if h.focusLost {
		return
	}
	if oldPosition != h.cur.pos {
		h.appliedMotionID = 0
	}
	for i := len(batch) - 1; i >= 0; i-- {
		e := batch[i]
		if h.clampMousePos(e.Pos) != h.cur.pos {
			break
		}
		if e.motion != nil {
			h.traceMotionArrival(e.motion)
			h.appliedMotionID = e.motion.id
			h.trace.Record(inputtrace.Event{
				Stage: "motion_applied", MotionID: e.motion.id, PressID: e.motion.pressID, Tick: tick,
			})
			break
		}
	}
}
