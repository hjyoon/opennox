package input

import (
	"bytes"
	"encoding/json"
	"image"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/internal/inputtrace"
)

type mouseWarpSeat struct {
	*seatheadless.Seat
	pos image.Point
}

func (s *mouseWarpSeat) WarpMouse(pos image.Point) {
	s.pos = pos
}

func TestChangeMousePosRebasesNextMotion(t *testing.T) {
	for _, tc := range []struct {
		name     string
		relative bool
	}{
		{name: "windowed"},
		{name: "fullscreen", relative: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := &mouseWarpSeat{Seat: seatheadless.New(image.Pt(1440, 1000))}
			t.Cleanup(func() { _ = st.Close() })
			var inp seat.Input = st
			if tc.relative {
				inp = st.Seat
			}
			h := New(slog.Default(), inp, false, 0)
			h.SetWinSize(image.Rect(80, 20, 1360, 980))
			h.SetDrawWinSize(image.Pt(640, 480))
			st.pos = h.DrawPosToWindow(image.Pt(114, 65))
			st.QueueInput(&seat.MouseMoveEvent{Pos: st.pos})
			h.Tick()

			target := image.Pt(408, 239)
			h.ChangeMousePos(target, true)
			h.Tick()
			require.Equal(t, target, h.GetMousePos(), "idle tick after moving the cursor")

			st.QueueInput(&seat.MouseWheelEvent{Wheel: 19})
			h.Tick()
			require.Equal(t, target, h.GetMousePos(), "wheel input after moving the cursor")

			delta := image.Pt(8, -4)
			st.pos = st.pos.Add(delta)
			st.QueueInput(&seat.MouseMoveEvent{
				Relative: tc.relative, Pos: st.pos, Rel: types.Point2f(delta),
			})
			h.Tick()
			require.Equal(t, image.Pt(412, 237), h.GetMousePos(), "first move from relocated cursor")
			require.Equal(t, image.Pt(4, -2), h.GetMouseRel())
		})
	}
}

func TestMouseButtonCountMatchesNativeInput(t *testing.T) {
	buttons := []seat.MouseButton{seat.MouseButtonLeft, seat.MouseButtonRight, seat.MouseButtonMiddle}
	if MouseButtonCount != len(buttons) {
		t.Fatalf("logical capacity=%d, supported buttons=%v", MouseButtonCount, buttons)
	}
	for _, button := range buttons {
		t.Run(toMouseBtn(button).String(), func(t *testing.T) {
			st := seatheadless.New(image.Pt(640, 480))
			t.Cleanup(func() { _ = st.Close() })
			h := New(slog.Default(), st, false, 0)
			h.SetDrawWinSize(image.Pt(640, 480))
			st.QueueInput(&seat.MouseMoveEvent{Pos: image.Pt(100, 100)})
			h.Tick()
			for _, pressed := range []bool{true, false} {
				st.QueueInput(&seat.MouseButtonEvent{Button: button, Pressed: pressed})
				h.Tick()
				want := NOX_MOUSE_UP
				if pressed {
					want = NOX_MOUSE_DOWN
				}
				if got := h.GetMouseState(button); got != ToMouseState(toMouseBtn(button), want) {
					t.Fatalf("pressed=%t: state=%d, want %d", pressed, got, ToMouseState(toMouseBtn(button), want))
				}
				for _, other := range buttons {
					if got := h.IsMousePressed(other); got != (pressed && other == button) {
						t.Fatalf("pressed=%t: button %v pressed=%t", pressed, other, got)
					}
				}
			}
			st.QueueInput(&seat.MouseWheelEvent{Wheel: 19})
			h.Tick()
			if h.GetMouseWheel() != 19 || MouseButtonCount != len(h.m.cur.btn) {
				t.Fatalf("wheel=%d, logical capacity=%d", h.GetMouseWheel(), MouseButtonCount)
			}
		})
	}
}

func TestMouseWheelPreservesDetentsAndTarget(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetDrawWinSize(image.Pt(640, 480))
	at, after := image.Pt(80, 100), image.Pt(400, 350)
	st.QueueInput(
		&seat.MouseMoveEvent{Pos: at},
		&seat.MouseWheelEvent{PreciseY: 0.25},
		&seat.MouseWheelEvent{PreciseY: 0.5},
	)
	h.Tick()
	require.Zero(t, h.GetMouseWheel())
	st.QueueInput(
		&seat.MouseWheelEvent{PreciseY: 0.25},
		&seat.MouseWheelEvent{Wheel: 3},
		&seat.MouseWheelEvent{Wheel: -2},
		&seat.MouseMoveEvent{Pos: after},
		&seat.MouseWheelEvent{Wheel: -1},
	)
	h.Tick()
	require.Equal(t, at, h.GetMousePos())
	require.Equal(t, int(NOX_MOUSE_WHEEL_UP), h.GetMouseWheel())
	require.Equal(t, 4, h.MouseWheelDelta())
	require.Equal(t, 2, h.MouseWheelEvents())
	h.ConsumeMouseWheel()
	require.Zero(t, h.GetMouseWheel())
	h.Tick()
	require.Equal(t, at, h.GetMousePos())
	require.Equal(t, -2, h.MouseWheelDelta(), "a reversal must reach the same window")
	h.Tick()
	require.Equal(t, after, h.GetMousePos())
	require.Equal(t, -1, h.MouseWheelDelta())
	h.Tick()
	require.Zero(t, h.MouseWheelDelta())
}

func TestMouseTapPreservesBothEdgesAtTheClickPosition(t *testing.T) {
	for _, button := range []seat.MouseButton{seat.MouseButtonLeft, seat.MouseButtonRight, seat.MouseButtonMiddle} {
		t.Run(toMouseBtn(button).String(), func(t *testing.T) {
			st := seatheadless.New(image.Pt(640, 480))
			t.Cleanup(func() { _ = st.Close() })
			h := New(slog.Default(), st, false, 0)
			h.SetDrawWinSize(image.Pt(640, 480))
			at := image.Pt(224, 455)
			after := image.Pt(20, 30)
			st.QueueInput(
				&seat.MouseMoveEvent{Pos: at},
				&seat.MouseButtonEvent{Button: button, Pressed: true},
				&seat.MouseButtonEvent{Button: button},
				&seat.MouseMoveEvent{Pos: after},
			)
			require.True(t, h.PollPendingControls())
			h.Tick()
			require.Equal(t, ToMouseState(toMouseBtn(button), NOX_MOUSE_DOWN), h.GetMouseState(button))
			require.True(t, h.IsMousePressed(button))
			require.Equal(t, at, h.GetMousePos())
			require.True(t, h.PollPendingControls(), "the release should wake the next gameplay frame")
			h.Tick()
			require.Equal(t, ToMouseState(toMouseBtn(button), NOX_MOUSE_UP), h.GetMouseState(button))
			require.False(t, h.IsMousePressed(button))
			require.Equal(t, at, h.GetMousePos())
			require.False(t, h.PollPendingControls(), "only motion remains")
			h.Tick()
			require.Zero(t, h.GetMouseState(button))
			require.Equal(t, after, h.GetMousePos())
		})
	}
}

func TestMouseMotionBurstKeepsButtonsAndWarp(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetDrawWinSize(image.Pt(640, 480))
	// A button can arrive before the first motion event after opening a window.
	st.QueueInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	h.Tick()
	require.Equal(t, NOX_MOUSE_LEFT_DOWN, h.GetMouseState(seat.MouseButtonLeft))
	for i := 0; i < 600; i++ {
		st.QueueInput(&seat.MouseMoveEvent{Relative: true, Rel: types.Pointf{X: 1}})
	}
	st.QueueInput(
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
		&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true},
		&seat.MouseMoveEvent{Pos: image.Pt(50, 50)},
	)
	h.Tick()
	require.Equal(t, NOX_MOUSE_LEFT_DRAG_END, h.GetMouseState(seat.MouseButtonLeft))
	require.Equal(t, NOX_MOUSE_RIGHT_DOWN, h.GetMouseState(seat.MouseButtonRight))
	require.Equal(t, image.Pt(600, 0), h.GetMousePos())

	// A game action can move the cursor during the same frame as the click.
	warp := image.Pt(408, 239)
	h.ChangeMousePos(warp, true)
	h.Tick()
	require.Equal(t, warp, h.GetMousePos())
	require.Equal(t, NOX_MOUSE_RIGHT_PRESSED, h.GetMouseState(seat.MouseButtonRight))
}

func TestMouseStateCode(t *testing.T) {
	states := []MouseStateCode{
		NOX_MOUSE_LEFT_DOWN,
		NOX_MOUSE_LEFT_DRAG_END,
		NOX_MOUSE_LEFT_UP,
		NOX_MOUSE_LEFT_PRESSED,
		NOX_MOUSE_RIGHT_DOWN,
		NOX_MOUSE_RIGHT_DRAG_END,
		NOX_MOUSE_RIGHT_UP,
		NOX_MOUSE_RIGHT_PRESSED,
		NOX_MOUSE_MIDDLE_DOWN,
		NOX_MOUSE_MIDDLE_DRAG_END,
		NOX_MOUSE_MIDDLE_UP,
		NOX_MOUSE_MIDDLE_PRESSED,
	}
	for i, btn := range []MouseButton{
		-1, NOX_MOUSE_LEFT, NOX_MOUSE_RIGHT, NOX_MOUSE_MIDDLE,
	} {
		t.Run(btn.String(), func(t *testing.T) {
			for j, st := range []MouseState{
				NOX_MOUSE_DOWN, NOX_MOUSE_DRAG_END, NOX_MOUSE_UP, NOX_MOUSE_PRESSED,
			} {
				t.Run(st.String(), func(t *testing.T) {
					bst := ToMouseState(btn, st)
					t.Log(bst)
					if i != 0 {
						require.Equal(t, states[4*(i-1)+j], bst)
					}
					btn2, st2 := bst.Split()
					require.Equal(t, btn, btn2)
					require.Equal(t, st, st2)
				})
			}
		})
	}
}

func TestWorldTapsRetainPressPositionsWithoutReleaseFrames(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetDrawWinSize(image.Pt(640, 480))

	first, second := image.Pt(210, 260), image.Pt(460, 160)
	after := image.Pt(310, 275)
	st.QueueInput(
		&seat.MouseMoveEvent{Pos: first},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		&seat.MouseMoveEvent{Pos: after},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
		&seat.MouseMoveEvent{Pos: second},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		// The windowed SDL backend reports the button position before each edge.
		&seat.MouseMoveEvent{Pos: second},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
	)
	for _, pos := range []image.Point{first, second} {
		h.Tick()
		require.Equal(t, pos, h.GetMousePos())
		h.CompleteWorldLeftTap()
		require.Equal(t, pos, h.GetMousePos(), "the action still uses the press position")
		require.Equal(t, NOX_MOUSE_LEFT_DOWN, h.GetMouseState(seat.MouseButtonLeft))
		require.False(t, h.MouseAction(keybind.KeyLeftMouse, keybind.EventAction))
		require.False(t, h.IsMousePressed(seat.MouseButtonLeft))
	}
	require.False(t, h.PollPendingControls())
	h.Tick()
	require.Zero(t, h.GetMouseState(seat.MouseButtonLeft))
}

func TestWorldAttackBurstPreservesNextTargetAndControl(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetDrawWinSize(image.Pt(640, 480))
	tap := func(pos image.Point) {
		st.QueueInput(
			&seat.MouseMoveEvent{Pos: pos},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
			&seat.MouseMoveEvent{Pos: pos.Add(image.Pt(1, 0))},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
		)
	}

	firstAttack := image.Pt(210, 260)
	item := image.Pt(280, 200)
	for i := range 16 {
		tap(firstAttack.Add(image.Pt(0, i%2)))
	}
	tap(item)
	st.QueueInput(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true})
	h.Tick()
	require.True(t, h.CompleteWorldLeftTap())
	h.CoalesceWorldLeftTaps(func(pos image.Point) bool { return pos != item })
	require.Equal(t, firstAttack, h.GetMousePos())
	require.Equal(t, NOX_MOUSE_LEFT_DOWN, h.GetMouseState(seat.MouseButtonLeft))
	require.False(t, h.IsMousePressed(seat.MouseButtonLeft))

	h.Tick()
	require.Equal(t, item, h.GetMousePos())
	require.Equal(t, NOX_MOUSE_LEFT_DOWN, h.GetMouseState(seat.MouseButtonLeft))
	require.True(t, h.CompleteWorldLeftTap())
	h.Tick()
	require.Equal(t, item.Add(image.Pt(1, 0)), h.GetMousePos())
	require.Equal(t, NOX_MOUSE_RIGHT_DOWN, h.GetMouseState(seat.MouseButtonRight))
}

type mouseTraceBuffer struct{ bytes.Buffer }

func (*mouseTraceBuffer) Close() error { return nil }

func TestMouseTraceDoesNotAttributeCoalescedClicksToControls(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetDrawWinSize(image.Pt(640, 480))
	out := new(mouseTraceBuffer)
	trace := inputtrace.New(out)
	t.Cleanup(func() {
		if trace != nil {
			_ = trace.Close()
		}
	})
	h.SetMouseTrace(trace)
	first, next := image.Pt(210, 260), image.Pt(280, 200)
	for _, pos := range []image.Point{first, first, next} {
		st.QueueInput(
			&seat.MouseMoveEvent{Pos: pos},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
		)
	}
	h.Tick()
	require.Equal(t, uint64(1), h.MouseEdgeID(seat.MouseButtonLeft))
	require.True(t, h.CompleteWorldLeftTap())
	h.CoalesceWorldLeftTaps(func(pos image.Point) bool { return pos == first })
	require.Equal(t, uint64(1), h.MouseEdgeID(seat.MouseButtonLeft))
	h.Tick()
	require.Equal(t, uint64(5), h.MouseEdgeID(seat.MouseButtonLeft))
	h.SetMouseState(seat.MouseButtonLeft, 0)
	require.Zero(t, h.MouseEdgeID(seat.MouseButtonLeft))
	err := trace.Close()
	trace = nil
	require.NoError(t, err)

	stages := make(map[uint64][]string)
	records := json.NewDecoder(out)
	for {
		var e inputtrace.Event
		err := records.Decode(&e)
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		stages[e.ID] = append(stages[e.ID], e.Stage)
	}
	require.Equal(t, []string{"queued", "applied"}, stages[1])
	require.Equal(t, []string{"queued", "world_release_completed"}, stages[2])
	require.Equal(t, []string{"queued", "coalesced_world_tap"}, stages[3])
	require.Equal(t, []string{"queued", "coalesced_world_tap"}, stages[4])
	require.Equal(t, []string{"queued", "applied", "cursor_consumed"}, stages[5])
}

func TestMouseMotionTraceRecordsArrivalBeforeItCanPassAClick(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetDrawWinSize(image.Pt(640, 480))
	out := new(mouseTraceBuffer)
	trace := inputtrace.New(out)
	t.Cleanup(func() { _ = trace.Close() })
	h.SetMouseTrace(trace)

	at, after := image.Pt(220, 250), image.Pt(420, 180)
	st.QueueInput(
		&seat.MouseMoveEvent{Pos: at},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		&seat.MouseMoveEvent{Pos: after, Timestamp: time.Now()},
	)
	h.Tick()
	require.Equal(t, at, h.GetMousePos())
	require.Equal(t, uint64(1), h.MouseMotionID())
	require.Equal(t, uint64(1), h.MouseEdgeID(seat.MouseButtonLeft))
	h.Tick()
	require.Equal(t, after, h.GetMousePos())
	require.Equal(t, uint64(2), h.MouseMotionID())
	require.NoError(t, trace.Close())

	var motion, readPress []string
	dec := json.NewDecoder(out)
	for {
		var e inputtrace.Event
		err := dec.Decode(&e)
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		if e.MotionID == 2 {
			require.Equal(t, uint64(1), e.PressID)
			motion = append(motion, e.Stage)
		}
		if e.MotionID == 2 || e.ID == 1 && e.Stage == "applied" {
			readPress = append(readPress, e.Stage)
		}
	}
	require.Equal(t, []string{"motion_sdl_event", "motion_queued", "motion_applied"}, motion)
	require.Equal(t, []string{"motion_sdl_event", "motion_queued", "applied", "motion_applied"}, readPress)
}

func TestWorldTapRetainsInterleavedWheelAndHeldPress(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetDrawWinSize(image.Pt(640, 480))

	st.QueueInput(
		&seat.MouseMoveEvent{Pos: image.Pt(200, 150)},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		&seat.MouseMoveEvent{Pos: image.Pt(250, 175)},
		&seat.MouseWheelEvent{Wheel: 1},
		&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
	)
	h.Tick()
	h.CompleteWorldLeftTap()
	require.True(t, h.IsMousePressed(seat.MouseButtonLeft))
	h.Tick()
	require.Equal(t, image.Pt(250, 175), h.GetMousePos())
	require.Equal(t, int(NOX_MOUSE_WHEEL_UP), h.GetMouseWheel())
	require.Equal(t, NOX_MOUSE_LEFT_DRAG_END, h.GetMouseState(seat.MouseButtonLeft))
}
