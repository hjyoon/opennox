package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"slices"
	"testing"
)

func TestWindowPositionAndResizeWrapLikeGameEXE(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 20, -13, nil)
	win.SetPos(image.Pt(math.MaxInt32-1, math.MinInt32+1))
	if got, want := win.Offs(), image.Pt(math.MinInt32+18, math.MinInt32+1); got != want {
		t.Errorf("position origin = %v, want %v", got, want)
	}
	if got, want := win.End(), image.Pt(math.MaxInt32-1, math.MaxInt32-11); got != want {
		t.Errorf("position end = %v, want %v", got, want)
	}

	win.SetOffs(image.Pt(math.MaxInt32-4, -2))
	notified := false
	win.SetMessageProc(func(w *Window, event WindowEvent) WindowEventResp {
		if event.EventCode() != EventWindowResized {
			return nil
		}
		notified = true
		lo, hi := event.EventArgsC()
		if size, end := w.Size(), w.End(); size != image.Pt(6, -4) || end != image.Pt(math.MinInt32+1, -6) {
			t.Errorf("resize callback saw size %v and end %v", size, end)
		}
		if lo != 6 || hi != 0xfffffffc {
			t.Errorf("resize callback words = %#x %#x, want 0x6 0xfffffffc", lo, hi)
		}
		return nil
	})
	win.SetSize(image.Pt(6, -4))
	if !notified {
		t.Error("resize did not notify the window")
	}

	word := uint64(1) << 32
	created := g.NewWindowRaw(nil, StatusEnabled, 10, 15, int(word+6), int(word+9), nil)
	if size, end := created.Size(), created.End(); size != image.Pt(6, 9) || end != image.Pt(16, 24) {
		t.Errorf("created window has size %v and end %v", size, end)
	}
}

func TestNestedWindowOriginsAgainstGameEXE(t *testing.T) {
	type originCase struct {
		Offsets  [][2]int
		Position [2]int
	}
	cases := []originCase{
		{[][2]int{{math.MaxInt32, math.MinInt32}, {11, -13}}, [2]int{math.MinInt32 + 10, math.MaxInt32 - 12}},
		{[][2]int{{math.MaxInt32, math.MinInt32}, {math.MaxInt32, math.MinInt32}, {15, 18}}, [2]int{13, 18}},
	}
	if path := os.Getenv("NOX_ORIGINAL_WINDOW_ORIGINS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE window origin fixture")
		}
	}
	g := New(nil)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	var windows []*Window
	differences := 0
	for _, tc := range cases {
		if len(tc.Offsets) == 0 {
			t.Fatal("window origin fixture must contain at least one window")
		}
		var parent *Window
		for i, offset := range tc.Offsets {
			if i == len(windows) {
				windows = append(windows, g.NewWindowRaw(parent, StatusEnabled, 0, 0, 1, 1, nil))
			}
			parent = windows[i]
			parent.SetOffs(image.Pt(offset[0], offset[1]))
		}
		if got := parent.GlobalPos(); got != image.Pt(tc.Position[0], tc.Position[1]) {
			differences++
			if differences <= 5 {
				t.Logf("nested offsets %v: screen origin %v, GAME.EXE %v", tc.Offsets, got, tc.Position)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d window origins differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d original nested window origins", len(cases))
}

func TestWindowBoundsAgainstGameEXE(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_GUI_WINDOW_BOUNDS")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_GUI_WINDOW_BOUNDS to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	type bounds struct {
		Origin, End, Size [2]int
	}
	type callback struct {
		bounds
		Message int
		Words   [2]uintptr
	}
	var cases []struct {
		Operation                         string
		InitialOrigin, InitialSize, Value [2]int
		Final                             bounds
		Callbacks                         []callback
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE window bounds fixture")
	}
	pair := func(p image.Point) [2]int { return [2]int{p.X, p.Y} }
	snapshot := func(win *Window) bounds {
		return bounds{pair(win.Offs()), pair(win.End()), pair(win.Size())}
	}
	for index, tc := range cases {
		t.Run(fmt.Sprintf("%s-%d", tc.Operation, index), func(t *testing.T) {
			g := New(nil)
			t.Cleanup(g.DestroyAll)
			win := g.NewWindowRaw(nil, StatusEnabled, 0, 0, tc.InitialSize[0], tc.InitialSize[1], nil)
			origin := image.Pt(tc.InitialOrigin[0], tc.InitialOrigin[1])
			win.SetOffs(origin)
			win.SetEnd(origin)
			var callbacks []callback
			win.SetMessageProc(func(w *Window, ev WindowEvent) WindowEventResp {
				word1, word2 := ev.EventArgsC()
				callbacks = append(callbacks, callback{snapshot(w), ev.EventCode(), [2]uintptr{word1, word2}})
				return nil
			})
			value := image.Pt(tc.Value[0], tc.Value[1])
			switch tc.Operation {
			case "position":
				win.SetPos(value)
			case "resize":
				if got := win.SetSize(value); got != 0 {
					t.Fatalf("resize result = %d", got)
				}
			default:
				t.Fatalf("unknown fixture operation %q", tc.Operation)
			}
			if got := snapshot(win); got != tc.Final || !slices.Equal(callbacks, tc.Callbacks) {
				t.Fatalf("%s %v at %v: bounds %+v callbacks %+v, GAME.EXE %+v %+v",
					tc.Operation, tc.Value, tc.InitialOrigin, got, callbacks, tc.Final, tc.Callbacks)
			}
		})
	}
}
