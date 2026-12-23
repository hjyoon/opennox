package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestNoxWorldListCommandsMatchOriginal439050(t *testing.T) {
	type message struct {
		Window, Event    int
		Argument, Detail uint32
		MasterBefore     [3]int
	}
	var fixture struct {
		GameExeSHA256                     string
		Viewport, Count, InitialSelection int
		InitialOffset                     uint16
		Cases                             []struct {
			Name             string
			Event, Response  int
			Argument, Detail uint32
			Messages         []message
			ListStates       [6][3]int
			InsertPositions  [6]uint16
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_list_commands_original_439050.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World list command cases")
	}
	listState := func(win *gui.Window) [3]int {
		data := (*gui.ScrollListBoxData)(win.WidgetData)
		return [3]int{int(data.ItemCount), gui.ScrollListBoxSelection(win), int(data.ScrollOffset)}
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, fixture.Count+1, fixture.Viewport)
			lists := [6]*gui.Window{st.list, st.columns[0], st.columns[1], st.columns[2], st.columns[3], st.columns[4]}
			for _, list := range lists {
				data := (*gui.ScrollListBoxData)(list.WidgetData)
				data.ScrollSlider = nil
				for range fixture.Count {
					gui.AddScrollListBoxLine(list, " ")
				}
				gui.ScrollListBoxProcPre(list, gui.AsWindowEvent(gui.EventListSetSelection, uintptr(fixture.InitialSelection), 0))
				data.ScrollOffset = fixture.InitialOffset
			}
			var columnMessages []message
			for _, col := range st.columns {
				col.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() == tc.Event {
						arg, detail := event.EventArgsC()
						columnMessages = append(columnMessages, message{int(win.ID()), event.EventCode(), uint32(arg), uint32(detail), listState(st.list)})
					}
					return gui.ScrollListBoxProcPre(win, event)
				})
			}
			response := gui.EventRespInt(st.list.DispatchWindowMessage(gui.AsWindowEvent(tc.Event, uintptr(tc.Argument), uintptr(tc.Detail))))
			wantMessages := slices.DeleteFunc(slices.Clone(tc.Messages), func(call message) bool { return call.Window == int(st.list.ID()) })
			if !slices.Equal(columnMessages, wantMessages) || response != tc.Response {
				t.Errorf("column messages %v with response %d, want %v with response %d", columnMessages, response, wantMessages, tc.Response)
			}
			var states [6][3]int
			var positions [6]uint16
			for i, list := range lists {
				states[i] = listState(list)
				positions[i] = (*gui.ScrollListBoxData)(list.WidgetData).InsertIndex
			}
			if states != tc.ListStates || positions != tc.InsertPositions {
				t.Errorf("list states %v with insert positions %v, want %v with %v", states, positions, tc.ListStates, tc.InsertPositions)
			}
			if tc.Event == gui.EventWindowFocus && st.list.DrawData().StateFlags != 0 {
				t.Errorf("focus changed master draw state to %#x", st.list.DrawData().StateFlags)
			}
		})
	}
}
