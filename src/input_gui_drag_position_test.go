package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestPressedWindowUsesOriginalDragCoordinateWidth(t *testing.T) {
	initialCanvas := videoCanvasSize()
	t.Cleanup(func() { setVideoCanvasSize(initialCanvas) })
	setVideoCanvasSize(image.Pt(640, 480))
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 170, 90, nil)
	dragged := g.NewWindowRaw(parent, gui.StatusEnabled|gui.StatusDraggable, 60, 20, 40, 60, nil)
	movePressedWindow_46B953(dragged, image.Pt(math.MaxInt32, math.MinInt32))
	if origin, end := dragged.Offs(), dragged.End(); origin != (image.Point{}) || end != image.Pt(40, 60) {
		t.Fatalf("dragged window moved to %v-%v, want (0,0)-(40,60)", origin, end)
	}
}

func TestPressedWindowMovementAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_GUI_DRAG_POSITION")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_GUI_DRAG_POSITION to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Origin, End, Size, Delta, Parent, Canvas [2]int
		HasParent                                bool
		Result                                   [4]int
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE dragged window fixture")
	}
	initialCanvas := videoCanvasSize()
	t.Cleanup(func() { setVideoCanvasSize(initialCanvas) })
	for i, tc := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			setVideoCanvasSize(image.Pt(tc.Canvas[0], tc.Canvas[1]))
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			var parent *gui.Window
			if tc.HasParent {
				parent = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, tc.Parent[0], tc.Parent[1], nil)
			}
			win := g.NewWindowRaw(parent, gui.StatusEnabled|gui.StatusDraggable, 0, 0, tc.Size[0], tc.Size[1], nil)
			win.SetOffs(image.Pt(tc.Origin[0], tc.Origin[1]))
			win.SetEnd(image.Pt(tc.End[0], tc.End[1]))
			movePressedWindow_46B953(win, image.Pt(tc.Delta[0], tc.Delta[1]))
			off, end := win.Offs(), win.End()
			if got := [4]int{off.X, off.Y, end.X, end.Y}; got != tc.Result {
				t.Fatalf("dragging %v-%v by %v on %v: %v, GAME.EXE %v",
					tc.Origin, tc.End, tc.Delta, tc.Canvas, got, tc.Result)
			}
		})
	}
}
