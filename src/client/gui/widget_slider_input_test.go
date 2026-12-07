package gui

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/client/keybind"
)

func TestSliderKeyNotifiesOwnerBeforeMovingThumb(t *testing.T) {
	g := New(nil)
	defer func() {
		g.DestroyAll()
		g.alloc.Free()
	}()

	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 200, 200, nil)
	var slider *Window
	calls := 0
	owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 200, 200, func(_ *Window, event WindowEvent) WindowEventResp {
		if event.EventCode() != EventSliderChanged {
			return nil
		}
		calls++
		firstWord, value := event.EventArgsC()
		if firstWord != uintptr(slider.C()) || windowEventArg1Pointer(event, firstWord) != slider.C() || value != 42 {
			t.Fatalf("changed notification carries %#x, %d", firstWord, value)
		}
		if position := slider.LastChild().Offs(); position != image.Pt(23, 0) {
			t.Fatalf("thumb moved before notification, position %v", position)
		}
		return nil
	})
	draw := WindowData{Window: owner, Style: StyleHorizSlider}
	slider = NewSliderRaw(g, parent, StatusEnabled, 0, 0, 91, 17, &draw, &SliderData{Value: 40, Max: 100})
	if slider == nil {
		t.Fatal("cannot create slider")
	}
	slider.LastChild().SetPos(image.Pt(23, 0))

	slider.DispatchInputEvent(WindowKeyPress{Key: keybind.KeyUp, Pressed: true})
	if got := sliderData(slider).Value; got != 40 || calls != 0 {
		t.Fatalf("perpendicular arrow changed the value to %d and sent %d notifications", got, calls)
	}
	slider.DispatchInputEvent(WindowKeyPress{Key: keybind.KeyLeft, Pressed: true})
	if got := slider.LastChild().Offs(); got != image.Pt(34, 0) || calls != 1 {
		t.Fatalf("thumb after horizontal input is at %v with %d notifications", got, calls)
	}
	if EventRespBool(slider.DispatchInputEvent(WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})) {
		t.Fatal("slider consumed Return")
	}
}

func TestSliderMouseTrackingSelectsOriginalBackground(t *testing.T) {
	g := New(nil)
	defer func() {
		g.DestroyAll()
		g.alloc.Free()
	}()

	var notifications []int
	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 200, 200, func(_ *Window, event WindowEvent) WindowEventResp {
		if event.EventCode() == EventControlMouseEnter || event.EventCode() == EventControlMouseLeave {
			notifications = append(notifications, event.EventCode())
		}
		return nil
	})
	draw := WindowData{Window: parent, Style: StyleVertSlider, BgColorVal: 0x12340123,
		HlColorVal: 0x80000000, EnColorVal: 0x67e067e0}
	slider := NewSliderRaw(g, parent, StatusEnabled|StatusNoFocus, 0, 0, 17, 91, &draw, &SliderData{Max: 100})
	if slider == nil {
		t.Fatal("cannot create slider")
	}
	slider.DispatchInputEvent(&WindowMouseEnterLeave{Event: EventMouseEnter})
	if got := slider.DrawData().BgColorVal; got != draw.BgColorVal || len(notifications) != 0 {
		t.Fatalf("untracked hover changed background to %#x and sent %d notifications", got, len(notifications))
	}
	slider.DrawData().Style |= StyleMouseTrack
	slider.DispatchInputEvent(&WindowMouseEnterLeave{Event: EventMouseEnter})
	if got := slider.DrawData().BgColorVal; got != draw.HlColorVal {
		t.Fatalf("mouse enter background %#x, want %#x", got, draw.HlColorVal)
	}
	slider.DispatchInputEvent(&WindowMouseEnterLeave{Event: EventMouseLeave})
	if got := slider.DrawData().BgColorVal; got != draw.EnColorVal {
		t.Fatalf("mouse leave background %#x, want %#x", got, draw.EnColorVal)
	}
	if len(notifications) != 2 || notifications[0] != EventControlMouseEnter || notifications[1] != EventControlMouseLeave {
		t.Fatalf("mouse tracking notifications %v", notifications)
	}
}

func TestSliderProgrammaticValueUsesStoredScaleAndSignedRange(t *testing.T) {
	g := New(nil)
	defer func() {
		g.DestroyAll()
		g.alloc.Free()
	}()

	slider := NewSliderRaw(g, nil, StatusEnabled, 0, 0, 91, 17, &WindowData{Style: StyleHorizSlider}, &SliderData{Max: 100})
	if slider == nil {
		t.Fatal("cannot create slider")
	}
	state := sliderData(slider)
	negativeMinimum := int32(-7)
	slider.DispatchWindowMessage(AsWindowEvent(EventSliderSetRange, uintptr(uint32(negativeMinimum)), 11))
	state.PixelsPerValueBits = math.Float32bits(1.75)
	slider.DispatchWindowMessage(AsWindowEvent(EventSliderSetValue, 3, 0))
	if state.Value != 3 || slider.LastChild().Offs() != image.Pt(5, 0) {
		t.Fatalf("stored slider value %d, thumb at %v", state.Value, slider.LastChild().Offs())
	}
	accepted := *state
	slider.DispatchWindowMessage(AsWindowEvent(EventSliderSetValue, 12, 0))
	if *state != accepted || slider.LastChild().Offs() != image.Pt(5, 0) {
		t.Fatalf("out-of-range message changed the slider state to %+v", state)
	}
}

func TestSliderDestroysValueRecordWithWindow(t *testing.T) {
	g := New(nil)
	defer func() {
		g.DestroyAll()
		g.alloc.Free()
	}()
	slider := NewSliderRaw(g, nil, StatusEnabled, 0, 0, 91, 17, &WindowData{Style: StyleHorizSlider}, &SliderData{Max: 100})
	if slider == nil {
		t.Fatal("cannot create slider")
	}
	released := false
	slider.AddCleanup(func() { released = slider.WidgetData == nil })
	slider.Destroy()
	g.FreeDestroyed()
	if !released {
		t.Fatal("destroying a slider retained its value record")
	}
}
