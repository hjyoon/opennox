package gui

import (
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestColorSliderDrawsFilledThumbAndTrack(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	t.Cleanup(g.DestroyAll)

	enabled := noxcolor.RGB5551Color(230, 165, 65)
	selected := noxcolor.RGB5551Color(40, 208, 80)
	for _, tc := range []struct {
		name    string
		style   StyleFlags
		size    image.Point
		focused bool
		track   noxcolor.RGBA5551
	}{
		{"horizontal idle", StyleHorizSlider, image.Pt(100, 14), false, enabled},
		{"horizontal focus", StyleHorizSlider, image.Pt(100, 14), true, enabled},
		{"vertical focus", StyleVertSlider, image.Pt(14, 100), true, selected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draw := WindowData{Style: tc.style}
			draw.SetEnabledColor(enabled)
			draw.SetSelectedColor(selected)
			draw.SetBackgroundColor(color.Transparent)
			draw.SetHighlightColor(color.Transparent)
			win := NewSliderRaw(g, nil, StatusEnabled|StatusNoFocus, 40, 20, tc.size.X, tc.size.Y, &draw, &SliderData{Max: 3})
			if win == nil || win.LastChild() == nil {
				t.Fatal("slider thumb was not created")
			}
			defer func() { win.Destroy(); g.FreeDestroyed() }()
			if tc.focused {
				win.DispatchWindowMessage(WindowFocusGained)
			}
			pix := noximage.NewImage16(r.Data().RenderBounds())
			r.SetPixBuffer(pix)
			g.Draw()

			thumbFill := win.LastChild().GlobalPos().Add(image.Pt(3, 3))
			if got := pix.Pix[pix.PixOffset(thumbFill.X, thumbFill.Y)]; got != enabled.Color16() {
				t.Errorf("thumb fill = %#x, want %#x", got, enabled.Color16())
			}
			track := win.GlobalPos().Add(tc.size.Div(2))
			if got := pix.Pix[pix.PixOffset(track.X, track.Y)]; got != tc.track.Color16() {
				t.Errorf("track color = %#x, want %#x", got, tc.track.Color16())
			}
		})
	}
}

func TestSliderThumbStartsWithOwnDrawState(t *testing.T) {
	g := New(nil)
	defer func() {
		g.DestroyAll()
		g.alloc.Free()
	}()
	track := WindowData{
		Style: StyleHorizSlider | StyleMouseTrack, StateFlags: 0x6,
		ImgPtVal: image.Pt(5, -2),
	}
	track.SetText("track")
	slider := NewSliderRaw(g, nil, StatusImage|StatusEnabled, 12, 15, 101, 17, &track, &SliderData{Max: 100})
	if slider == nil || slider.LastChild() == nil {
		t.Fatal("slider thumb was not created")
	}
	thumb := slider.LastChild()
	draw := thumb.DrawData()
	if draw.Window != slider || draw.Style != StylePushButton || draw.StateFlags != 0 ||
		draw.ImgPtVal != (image.Point{}) || draw.Text() != "" {
		t.Fatalf("thumb inherited track state: owner %p, style %v, flags %#x, offset %v, text %q",
			draw.Window, draw.Style, draw.StateFlags, draw.ImgPtVal, draw.Text())
	}
	thumb.DispatchInputEvent(&WindowMouseEnterLeave{Event: EventMouseEnter, Pos: thumb.GlobalPos()})
	if draw.StateFlags != 0 {
		t.Fatalf("hover on the thumb changed its draw state to %#x", draw.StateFlags)
	}
}

func TestSliderTrackKeepsOriginalInstalledDraw4B51A0(t *testing.T) {
	// The PE32 installer and draw entries ran unchanged. The fixture records
	// calls at the primitive fill and sprite draw boundaries.
	var fixture struct {
		GameExeSHA256                  string
		Position, Size, ParentPosition [2]int
		Colors                         [3]uint32
		Cases                          []struct {
			Name, DrawEntry   string
			Style, StyleAfter StyleFlags
			Flags, FlagsAfter StatusFlags
			DisabledSprite    int
			FillCalls         [][5]int
			SpriteCalls       [][3]int
		}
	}
	raw, err := os.ReadFile("testdata/slider_track_install_original_4b51a0_4b5500.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original slider track cases")
	}

	render := listBoxTestRender(t)
	images := loadControlImageTestSprites(t, render)
	sprites := []*noxrender.Image{nil, images[0], images[1]}
	g := New(render)
	t.Cleanup(g.DestroyAll)
	parentPosition := image.Pt(fixture.ParentPosition[0], fixture.ParentPosition[1])
	parent := g.NewWindowRaw(nil, StatusEnabled, parentPosition.X, parentPosition.Y, 100, 100, nil)
	frame := noximage.NewImage16(render.Data().RenderBounds())
	render.SetPixBuffer(frame)
	pos := image.Pt(fixture.Position[0], fixture.Position[1])
	size := image.Pt(fixture.Size[0], fixture.Size[1])
	origin := pos.Add(parentPosition)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			clear(frame.Pix)
			var drawn [][3]int
			g.SetSpriteDrawer(func(img *noxrender.Image, pos image.Point) {
				drawn = append(drawn, [3]int{slices.Index(sprites, img), pos.X, pos.Y})
			})
			draw := WindowData{
				Style: tc.Style, BgImageHnd: sprites[1].C(), DisImageHnd: sprites[tc.DisabledSprite].C(),
				BgColorVal: fixture.Colors[0], EnColorVal: fixture.Colors[1], DisColorVal: fixture.Colors[2],
			}
			win := NewSliderRaw(g, parent, tc.Flags, pos.X, pos.Y, size.X, size.Y, &draw, &SliderData{Max: 100})
			if win == nil {
				t.Fatal("slider constructor failed")
			}
			defer func() { win.Destroy(); g.FreeDestroyed() }()
			win.Flags = win.Flags&^(StatusEnabled|StatusImage) | tc.FlagsAfter
			win.DrawData().Style = tc.StyleAfter
			win.Draw()
			if !slices.Equal(drawn, tc.SpriteCalls) {
				t.Errorf("sprite calls %v, want %v from %s", drawn, tc.SpriteCalls, tc.DrawEntry)
			}
			for y := origin.Y - 1; y <= origin.Y+size.Y; y++ {
				for x := origin.X - 1; x <= origin.X+size.X; x++ {
					var want uint16
					for _, fill := range tc.FillCalls {
						box := image.Rect(fill[1], fill[2], fill[1]+fill[3], fill[2]+fill[4])
						if image.Pt(x, y).In(box) {
							want = uint16(uint32(fill[0]) >> 16)
						}
					}
					if got := frame.Pix[frame.PixOffset(x, y)]; got != want {
						t.Fatalf("pixel at %d,%d is %#04x, want %#04x from %s", x, y, got, want, tc.DrawEntry)
					}
				}
			}
		})
	}
}
