package gui

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestWindowBorderSpritesAgainstGameEXE(t *testing.T) {
	type borderCase struct {
		Origin, Size [2]int
		Style        StyleFlags
		Caption      bool
		WidthLimit   int16
		Calls        [][3]int
	}
	cases := []borderCase{
		{Origin: [2]int{-31, -29}, Size: [2]int{31, 31}, Style: StyleUserWindow,
			Calls: [][3]int{{5, -21, -39}, {5, -21, -8}, {5, -19, -39}, {5, -19, -8},
				{7, -41, -19}, {7, -10, -19}, {7, -41, -17}, {7, -10, -17},
				{0, -41, -39}, {1, -10, -39}, {2, -41, -8}, {3, -10, -8}}},
		{Origin: [2]int{26, 21}, Size: [2]int{15, 20}, Style: StyleScrollListBox, Caption: true,
			Calls: [][3]int{{7, 13, 20}, {7, 31, 20}, {0, 13, 4}, {1, 31, 4}, {2, 13, 30}, {3, 31, 30}}},
		{Origin: [2]int{26, 21}, Size: [2]int{49, 41}, Style: StyleCheckBox | StyleUserWindow},
	}
	if path := os.Getenv("NOX_ORIGINAL_GUI_BORDERS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cases = nil
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE border fixture")
		}
	}
	g := New(noxrender.NewRender(nil, nil))
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	const flags = StatusBorder | StatusEnabled
	window := g.NewWindowRaw(nil, flags, 0, 0, 1, 1, nil)
	list := NewScrollListBoxRaw(g, nil, flags, 0, 0, 1, 1,
		&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{})
	entry := NewEntryFieldRaw(g, nil, flags, 0, 0, 1, 1,
		&WindowData{Style: StyleEntryField}, &EntryFieldData{})
	for _, win := range []*Window{window, list, entry} {
		win.SetDraw(func(*Window, *WindowData) int { return 1 })
	}
	var tiles [8]noxrender.Image
	g.SetBorders(Borders{
		CornerUL: &tiles[0], CornerUR: &tiles[1], CornerLL: &tiles[2], CornerLR: &tiles[3],
		Horizontal: &tiles[4], HorizontalShort: &tiles[5], Vertical: &tiles[6], VerticalShort: &tiles[7],
	})
	var calls [][3]int
	g.SetSpriteDrawer(func(img *noxrender.Image, pos image.Point) {
		for i := range tiles {
			if img == &tiles[i] {
				calls = append(calls, [3]int{i, pos.X, pos.Y})
				return
			}
		}
		t.Fatalf("unknown border sprite %p", img)
	})
	differences, totalCalls := 0, 0
	for _, tc := range cases {
		calls = calls[:0]
		win := window
		if tc.Style.IsScrollListBox() {
			win = list
		} else if tc.Style.IsEntryField() {
			win = entry
			entryFieldData(win).MaxWidth = tc.WidthLimit
		}
		win.SetOffs(image.Pt(tc.Origin[0], tc.Origin[1]))
		win.SetSize(image.Pt(tc.Size[0], tc.Size[1]))
		draw := win.DrawData()
		draw.Style = tc.Style
		draw.SetText("")
		if tc.Caption {
			draw.SetText("Nox")
		}
		win.drawWindowAndChildren_46C370()
		totalCalls += len(calls)
		if !slices.Equal(calls, tc.Calls) {
			differences++
			if differences <= 5 {
				t.Logf("style %#x, origin %v, size %v: calls %v, GAME.EXE %v", tc.Style, tc.Origin, tc.Size, calls, tc.Calls)
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d window borders differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d border cases and %d sprite calls", len(cases), totalCalls)
}

func TestWindowBorderLimitsWrappedTileSpan(t *testing.T) {
	var borders Borders
	count := 0
	borders.drawTiles_4A9E90(func(*noxrender.Image, image.Point) {
		count++
		if count > 16 {
			t.Fatal("wrapped coordinates exceeded the available border tiles")
		}
	}, math.MaxInt32-60, -51, 81, 44)
	if count != 16 {
		t.Fatalf("drew %d tiles, want 16", count)
	}
}
