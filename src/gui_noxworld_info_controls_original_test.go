package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestNoxWorldServerInfoScrollMatchesOriginal437F9F(t *testing.T) {
	var fixture struct {
		GameExeSHA256   string
		Viewport, Count int
		Cases           []struct {
			Name        string
			Control     uint
			StartOffset uint16
			Coordinate  uintptr
			Trace       []struct {
				Input, Offset, SliderValue, Response int
				Calls                                [][4]int
			}
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_info_controls_original_437f9f.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World server-info scroll cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			st := &noxWorldNativeState{}
			st.root = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, noxWorldWindowProc)
			st.info = g.NewWindowRaw(st.root, gui.StatusEnabled, 489, 180, 150, 155, nil)
			st.info.SetID(10033)
			st.infoList = gui.NewScrollListBoxRaw(g, st.info, gui.StatusNoFocus, 0, 0, 120, fixture.Viewport,
				&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: uint16(fixture.Count + 1), LineHeight: 10})
			st.infoList.SetID(10034)
			st.infoSlider = gui.NewSliderRaw(g, st.info, gui.StatusEnabled|gui.StatusNoFocus, 121, 15, 16, 60,
				&gui.WindowData{Style: gui.StyleVertSlider}, &gui.SliderData{Max: 256})
			st.infoSlider.SetID(10032)
			newArrow := func(id uint, y int) *gui.Window {
				win := gui.NewButtonRaw(g, st.info, gui.StatusEnabled|gui.StatusNoFocus, 120, y, 10, 15,
					&gui.WindowData{Style: gui.StylePushButton | gui.StyleMouseTrack})
				win.SetID(id)
				return win
			}
			st.infoUp, st.infoDown = newArrow(10035, 0), newArrow(10036, 75)
			st.bindServerInfoScrollControls_437F9F()
			st.info.SetParent(nil)
			previous := noxWorldNative
			noxWorldNative = st
			t.Cleanup(func() { noxWorldNative = previous })
			control := st.info.ChildByID(tc.Control)
			if owner := control.DrawData().Window.ID(); owner != st.infoList.ID() {
				t.Errorf("control %d owner is %d, want %d", control.ID(), owner, st.infoList.ID())
			}
			for range fixture.Count {
				gui.AddScrollListBoxLine(st.infoList, " ")
			}
			list := (*gui.ScrollListBoxData)(st.infoList.WidgetData)
			list.ScrollOffset = tc.StartOffset
			// The comparison starts with the range stored in the PE32 fixture.
			limit := int32(list.ContentHeight) - int32(fixture.Viewport) + 3
			gui.SetSliderRange_4B5124(st.infoSlider, true, false, 0, limit)
			gui.SetSliderValue_4B5167(st.infoSlider, true, false, limit-int32(tc.StartOffset))
			slider := (*gui.SliderData)(st.infoSlider.WidgetData)
			var calls [][4]int
			st.infoList.SetMessageProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				switch ev.EventCode() {
				case gui.EventControlHeld, gui.EventControlActivated, gui.EventSliderChanged:
					sender, detail := ev.EventArgsC()
					if sender != uintptr(control.C()) {
						t.Errorf("notification sender %#x, want %p", sender, control.C())
					}
					calls = append(calls, [4]int{int(win.ID()), ev.EventCode(), int(control.ID()), int(detail)})
				}
				return st.serverInfoListMessage(win, ev)
			})
			for _, step := range tc.Trace {
				calls = nil
				var wantCalls [][4]int
				for _, call := range step.Calls {
					if call[0] == int(st.infoList.ID()) {
						wantCalls = append(wantCalls, call)
					}
				}
				response := gui.EventRespInt(control.DispatchInputEvent(gui.AsWindowEvent(step.Input, tc.Coordinate, 0)))
				if !slices.Equal(calls, wantCalls) || int(list.ScrollOffset) != step.Offset || int(slider.Value) != step.SliderValue || response != step.Response {
					t.Errorf("event %d gave calls %v, offset %d, slider %d, result %d. Want %v, %d, %d, %d",
						step.Input, calls, list.ScrollOffset, slider.Value, response, wantCalls, step.Offset, step.SliderValue, step.Response)
				}
			}
			st.hostSelection = func() error { return nil }
			offset := list.ScrollOffset
			for _, step := range tc.Trace {
				control.DispatchInputEvent(gui.AsWindowEvent(step.Input, tc.Coordinate, 0))
			}
			if list.ScrollOffset != offset {
				t.Errorf("blocked input changed the server-info offset from %d to %d", offset, list.ScrollOffset)
			}
		})
	}
}
