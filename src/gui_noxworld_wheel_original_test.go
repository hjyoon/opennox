package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestNoxWorldWheelBroadcastMatchesOriginal438EF0(t *testing.T) {
	// The original capture records each dispatch at 0046B490. Its callbacks
	// can change the arrow, source widget data, or subsequent receiver.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name                                       string
			SourceIndex, Event, Response               int
			ChangeAfter, NextArrow, ReplaceSourceAfter uint
			ReplaceTargetAfter                         uint
			ReplaceTargetIndex                         int
			MissingArrow                               bool
			Calls                                      [][4]int
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_wheel_original_438ef0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World wheel calls")
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			st := &noxWorldNativeState{}
			var calls [][4]int
			var source, alternativeColumn *gui.Window
			var sourceData, alternativeData *gui.ScrollListBoxData
			arrows := make(map[uint]*gui.Window)
			arrowIDs := map[uintptr]uint{0: 0}
			trace := func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() != gui.EventControlActivated {
					return nil
				}
				pointer, detail := event.EventArgsC()
				arrowID, known := arrowIDs[pointer]
				if !known {
					t.Errorf("unknown arrow pointer %#x", pointer)
				}
				calls = append(calls, [4]int{int(win.ID()), event.EventCode(), int(arrowID), int(detail)})
				switch win.ID() {
				case tc.ChangeAfter:
					if tc.NextArrow == 10143 {
						sourceData.ScrollUpButton = arrows[tc.NextArrow].C()
					} else {
						sourceData.ScrollDownButton = arrows[tc.NextArrow].C()
					}
				case tc.ReplaceSourceAfter:
					source.WidgetData = alternativeData.CWidgetData()
				case tc.ReplaceTargetAfter:
					st.columns[tc.ReplaceTargetIndex-1] = alternativeColumn
				}
				return nil
			}
			st.root = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 100, trace)
			st.root.SetID(10000)
			var receivers [6]*gui.Window
			for i := range receivers {
				draw := gui.WindowData{Style: gui.StyleScrollListBox}
				win := gui.NewScrollListBoxRaw(g, st.root, gui.StatusEnabled, 0, 0, 100, 60, &draw, &gui.ScrollListBoxData{})
				if win == nil {
					t.Fatal("could not create list receiver")
				}
				win.SetID(uint(10037 + i))
				win.SetMessageProc(trace)
				receivers[i] = win
			}
			st.list = receivers[0]
			copy(st.columns[:], receivers[1:])
			alternativeColumn = g.NewWindowRaw(st.root, gui.StatusEnabled, 0, 0, 10, 10, trace)
			alternativeColumn.SetID(10141)
			for _, id := range []uint{10043, 10044, 10143, 10144} {
				arrow := g.NewWindowRaw(st.list, gui.StatusEnabled, 0, 0, 10, 10, nil)
				arrow.SetID(id)
				arrows[id], arrowIDs[uintptr(arrow.C())] = arrow, id
			}
			st.up, st.down = arrows[10043], arrows[10044]
			source = receivers[tc.SourceIndex]
			sourceData = (*gui.ScrollListBoxData)(source.WidgetData)
			t.Cleanup(func() { source.WidgetData = sourceData.CWidgetData() })
			sourceData.ScrollUpButton, sourceData.ScrollDownButton = st.up.C(), st.down.C()
			if tc.MissingArrow {
				sourceData.ScrollDownButton = nil
			}
			alternativeData = &gui.ScrollListBoxData{ScrollUpButton: arrows[10143].C(), ScrollDownButton: arrows[10144].C()}
			source.SetInputProc(st.handleGameListInput_438EF0)
			got := gui.EventRespInt(source.DispatchInputEvent(gui.AsWindowEvent(tc.Event, 0, 0)))
			if got != tc.Response || !slices.Equal(calls, tc.Calls) {
				t.Errorf("response %d and calls %v, want %d and %v", got, calls, tc.Response, tc.Calls)
			}
		})
	}
}
