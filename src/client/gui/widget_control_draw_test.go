package gui

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestPlainControlDrawAgainstGameEXE(t *testing.T) {
	type primitive struct {
		Kind   string
		Color  uint32
		Coords [4]int
	}
	type drawCase struct {
		Kind       string
		Enabled    bool
		State      uint32
		Size       [2]int
		Colors     [5]uint32
		FinalColor uint32
		Drawn      []primitive
	}
	const (
		background = 0x7c007c00
		enabled    = 0x001f001f
		highlight  = 0x03e003e0
		disabled   = 0x42104210
		selected   = 0x7fe07fe0
		initial    = 0x7c1f7c1f
	)
	size := [2]int{41, 21}
	palette := [5]uint32{background, enabled, highlight, disabled, selected}
	cases := []drawCase{
		{"button", true, 6, size, palette, selected, []primitive{
			{"border", enabled, [4]int{32, 41, 41, 21}},
			{"fill", selected, [4]int{33, 42, 39, 19}},
		}},
		{"checkbox", true, 6, size, palette, highlight, []primitive{
			{"fill", background, [4]int{32, 41, 41, 21}},
			{"border", highlight, [4]int{36, 46, 10, 10}},
			{"fill", selected, [4]int{37, 47, 8, 8}},
			{"vector", highlight, [4]int{36, 46, 9, 9}},
			{"vector", highlight, [4]int{36, 55, 9, -9}},
		}},
		{"radio", true, 6, size, palette, selected, []primitive{
			{"fill", background, [4]int{36, 46, 10, 10}},
			{"border", highlight, [4]int{36, 46, 10, 10}},
			{"fill", selected, [4]int{37, 47, 8, 8}},
		}},
	}
	if file := os.Getenv("NOX_ORIGINAL_CONTROL_DRAW"); file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE control drawing fixture")
		}
	}
	render := listBoxTestRender(t)
	g := New(render)
	defer func() { g.DestroyAll(); g.alloc.Free() }()
	parent := g.NewWindowRaw(nil, StatusEnabled, 19, 23, 100, 100, nil)
	win := g.NewWindowRaw(parent, StatusEnabled, 13, 18, size[0], size[1], nil)
	pixels := noximage.NewImage16(render.Data().RenderBounds())
	reference := noximage.NewImage16(render.Data().RenderBounds())
	procs := map[string]WindowDrawFunc{
		"button":   DrawButtonWithoutImage_4A81D0,
		"checkbox": drawCheckboxWithoutImage_4A8EA0,
		"radio":    drawRadioButtonWithoutImage_4A8820,
	}
	stateDifferences, pixelDifferences := 0, 0
	for _, tc := range cases {
		proc := procs[tc.Kind]
		if proc == nil {
			t.Fatalf("unknown GAME.EXE plain control %q", tc.Kind)
		}
		win.Flags = 0
		if tc.Enabled {
			win.Flags = StatusEnabled
		}
		win.SetSize(image.Pt(tc.Size[0], tc.Size[1]))
		draw := WindowData{
			StateFlags:   tc.State,
			BgColorVal:   tc.Colors[0],
			EnColorVal:   tc.Colors[1],
			HlColorVal:   tc.Colors[2],
			DisColorVal:  tc.Colors[3],
			SelColorVal:  tc.Colors[4],
			TextColorVal: noxcolor.Transparent32RGBA5551,
		}
		clear(pixels.Pix)
		render.SetPixBuffer(pixels)
		render.Data().SetColor2(noxcolor.RGBA5551(initial & 0xffff))
		if got := proc(win, &draw); got != 1 {
			t.Fatalf("%s draw response = %d, want 1", tc.Kind, got)
		}
		color := noxcolor.ToRGBA5551Color(render.Data().Color2()).Color32()
		if color != tc.FinalColor {
			stateDifferences++
			if stateDifferences <= 5 {
				t.Logf("%s enabled %t state %#x palette %x: final primitive color %#x, GAME.EXE %#x",
					tc.Kind, tc.Enabled, tc.State, tc.Colors, color, tc.FinalColor)
			}
		}
		clear(reference.Pix)
		render.SetPixBuffer(reference)
		for _, op := range tc.Drawn {
			x, y, w, h := op.Coords[0], op.Coords[1], op.Coords[2], op.Coords[3]
			color := noxcolor.RGBA5551(op.Color)
			switch op.Kind {
			case "border":
				render.DrawBorder(x, y, w, h, color)
			case "fill":
				render.DrawRectFilledOpaque(x, y, w, h, color)
			case "vector":
				render.DrawVector(image.Pt(x, y), image.Pt(w, h), color)
			default:
				t.Fatalf("unknown GAME.EXE primitive %q", op.Kind)
			}
		}
		if !slices.Equal(pixels.Pix, reference.Pix) {
			pixelDifferences++
			if pixelDifferences <= 5 {
				t.Logf("%s enabled %t state %#x palette %x: pixels differ from the GAME.EXE draw calls",
					tc.Kind, tc.Enabled, tc.State, tc.Colors)
			}
		}
	}
	if stateDifferences != 0 || pixelDifferences != 0 {
		t.Fatalf("of %d control draw cases, %d have different renderer state and %d have different pixels",
			len(cases), stateDifferences, pixelDifferences)
	}
	t.Logf("matched %d plain control draw cases", len(cases))
}
