package gui

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestListBoxKeepsOriginalInstalledDraw4A3C00(t *testing.T) {
	// GAME.EXE ran the installer, its window setters, and the installed
	// drawing callback. The fixture records fills and sprite calls.
	var fixture struct {
		GameExeSHA256  string
		Position, Size [2]int
		Colors         [2]uint32
		Cases          []struct {
			Name, DrawEntry   string
			Flags, FlagsAfter StatusFlags
			Reinstall         bool
			FlagsAtClipSave   *StatusFlags
			DisabledSprite    int
			Sprites           [][3]int
			Fills             []struct {
				Color uint32
				Rect  [4]int
			}
		}
	}
	raw, err := os.ReadFile("testdata/list_box_installed_draw_original_4a3c00.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original list box draw cases")
	}

	render := listBoxTestRender(t)
	images := loadControlImageTestSprites(t, render)
	sprites := []*noxrender.Image{nil, images[0], images[1]}
	g := New(render)
	t.Cleanup(g.alloc.Free)
	t.Cleanup(g.DestroyAll)
	frame := noximage.NewImage16(render.Data().RenderBounds())
	render.SetPixBuffer(frame)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			clear(frame.Pix)
			var drawn [][3]int
			g.SetSpriteDrawer(func(img *noxrender.Image, at image.Point) {
				drawn = append(drawn, [3]int{slices.Index(sprites, img), at.X, at.Y})
			})
			draw := WindowData{
				Style: StyleScrollListBox, BgColorVal: fixture.Colors[0], DisColorVal: fixture.Colors[1],
				BgImageHnd: sprites[1].C(), DisImageHnd: sprites[tc.DisabledSprite].C(),
				EnColorVal: 0x80000000, SelColorVal: 0x80000000, TextColorVal: 0x80000000,
			}
			win := NewScrollListBoxRaw(g, nil, tc.Flags, fixture.Position[0], fixture.Position[1],
				fixture.Size[0], fixture.Size[1], &draw, &ScrollListBoxData{})
			if win == nil {
				t.Fatal("could not create list box")
			}
			defer func() { win.Destroy(); g.FreeDestroyed() }()
			win.Flags = tc.FlagsAfter
			if tc.Reinstall {
				ScrollListBoxInit(win)
			}
			if tc.FlagsAtClipSave != nil {
				g.SetRenderClipSnapshot(func() { win.Flags = *tc.FlagsAtClipSave }, func() {})
				defer func() { g.beginRenderClipSnapshot = nil }()
			}
			win.Draw()
			if !slices.Equal(drawn, tc.Sprites) {
				t.Errorf("sprite calls %v, want %v from %s", drawn, tc.Sprites, tc.DrawEntry)
			}
			want := noximage.NewImage16(frame.Bounds())
			for _, fill := range tc.Fills {
				x, y, width, height := fill.Rect[0], fill.Rect[1], fill.Rect[2], fill.Rect[3]
				for row := y; row < y+height; row++ {
					start := want.PixOffset(x, row)
					for col := range width {
						want.Pix[start+col] = uint16(fill.Color >> 16)
					}
				}
			}
			if !slices.Equal(frame.Pix, want.Pix) {
				t.Errorf("frame fills differ from %s", tc.DrawEntry)
			}
		})
	}
}
