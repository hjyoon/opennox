package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type inputCaptureTestClient struct {
	Client
	cli *client.Client
}

func (c inputCaptureTestClient) Cli() *client.Client { return c.cli }

type inputCaptureTestServer struct {
	Server
	core *server.Server
}

func (s inputCaptureTestServer) S() *server.Server { return s.core }

func TestBindingKeyColumnPassesOriginalSingleInput4C3A60(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Address string
			MultiSelect   uint32
			Response      int
			Selection     int
			Notifications [][2]int
		}
	}
	raw, err := os.ReadFile("../testdata/lobby_list_input_original_438ef0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original {
		t.Fatal("missing original binding list input fixture")
	}

	tested := 0
	for _, tc := range fixture.Cases {
		var callback unsafe.Pointer
		switch tc.Address {
		case "004c3a60":
			callback = inputBindingABI.gameKeyColumnProc_4C3A60
		case "004cc140":
			callback = inputBindingABI.shellKeyColumnProc_4CC140
		default:
			continue
		}
		tested++
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			var column *gui.Window
			var notifications [][2]int
			owner := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 100, func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
				if e.EventCode() == gui.EventListSelection {
					window, row := e.EventArgsC()
					if window != uintptr(column.C()) {
						t.Errorf("notification sent column %#x, want %p", window, column.C())
					}
					notifications = append(notifications, [2]int{e.EventCode(), int(int32(row))})
				}
				return nil
			})
			draw := gui.WindowData{Style: gui.StyleScrollListBox, Window: owner}
			column = gui.NewScrollListBoxRaw(g, owner, gui.StatusEnabled, 10, 15, 52, 21, &draw,
				&gui.ScrollListBoxData{Capacity: 4, LineHeight: 9})
			if column == nil {
				t.Fatal("could not create binding key column")
			}
			for range 3 {
				gui.AddScrollListBoxLine(column, "row")
			}
			column.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, 0, 0))
			column.SetInputProcC(callback)
			data := (*gui.ScrollListBoxData)(column.WidgetData)
			data.MultiSelect = tc.MultiSelect
			for _, wheel := range []input.MouseStateCode{input.NOX_MOUSE_WHEEL_UP, input.NOX_MOUSE_WHEEL_DOWN} {
				if got := gui.EventRespInt(column.DispatchInputEvent(&gui.WindowMouseState{State: wheel})); got != 0 {
					t.Errorf("column consumed wheel event %d with response %d", wheel, got)
				}
			}
			got := gui.EventRespInt(column.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyDown, Pressed: true}))
			if got != tc.Response || gui.ScrollListBoxSelection(column) != tc.Selection || !slices.Equal(notifications, tc.Notifications) {
				t.Errorf("response %d, selection %d and notifications %v, want %d, %d and %v",
					got, gui.ScrollListBoxSelection(column), notifications, tc.Response, tc.Selection, tc.Notifications)
			}
		})
	}
	if tested != 2 {
		t.Fatalf("tested %d binding key columns, want 2", tested)
	}
}

func TestInputBindingCaptureUsesOriginalListState(t *testing.T) {
	type open struct {
		Shell       bool
		Column, Row int
		LabelRows   []int32
		Steps       []string
	}
	type listMessage struct {
		Column, Event int
		Row           int32
		Text          string
	}
	type replacement struct {
		Shell, Mouse, Shrink bool
		Primary, Secondary   uint16
		Column, Row          int
		Trace                []listMessage
	}
	reference := struct {
		Opens        []open
		Replacements []replacement
	}{
		Opens: []open{
			{Column: 0, Row: -1},
			{Column: 1, Row: 2, LabelRows: []int32{2}, Steps: []string{"show", "focus", "push"}},
		},
		Replacements: []replacement{
			{Primary: 3, Secondary: 1, Column: 0, Row: 2, Shrink: true, Trace: []listMessage{
				{0, 0x4016, 0, ""}, {0, 0x4017, 0, " "}, {1, 0x4016, 0, ""}, {1, 0x4017, 0, " "},
				{0, 0x4017, 2, "Shared"}, {0, 0x4013, -1, ""},
			}},
		},
	}
	if path := os.Getenv("NOX_ORIGINAL_INPUT_CAPTURE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &reference); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d GAME.EXE capture selections and %d replacements", len(reference.Opens), len(reference.Replacements))
	}

	oldClient, oldServer, oldKeyTitle := GetClient, GetServer, KeyTitleByCode_42EA00
	t.Cleanup(func() { GetClient, GetServer, KeyTitleByCode_42EA00 = oldClient, oldServer, oldKeyTitle })
	s := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(s.Close)
	GetServer = func() Server { return inputCaptureTestServer{core: s} }
	KeyTitleByCode_42EA00 = func(keybind.Key) string { return "Shared" }
	newPanel := func(t *testing.T, shell bool, column, row int) (*gui.GUI, *inputBindingPanel) {
		t.Helper()
		p := gameInputBindings
		if shell {
			p = shellInputBindings
		}
		p.captureColumn = nil
		g := gui.NewHigh(nil)
		t.Cleanup(g.DestroyAll)
		GetClient = func() Client { return inputCaptureTestClient{cli: &client.Client{GUI: g}} }
		root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 320, 240, nil)
		p.windowSlot = &root
		p.scrollOwner = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 160, 80, nil)
		p.captureDialog = g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 160, 80,
			func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
				if e.EventCode() == gui.EventWindowFocus {
					return gui.RawEventResp(1)
				}
				return nil
			})
		p.restoreShellFocus = false
		for i := range p.keyColumns {
			draw := gui.WindowData{Style: gui.StyleScrollListBox}
			win := gui.NewScrollListBoxRaw(g, root, gui.StatusEnabled, 0, 0, 100, 60, &draw,
				&gui.ScrollListBoxData{Capacity: 3, LineHeight: 10})
			if win == nil {
				t.Fatal("failed to create key list")
			}
			for _, name := range []string{"Shared", "Other", "Shared"} {
				dispatchBindingPointerMessage(win, gui.EventListAddText, unsafe.Pointer(alloc.InternCString16(name)), ^uintptr(0))
			}
			p.keyColumns[i] = win
		}
		dispatchBindingMessage(p.keyColumns[column], gui.EventListSetSelection, uintptr(row), 0)
		buffer := unsafe.Slice((*uint16)(memmap.PtrOff(0x5D4594, p.promptBufferOffset)), p.promptBufferUnits)
		oldBuffer := slices.Clone(buffer)
		t.Cleanup(func() { copy(buffer, oldBuffer) })
		for _, base := range []uintptr{p.keyboardBlankTextOffset, p.mouseBlankTextOffset} {
			for _, offset := range []uintptr{base, base + inputBlankTextStride} {
				blank := memmap.PtrT[[2]uint16](0x587000, offset)
				old := *blank
				*blank = [2]uint16{' ', 0}
				t.Cleanup(func() { *blank = old })
			}
		}
		return g, &p
	}

	for i, tc := range reference.Opens {
		t.Run(fmt.Sprintf("open/shell=%t/case=%d", tc.Shell, i), func(t *testing.T) {
			g, p := newPanel(t, tc.Shell, tc.Column, tc.Row)
			keyColumn := p.keyColumns[tc.Column]
			keyColumn.SetMessageProc(func(w *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
				if e.EventCode() == gui.EventListGetSelection {
					return gui.RawEventResp(1)
				}
				return gui.ScrollListBoxProcPre(w, e)
			})
			var rows []int32
			p.actionLabels = g.NewWindowRaw(*p.windowSlot, gui.StatusEnabled, 0, 0, 80, 60,
				func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
					if e.EventCode() != gui.EventListGetItemText {
						return nil
					}
					row, _ := e.EventArgsC()
					rows = append(rows, int32(row))
					return gui.RawEventResp(uintptr(unsafe.Pointer(alloc.InternCString16("Action"))))
				})
			p.handleBindingListEvent(p.scrollOwner, gui.EventListSelection, uintptr(keyColumn.C()), 1)
			isOpen := len(tc.Steps) != 0
			var wantColumn *gui.Window
			if isOpen {
				wantColumn = keyColumn
			}
			if !slices.Equal(rows, tc.LabelRows) || p.captureColumn != wantColumn ||
				(!p.captureDialog.GetFlags().IsHidden()) != isOpen || (g.Focused() == p.captureDialog) != isOpen ||
				(g.StackHead() == p.captureDialog) != isOpen {
				t.Errorf("selected label rows=%v, want %v and active capture=%t", rows, tc.LabelRows, isOpen)
			}
		})
	}
	for i, tc := range reference.Replacements {
		t.Run(fmt.Sprintf("replace/shell=%t/mouse=%t/case=%d", tc.Shell, tc.Mouse, i), func(t *testing.T) {
			_, p := newPanel(t, tc.Shell, tc.Column, tc.Row)
			p.captureColumn = p.keyColumns[tc.Column]
			var trace []listMessage
			for i, count := range []uint16{tc.Primary, tc.Secondary} {
				win := p.keyColumns[i]
				data := inputBindingList(win)
				prior := data.ItemCount
				data.ItemCount = count
				t.Cleanup(func() { data.ItemCount = prior })
				win.SetMessageProc(func(w *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
					code := e.EventCode()
					a, b := e.EventArgsC()
					switch code {
					case gui.EventListGetSelection:
						return gui.RawEventResp(1)
					case gui.EventListGetItemText:
						if a > 3 {
							return nil
						}
						trace = append(trace, listMessage{i, code, int32(a), ""})
						text := "Shared"
						if a%2 != 0 {
							text = "Other"
						}
						return gui.RawEventResp(uintptr(unsafe.Pointer(alloc.InternCString16(text))))
					case gui.EventListSetItemText:
						text := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(a)))
						trace = append(trace, listMessage{i, code, int32(b), text})
						if tc.Shrink && i == 0 && b == 0 && text == " " {
							data.ItemCount = 1
						}
						return nil
					case gui.EventListSetSelection:
						trace = append(trace, listMessage{i, code, int32(a), ""})
					}
					return gui.ScrollListBoxProcPre(w, e)
				})
			}
			var result int32
			if tc.Mouse {
				result = p.assignMouseButton(uint32(keybind.KeyLeftMouse))
			} else {
				result = p.assignKeyboardKey(uint32(keybind.KeyF1))
			}
			if result != 1 || p.captureColumn != nil || !slices.Equal(trace, tc.Trace) {
				t.Errorf("replacement result=%d column=%p events=%+v, want success, nil column and %+v",
					result, p.captureColumn, trace, tc.Trace)
			}
		})
	}
}
