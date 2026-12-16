package input

import (
	"image"
	"log/slog"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

func TestPollPendingControlsKeepsInputForTheFrame(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.Tick()
	before := h.CurrentSeq()
	if h.PollPendingControls() {
		t.Fatal("empty seat reported pending input")
	}
	st.QueueInput(&seat.MouseMoveEvent{Pos: image.Pt(100, 120)})
	if h.PollPendingControls() {
		t.Fatal("pointer motion alone must wait for the regular frame")
	}
	st.QueueInput(
		&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true},
		&seat.KeyboardEvent{Key: keybind.KeySpace, Pressed: true},
	)
	for i := 0; i < 4; i++ {
		if !h.PollPendingControls() || h.CurrentSeq() != before ||
			h.IsPressed(keybind.KeySpace) || h.IsMousePressed(seat.MouseButtonRight) {
			t.Fatal("poll applied or lost queued seat input")
		}
	}
	h.Tick()
	if h.PollPendingControls() || h.CurrentSeq() != before+1 ||
		!h.IsPressed(keybind.KeySpace) || !h.IsMousePressed(seat.MouseButtonRight) {
		t.Fatal("the next frame did not apply the pending input once")
	}
}

func TestKeyboardPressSurvivesReleaseInTheSameTick(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	const key = keybind.KeyF9
	press := &seat.KeyboardEvent{Key: key, Pressed: true}
	release := &seat.KeyboardEvent{Key: key}

	st.QueueInput(press, release)
	h.Tick()
	if !h.KeyPressedThisTick(key) || h.IsPressed(key) {
		t.Fatal("short tap should report a press without leaving the key held")
	}
	h.SetKeyFlag(key, true)
	if h.KeyPressedThisTick(key) {
		t.Fatal("an input consumed by the GUI should not reach a shortcut")
	}

	st.QueueInput(press)
	h.Tick()
	if !h.KeyPressedThisTick(key) || !h.IsPressed(key) {
		t.Fatal("the next press did not reach the input tick")
	}
	st.QueueInput(press)
	h.Tick()
	if h.KeyPressedThisTick(key) || !h.IsPressed(key) {
		t.Fatal("a repeated key-down should not act as a second press")
	}
	st.QueueInput(release)
	h.Tick()
	if h.KeyPressedThisTick(key) || h.IsPressed(key) {
		t.Fatal("a release should clear held state without a new press")
	}
}

func TestIdleSamePositionMotionUsesNormalHeadlessInput(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	h.SetWinSize(image.Rect(0, 0, 640, 480))
	h.SetDrawWinSize(image.Pt(640, 480))
	st.QueueInput(&seat.MouseMoveEvent{Pos: image.Pt(100, 120)})
	h.Tick()
	position := h.GetMousePos()
	for i := 0; i < 2701; i++ {
		h.Tick()
	}
	if h.IdleTicks_4308DE() <= 2700 {
		t.Fatalf("no-input delay=%d, want original idle threshold exceeded", h.IdleTicks_4308DE())
	}
	sequence := h.CurrentSeq()
	// Same canvas cursor position; no button, text, key, reset or direct
	// sequence write. This is the ordinary event used by the cloud setup.
	st.QueueInput(&seat.MouseMoveEvent{Pos: h.DrawPosToWindow(position)})
	h.Tick()
	if h.IdleTicks_4308DE() != 1 || h.CurrentSeq() != sequence+1 || h.GetMousePos() != position || h.GetMouseRel() != (image.Point{}) {
		t.Fatalf("delay=%d sequence=%d/%d cursor=%v/%v relative=%v", h.IdleTicks_4308DE(), h.CurrentSeq(), sequence+1, h.GetMousePos(), position, h.GetMouseRel())
	}
	for _, button := range []seat.MouseButton{seat.MouseButtonLeft, seat.MouseButtonRight, seat.MouseButtonMiddle} {
		if h.IsMousePressed(button) {
			t.Fatalf("motion pressed %v", button)
		}
	}
	if event := h.k.nextKeyEvent(); event != nil {
		t.Fatalf("motion produced keyboard input: %+v", event)
	}
	h.Tick()
	if h.IdleTicks_4308DE() != 2 {
		t.Fatalf("idle delay did not resume normally: %d", h.IdleTicks_4308DE())
	}
}

func TestIdleTicks4308DEUsesThePE32InputClock(t *testing.T) {
	for _, tc := range []struct {
		now, last uint64
		elapsed   uint32
	}{
		{2799, 100, 2699}, {2800, 100, 2700}, {2801, 100, 2701},
		{0x0a7c, 0xfffffff0, 2700}, {0x0a7d, 0xfffffff0, 2701},
		{0x100000001, 0, 1},
	} {
		handler := Handler{
			inputTick_699148:             uint(tc.now),
			lastInputActivityTick_69914C: uint(tc.last),
		}
		if got := handler.IdleTicks_4308DE(); got != tc.elapsed {
			t.Errorf("ticks now=%#x last=%#x: got %d, want %d", tc.now, tc.last, got, tc.elapsed)
		}
	}
}
