package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

func TestCursorRootHitUsesPE32StoredBounds(t *testing.T) {
	c := newDragReleaseTestClient(t)
	background := c.GUI.NewWindowRaw(nil, gui.StatusBelow|gui.StatusEnabled, 0, 0, 200, 200, nil)
	foreground := c.GUI.NewWindowRaw(nil, gui.StatusAbove|gui.StatusEnabled, 10, 15, 30, 30, nil)
	word := uint64(1) << 32
	foreground.SetOffs(image.Pt(int(word+10), int(word+15)))
	foreground.SetEnd(image.Pt(int(word+40), int(word+45)))
	c.Inp.ChangeMousePos(image.Pt(40, 45), true)
	c.dispatchCursorInput(&[4]int{})
	if got := c.GUI.HoveredWindow; got != foreground {
		t.Fatalf("input window = %p (background %p), want %p at the inclusive foreground edge", got, background, foreground)
	}
}

func TestCursorRootSelectionAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_GUI_CURSOR_LAYERS")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_GUI_CURSOR_LAYERS to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Windows []struct {
			Parent    int
			Pos, Size [2]int
			Flags     gui.StatusFlags
			Tooltip   int
		}
		Modal                int
		Point                [2]int
		RawInput, RawTooltip int
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE cursor window fixture")
	}
	for i, tc := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			c := &Client{Client: &client.Client{GUI: g}}
			windows := make([]*gui.Window, 0, len(tc.Windows))
			for _, record := range tc.Windows {
				var parent *gui.Window
				if record.Parent >= 0 {
					parent = windows[record.Parent]
				}
				win := g.NewWindowRaw(parent, record.Flags, record.Pos[0], record.Pos[1], record.Size[0], record.Size[1], nil)
				switch record.Tooltip {
				case 1:
					win.DrawData().SetTooltip(nil, "Window tooltip")
				case 2:
					win.SetTooltip(func(*gui.Window, *gui.WindowData, uintptr) {})
				}
				windows = append(windows, win)
			}
			if tc.Modal >= 0 {
				if got := windows[tc.Modal].StackPush(); got != 0 {
					t.Fatalf("setting modal window returned %d", got)
				}
			}
			point := image.Pt(tc.Point[0], tc.Point[1])
			inputWindow, tooltipWindow := c.findCursorWindows_46BA8A(point)
			inputIndex, tooltipIndex := slices.Index(windows, inputWindow), slices.Index(windows, tooltipWindow)
			if inputIndex != tc.RawInput || tooltipIndex != tc.RawTooltip {
				t.Fatalf("modal %d point %v: input window %d, tooltip window %d, GAME.EXE %d, %d",
					tc.Modal, point, inputIndex, tooltipIndex, tc.RawInput, tc.RawTooltip)
			}
		})
	}
}
