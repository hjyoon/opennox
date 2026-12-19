package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
)

func TestGUIChildHitUsesOriginalScreenCoordinatesAndStatus(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, math.MaxInt32-1, 23, 20, 20, nil)
	root.SetOffs(image.Pt(math.MaxInt32-1, 23))
	active := g.NewWindowRaw(root, gui.StatusEnabled, 5, 5, 25, 25, nil)
	tooltip := g.NewWindowRaw(root, 0, 5, 5, 25, 25, nil)
	g.NewWindowRaw(root, gui.StatusEnabled|gui.StatusHidden, 5, 5, 25, 25, nil)
	point := image.Pt(math.MinInt32+3, 28)
	if got := root.ChildByPos(point); got != active {
		t.Errorf("input window = %p, want %p", got, active)
	}
	if got := legacy.FindDeepestWindowAt_46B630(root, point.X, point.Y); got != tooltip {
		t.Errorf("tooltip window = %p, want %p", got, tooltip)
	}
}

func TestGUIWindowHitAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_GUI_WINDOW_HIT")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_GUI_WINDOW_HIT to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Windows []struct {
			Parent       int
			Origin, Size [2]int
			Flags        gui.StatusFlags
		}
		Root           int
		Point          [2]int
		Input, Tooltip int
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE window hit test fixture")
	}
	for i, tc := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			windows := make([]*gui.Window, 0, len(tc.Windows))
			for _, record := range tc.Windows {
				var parent *gui.Window
				if record.Parent >= 0 {
					parent = windows[record.Parent]
				}
				origin := image.Pt(record.Origin[0], record.Origin[1])
				w := g.NewWindowRaw(parent, record.Flags, origin.X, origin.Y, record.Size[0], record.Size[1], nil)
				w.SetOffs(origin)
				w.SetEnd(image.Pt(int(int32(origin.X)-17), int(int32(origin.Y)-17)))
				windows = append(windows, w)
			}
			var root *gui.Window
			if tc.Root >= 0 {
				root = windows[tc.Root]
			}
			point := image.Pt(tc.Point[0], tc.Point[1])
			gotInput := slices.Index(windows, root.ChildByPos(point))
			gotTip := slices.Index(windows, legacy.FindDeepestWindowAt_46B630(root, point.X, point.Y))
			if gotInput != tc.Input || gotTip != tc.Tooltip {
				t.Fatalf("root %d point %v: input window %d, tooltip window %d, GAME.EXE %d, %d",
					tc.Root, point, gotInput, gotTip, tc.Input, tc.Tooltip)
			}
		})
	}
}
