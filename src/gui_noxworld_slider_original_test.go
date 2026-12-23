package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func newNoxWorldScrollbarTestState(t *testing.T, rowCapacity, viewport int) *noxWorldNativeState {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	st := &noxWorldNativeState{selected: -1}
	st.root = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 100, noxWorldWindowProc)
	previous := noxWorldNative
	noxWorldNative = st
	t.Cleanup(func() { noxWorldNative = previous })
	newList := func(parent *gui.Window, id uint) *gui.Window {
		list := gui.NewScrollListBoxRaw(g, parent, gui.StatusEnabled, 0, 0, 100, viewport,
			&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: uint16(rowCapacity), LineHeight: 10})
		list.SetID(id)
		return list
	}
	st.list = newList(st.root, 10037)
	st.slider = gui.NewSliderRaw(g, st.list, gui.StatusEnabled, 0, 0, 16, 57,
		&gui.WindowData{Style: gui.StyleVertSlider, Window: st.root}, &gui.SliderData{Max: 61})
	st.slider.SetID(10053)
	newArrow := func(id uint) *gui.Window {
		button := gui.NewButtonRaw(g, st.list, gui.StatusEnabled|gui.StatusNoFocus, 0, 0, 10, 10,
			&gui.WindowData{Style: gui.StylePushButton | gui.StyleMouseTrack})
		button.SetID(id)
		return button
	}
	st.up, st.down = newArrow(10043), newArrow(10044)
	st.bindGameListControls_437F09()
	st.bindGameListScrollbar(st.list)
	for i := range st.columns {
		st.columns[i] = newList(st.list, uint(10038+i))
		st.bindGameListColumn_438480(st.columns[i])
	}
	return st
}

func TestNoxWorldSliderSyncMatchesOriginal439050(t *testing.T) {
	var fixture struct {
		GameExeSHA256   string
		Viewport, Count int
		Cases           []struct {
			Name                               string
			Value, SliderMax, ThumbY, Response int
			Heights, SliderValues, Offsets     []int
			Messages                           [][3]int
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_slider_original_439050.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World slider cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, fixture.Count+1, fixture.Viewport)
			lists := [6]*gui.Window{st.list, st.columns[0], st.columns[1], st.columns[2], st.columns[3], st.columns[4]}
			var data [6]*gui.ScrollListBoxData
			for i, list := range lists {
				d := (*gui.ScrollListBoxData)(list.WidgetData)
				data[i] = d
				d.ItemCount, d.InsertIndex = uint16(fixture.Count), uint16(fixture.Count)
				d.LineHeight = uint16(tc.Heights[i] - 1)
				rows := d.AllocatedRows()[:fixture.Count]
				for row := range rows {
					rows[row].LineHeight = uint32(d.LineHeight)
				}
				d.ReflowRows_4A3A70(false)
			}

			var messages [][3]int
			for _, col := range st.columns {
				col.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() == gui.EventListScrollToRow {
						row, _ := event.EventArgsC()
						messages = append(messages, [3]int{int(win.ID()), int(row), int(data[0].ScrollOffset)})
					}
					return gui.ScrollListBoxProcPre(win, event)
				})
			}
			slider := (*gui.SliderData)(st.slider.WidgetData)
			slider.Value = uint32(tc.Value)
			var values []int
			st.slider.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventSliderSetValue {
					value, _ := event.EventArgsC()
					values = append(values, int(int32(value)))
					// 004A2D10 positions the thumb with the ratio it just stored.
					gui.SetSliderValue_4B5167(win, true, false, int32(value))
				}
				return gui.RawEventResp(0)
			})

			response := gui.EventRespInt(st.slider.DrawData().Window.DispatchWindowMessage(&WindowSliderChanged{Slider: st.slider, Value: tc.Value}))
			if response != tc.Response || !slices.Equal(messages, tc.Messages) {
				t.Errorf("response %d and row messages %v, want %d and %v", response, messages, tc.Response, tc.Messages)
			}
			var offsets [6]int
			for i, d := range data {
				offsets[i] = int(d.ScrollOffset)
			}
			if !slices.Equal(offsets[:], tc.Offsets) || !slices.Equal(values, tc.SliderValues) {
				t.Errorf("offsets %v and slider values %v, want %v and %v", offsets, values, tc.Offsets, tc.SliderValues)
			}
			if thumbY := st.slider.LastChild().Offs().Y; int(slider.Max) != tc.SliderMax || thumbY != tc.ThumbY {
				t.Errorf("slider maximum %d and thumb Y %d, want %d and %d", slider.Max, thumbY, tc.SliderMax, tc.ThumbY)
			}
		})
	}
}

func TestNoxWorldSliderTrackClickMatchesOriginal4B535B(t *testing.T) {
	var fixture struct {
		GameExeSHA256   string
		Viewport, Count int
		Cases           []struct {
			Y, SliderValue, ThumbY, Response int
			Offsets                          [6]int
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_slider_track_original_4b535b.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World slider track cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(strconv.Itoa(tc.Y), func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, fixture.Count+1, fixture.Viewport)
			st.rows = make([]noxWorldServerRow, fixture.Count)
			st.renderRows()
			cursor := image.Pt(0, tc.Y)
			st.slider.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: cursor})
			response := gui.EventRespInt(st.slider.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: cursor}))
			lists := [6]*gui.Window{st.list, st.columns[0], st.columns[1], st.columns[2], st.columns[3], st.columns[4]}
			var offsets [6]int
			for i, list := range lists {
				offsets[i] = int((*gui.ScrollListBoxData)(list.WidgetData).ScrollOffset)
			}
			value := int((*gui.SliderData)(st.slider.WidgetData).Value)
			thumbY := st.slider.LastChild().Offs().Y
			if offsets != tc.Offsets || value != tc.SliderValue || thumbY != tc.ThumbY || response != tc.Response {
				t.Errorf("offsets %v, slider %d, thumb Y %d, response %d. Want %v, %d, %d, %d",
					offsets, value, thumbY, response, tc.Offsets, tc.SliderValue, tc.ThumbY, tc.Response)
			}
		})
	}
}

func TestNoxWorldRenderRowsPopulatesAndClearsMasterList(t *testing.T) {
	st := newNoxWorldScrollbarTestState(t, 10, 24)
	st.rows = []noxWorldServerRow{{name: "First"}, {name: "Second"}, {name: "Third"}, {name: "Fourth"}}
	master := (*gui.ScrollListBoxData)(st.list.WidgetData)
	names := (*gui.ScrollListBoxData)(st.columns[0].WidgetData)
	for range 2 {
		st.renderRows()
		if int(master.ItemCount) != len(st.rows) || int(names.ItemCount) != len(st.rows) {
			t.Errorf("master and name counts are %d and %d, want %d each", master.ItemCount, names.ItemCount, len(st.rows))
		}
		for i, row := range st.rows {
			if blank, name := alloc.GoString16S(master.AllocatedRows()[i].Text[:]), alloc.GoString16S(names.AllocatedRows()[i].Text[:]); blank != " " || name != row.name {
				t.Errorf("row %d holds %q and %q, want a space and %q", i, blank, name, row.name)
			}
		}
	}
	st.down.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN})
	st.down.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP})
	if master.ScrollOffset == 0 || gui.FirstVisibleListRow_4A4800(master) != gui.FirstVisibleListRow_4A4800(names) {
		t.Errorf("arrow click left master and name offsets at %d and %d", master.ScrollOffset, names.ScrollOffset)
	}
	st.hostSelection = func() error { return nil }
	masterOffset, nameOffset := master.ScrollOffset, names.ScrollOffset
	for _, state := range []input.MouseStateCode{input.NOX_MOUSE_LEFT_DOWN, input.NOX_MOUSE_LEFT_PRESSED, input.NOX_MOUSE_LEFT_UP} {
		st.down.DispatchInputEvent(&gui.WindowMouseState{State: state})
	}
	if master.ScrollOffset != masterOffset || names.ScrollOffset != nameOffset {
		t.Errorf("arrow hold moved offsets to %d and %d during host selection", master.ScrollOffset, names.ScrollOffset)
	}
	st.clearList()
	if master.ItemCount != 0 || names.ItemCount != 0 || master.ScrollOffset != 0 || names.ScrollOffset != 0 {
		t.Errorf("clear left master count/offset %d/%d and name %d/%d", master.ItemCount, master.ScrollOffset, names.ItemCount, names.ScrollOffset)
	}
}
