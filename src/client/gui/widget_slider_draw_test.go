package gui

import (
	"image"
	"image/color"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestColorSliderDrawsFilledThumbAndTrack(t *testing.T) {
	r := listBoxTestRender(t)
	g := New(r)
	t.Cleanup(g.DestroyAll)

	enabled := noxcolor.RGB5551Color(230, 165, 65)
	selected := noxcolor.RGB5551Color(40, 208, 80)
	for _, tc := range []struct {
		name  string
		style StyleFlags
		size  image.Point
		hover bool
		track noxcolor.RGBA5551
	}{
		{"horizontal idle", StyleHorizSlider, image.Pt(100, 14), false, enabled},
		{"horizontal hover", StyleHorizSlider, image.Pt(100, 14), true, enabled},
		{"vertical hover", StyleVertSlider, image.Pt(14, 100), true, selected},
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
			if tc.hover {
				win.DispatchInputEvent(&WindowMouseEnterLeave{Event: 17})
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
