package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
)

func TestNoxWorldScrollArrowMatchesOriginal439124(t *testing.T) {
	var fixture struct {
		GameExeSHA256   string
		Viewport, Count int
		Coordinate      uintptr
		Cases           []struct {
			Name        string
			Control     uint
			StartOffset uint16
			Trace       []struct {
				Input    input.MouseStateCode
				Calls    [][4]int
				Offsets  [6]int
				Response int
			}
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_arrow_original_439124.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World arrow cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, fixture.Count+1, fixture.Viewport)
			unrelated := gui.NewButtonRaw(st.root.GUI(), st.root, gui.StatusEnabled, 0, 0, 10, 10,
				&gui.WindowData{Style: gui.StylePushButton, Window: st.list})
			unrelated.SetID(10100)
			arrow := st.root.ChildByID(tc.Control)
			lists := [6]*gui.Window{st.list, st.columns[0], st.columns[1], st.columns[2], st.columns[3], st.columns[4]}
			var calls [][4]int
			for _, list := range lists {
				for range fixture.Count {
					gui.AddScrollListBoxLine(list, " ")
				}
				(*gui.ScrollListBoxData)(list.WidgetData).ScrollOffset = tc.StartOffset
				list.SetMessageProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					switch ev.EventCode() {
					case gui.EventControlHeld, gui.EventControlMouseEnter, gui.EventControlMouseLeave, gui.EventControlActivated:
						sender, detail := ev.EventArgsC()
						if sender != uintptr(arrow.C()) {
							t.Errorf("event sender %#x, want %p", sender, arrow.C())
						}
						calls = append(calls, [4]int{int(win.ID()), ev.EventCode(), int(tc.Control), int(detail)})
					}
					if win == st.list {
						return st.gameListMessage_439050(win, ev)
					}
					return gui.ScrollListBoxProcPre(win, ev)
				})
			}
			for _, step := range tc.Trace {
				calls = nil
				response := gui.EventRespInt(arrow.DispatchInputEvent(gui.AsWindowEvent(int(step.Input), fixture.Coordinate, 0)))
				var offsets [6]int
				for i, list := range lists {
					offsets[i] = int((*gui.ScrollListBoxData)(list.WidgetData).ScrollOffset)
				}
				wantCalls, wantOffsets := step.Calls, step.Offsets
				if step.Input == input.NOX_MOUSE_LEFT_UP && (tc.Name == "quick click down" || tc.Name == "quick click up") {
					// The approved OpenNox short click advances the columns too.
					wantCalls = slices.Clone(wantCalls)
					for i, col := range st.columns {
						wantCalls = append(wantCalls, [4]int{int(col.ID()), gui.EventControlActivated, int(tc.Control), int(fixture.Coordinate)})
						wantOffsets[i+1] = wantOffsets[0]
					}
				}
				if response != step.Response || !slices.Equal(calls, wantCalls) || offsets != wantOffsets {
					t.Errorf("input %d gave response %d, calls %v and offsets %v, want %d, %v and %v",
						step.Input, response, calls, offsets, step.Response, wantCalls, wantOffsets)
				}
			}
		})
	}
}
