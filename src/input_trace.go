package opennox

import (
	"strconv"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/legacy"
)

const maxTracedMouseResults = 128

type tracedPickup struct {
	id       uint64
	deadline time.Time
}

type mouseInputTrace struct {
	*inputtrace.Recorder
	pickups map[uint32]tracedPickup
	results []inputtrace.Event
	drawn   int

	drawnMotionID     uint64
	pendingMotionID   uint64
	submittedMotionID uint64

	pendingControls [ctrlEventCap]uint64
	prepared        []inputtrace.ControlMark

	lastAnimation uint32
	lastSprite    int
	sawAnimation  bool
}

func (c *Client) startMouseInputTrace(recorder *inputtrace.Recorder) {
	c.mouseInputTrace = &mouseInputTrace{Recorder: recorder, pickups: make(map[uint32]tracedPickup)}
	c.ctrl.mouseTrace = c.mouseInputTrace
	c.Inp.SetMouseTrace(recorder)
}

func (t *mouseInputTrace) pickupRequest(id uint64, code uint32, queued bool, frame uint32) {
	now := time.Now()
	event := inputtrace.Event{Stage: "pickup_rejected", ID: id, Object: code, Frame: frame, At: now}
	if queued {
		event.Stage = "pickup_requested"
	}
	t.Record(event)
	if !queued || code == 0 {
		return
	}
	for key, pickup := range t.pickups {
		if !now.Before(pickup.deadline) {
			delete(t.pickups, key)
		}
	}
	if earlier, ok := t.pickups[code]; ok {
		event.Stage = "pickup_correlation_ambiguous"
		if earlier.id != 0 {
			event.ID = earlier.id
			t.Record(event)
		}
		event.ID = id
		t.Record(event)
		id = 0
	} else if len(t.pickups) == maxTracedMouseResults {
		event.Stage = "pickup_tracking_limit"
		t.Record(event)
		return
	}
	t.pickups[code] = tracedPickup{id, now.Add(5 * time.Second)}
}

// ObserveInventoryPickup records the client applying the authoritative inventory report.
func (c *Client) ObserveInventoryPickup(code uint32, applied bool) {
	t := c.mouseInputTrace
	if t == nil {
		return
	}
	pickup, ok := t.pickups[code]
	delete(t.pickups, code)
	now := time.Now()
	if !ok || !now.Before(pickup.deadline) {
		return
	}
	stage := "pickup_applied"
	if !applied {
		stage = "pickup_apply_failed"
	}
	event := inputtrace.Event{Stage: stage, ID: pickup.id, Object: code, Frame: c.srv.Frame(), At: now}
	t.Record(event)
	if applied && pickup.id != 0 {
		t.trackFrameAfter(event)
	}
}

func (t *mouseInputTrace) trackFrameAfter(event inputtrace.Event) {
	if len(t.results) == maxTracedMouseResults {
		event.Detail, event.Stage = event.Stage, "frame_tracking_limit"
		t.Record(event)
		return
	}
	t.results = append(t.results, event)
}

func (t *mouseInputTrace) frameSubmitted(frame uint32) {
	if t.drawn == 0 && t.pendingMotionID == 0 {
		return
	}
	now := time.Now()
	if id := t.pendingMotionID; id != 0 {
		t.Record(inputtrace.Event{Stage: "cursor_frame_submitted", MotionID: id, Frame: frame, At: now})
		t.submittedMotionID = id
		t.pendingMotionID = 0
	}
	for _, event := range t.results[:t.drawn] {
		event.Detail, event.Stage = event.Stage, "frame_submitted"
		event.Frame, event.At = frame, now
		t.Record(event)
	}
	t.results = t.results[:copy(t.results, t.results[t.drawn:])]
	t.drawn = 0
}

func (t *mouseInputTrace) cursorDrawn(id uint64, frame uint32) {
	t.pendingMotionID = 0
	if id <= t.submittedMotionID {
		return
	}
	t.pendingMotionID = id
	if id > t.drawnMotionID {
		t.drawnMotionID = id
		t.Record(inputtrace.Event{Stage: "cursor_drawn", MotionID: id, Frame: frame})
	}
}

func (t *mouseInputTrace) animationDrawn(animation uint32, sprite int, frame uint32) {
	if !t.sawAnimation || t.lastAnimation != animation || sprite < t.lastSprite {
		event := inputtrace.Event{
			Stage: "local_animation_drawn", Frame: frame,
			Detail: "animation=" + strconv.FormatUint(uint64(animation), 10) + " sprite=" + strconv.Itoa(sprite),
		}
		t.Record(event)
		t.trackFrameAfter(event)
	}
	t.lastAnimation, t.lastSprite, t.sawAnimation = animation, sprite, true
}

func (t *mouseInputTrace) reset() {
	clear(t.pickups)
	t.results = t.results[:0]
	t.drawn, t.sawAnimation = 0, false
	t.pendingMotionID = 0
	clear(t.pendingControls[:])
	t.prepared = t.prepared[:0]
}

func (c *Client) requestMousePickup(button int, target *client.Drawable) {
	queued := legacy.TryQueueItemPickup(target)
	if t := c.mouseInputTrace; t != nil {
		id := c.Inp.MouseEdgeID(seat.MouseButton(button))
		if id != 0 {
			code := target.NetCode32
			if code >= 0x8000 {
				code = 0
			}
			t.pickupRequest(id, code, queued, c.srv.Frame())
		}
	}
}

func (c *CtrlEventHandler) mouseBindingEdge(binding *CtrlEventBinding) uint64 {
	if c.mouseTrace == nil {
		return 0
	}
	var id uint64
	for _, key := range binding.keys {
		var button seat.MouseButton
		switch key {
		case keybind.KeyLeftMouse:
			button = seat.MouseButtonLeft
		case keybind.KeyRightMouse:
			button = seat.MouseButtonRight
		case keybind.KeyMiddleMouse:
			button = seat.MouseButtonMiddle
		default:
			continue
		}
		if edge := noxClient.Inp.MouseEdgeID(button); edge != 0 {
			if id != 0 {
				// A chord with multiple fresh mouse edges has no single source.
				return 0
			}
			id = edge
		}
	}
	return id
}

func (c *CtrlEventHandler) queueMouseControl(code player.CtrlCode, data uint32, freshAction bool, id uint64) {
	index := c.pendingWriteIndex
	c.enqueueControl(code, data, freshAction)
	if id == 0 {
		return
	}
	stage := "control_rejected"
	if index != c.pendingWriteIndex {
		c.mouseTrace.pendingControls[index] = id
		stage = "control_queued"
	}
	c.mouseTrace.recordControl(stage, id, noxServer.Frame(), code, "")
}

func (t *mouseInputTrace) recordControl(stage string, id uint64, frame uint32, code player.CtrlCode, detail string) {
	t.Record(inputtrace.Event{Stage: stage, ID: id, Frame: frame, Control: code.String(), Detail: detail})
}

func (s *Server) observeMouseControl(id uint64, code player.CtrlCode, result string) {
	if id == 0 || noxClient == nil || noxClient.srv != s || noxClient.mouseInputTrace == nil {
		return
	}
	trace := noxClient.mouseInputTrace
	if result == "" {
		trace.recordControl("control_simulated", id, s.Frame(), code, "")
		return
	}
	event := inputtrace.Event{Stage: result, ID: id, Frame: s.Frame(), Control: code.String()}
	trace.Record(event)
	trace.trackFrameAfter(event)
}
