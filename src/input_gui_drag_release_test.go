package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

func TestWindowDragReleaseOutsideDoesNotActivateButton(t *testing.T) {
	c := newDragReleaseTestClient(t)
	activations := 0
	parent := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 45, 35, 220, 180, func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ev.EventCode() == gui.EventControlActivated {
			activations++
		}
		return nil
	})
	draw := gui.WindowData{Style: gui.StylePushButton, Window: parent}
	button := gui.NewButtonRaw(c.GUI, parent, gui.StatusEnabled, 20, 20, 50, 30, &draw)
	c.Inp.ChangeMousePos(image.Pt(70, 60), true)
	c.dispatchCursorInput(&[4]int{})
	press := [4]int{input.NOX_MOUSE_LEFT: int(input.NOX_MOUSE_LEFT_DOWN)}
	c.dispatchCursorInput(&press)
	if press[input.NOX_MOUSE_LEFT] != 0 || c.GUI.LeftButtonWindow != button {
		t.Fatal("the button did not take ownership of the press")
	}

	c.Inp.ChangeMousePos(image.Pt(140, 95), true)
	release := [4]int{input.NOX_MOUSE_LEFT: int(input.NOX_MOUSE_LEFT_DRAG_END)}
	c.dispatchCursorInput(&release)
	if activations != 0 || release[input.NOX_MOUSE_LEFT] != 0 || c.GUI.LeftButtonWindow != nil {
		t.Fatalf("outside release activated the button %d times, remaining event %v, owner %p",
			activations, release, c.GUI.LeftButtonWindow)
	}
}

func TestPressedWindowDragReleaseAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_GUI_DRAG_END")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_GUI_DRAG_END to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	type callback struct {
		Code   int
		Packed uintptr
		Flags  gui.StatusFlags
		Owner  bool
	}
	var cases []struct {
		Origin, Size, Parent, Pos [2]int
		Child, ChangeEnd          bool
		InitialFlags, FinalFlags  gui.StatusFlags
		Events                    []callback
		FinalMouse                int
		OwnerCleared              bool
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE drag release fixture")
	}
	for index, tc := range cases {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			c := newDragReleaseTestClient(t)
			parent := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, tc.Parent[0], tc.Parent[1], 200, 180, nil)
			win := c.GUI.NewWindowRaw(parent, tc.InitialFlags, tc.Origin[0], tc.Origin[1], tc.Size[0], tc.Size[1], nil)
			if tc.ChangeEnd {
				win.SetEnd(win.Offs().Sub(image.Pt(5, 5)))
			}
			if tc.Child {
				c.GUI.NewWindowRaw(win, gui.StatusEnabled, tc.Size[0], tc.Size[1], 20, 20, nil)
			}
			var events []callback
			win.SetInputProc(func(window *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				packed, _ := ev.EventArgsC()
				events = append(events, callback{ev.EventCode(), packed, window.Flags, c.GUI.LeftButtonWindow == window})
				return gui.RawEventResp(1)
			})
			c.GUI.LeftButtonWindow = win
			c.Inp.ChangeMousePos(image.Pt(tc.Pos[0], tc.Pos[1]), true)
			states := [4]int{input.NOX_MOUSE_LEFT: int(input.NOX_MOUSE_LEFT_DRAG_END)}
			c.dispatchCursorInput(&states)
			if !slices.Equal(events, tc.Events) || states[input.NOX_MOUSE_LEFT] != tc.FinalMouse ||
				win.Flags != tc.FinalFlags || (c.GUI.LeftButtonWindow == nil) != tc.OwnerCleared {
				t.Fatalf("pointer %v, window flags %#x: events %+v, leftover %v, flags %#x, owner cleared %t; GAME.EXE %+v, %d, %#x, %t",
					tc.Pos, uint32(tc.InitialFlags), events, states, uint32(win.Flags), c.GUI.LeftButtonWindow == nil,
					tc.Events, tc.FinalMouse, uint32(tc.FinalFlags), tc.OwnerCleared)
			}
		})
	}
}

func newDragReleaseTestClient(t *testing.T) *Client {
	t.Helper()
	size := image.Pt(640, 480)
	screen := seatheadless.New(size)
	t.Cleanup(func() { _ = screen.Close() })
	inp := input.New(slog.Default(), screen, false, 0)
	inp.SetDrawWinSize(size)
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	return &Client{Client: &client.Client{GUI: g, Inp: inp}}
}
