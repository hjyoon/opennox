package opennox

import (
	"image"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func TestMonsterHealthBarKeepsSignedElevationAndPoisonPalette(t *testing.T) {
	render := noxrender.NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	renderData, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(renderData)
	pixels := noximage.NewImage16(image.Rect(0, 0, 200, 150))
	render.SetPixBuffer(pixels)
	renderData.SetClip(false)
	c := &Client{r: NewNoxRender(render)}
	background, poisonFill := uint16(0x0001), uint16(0x07C1)
	oldBackground, oldHighlight := legacy.Get_nox_color_black_2650656(), legacy.ClientHighlightColor_853BAC()
	t.Cleanup(func() {
		legacy.Set_nox_color_black_2650656(oldBackground)
		legacy.SetClientHighlightColor_853BAC(oldHighlight)
	})
	legacy.Set_nox_color_black_2650656(uint32(background))
	legacy.SetClientHighlightColor_853BAC(uint32(poisonFill))
	viewport := &noxrender.Viewport{
		Screen: image.Rectangle{Min: image.Pt(9, 11)},
		World:  image.Rectangle{Min: image.Pt(13, 17)},
	}
	drawable := &client.Drawable{
		WorldPosition: image.Pt(142, 100),
		Elevation:     0xFFF9, // PE32 signed height -7.
		ZSizeMin:      -10.5,
		ZSizeMax:      20.75,
	}
	drawable.Shape.Circle.Radius = 8.9
	c.drawMonsterHealthBar_4BC080(viewport, drawable, 3, 8, true)

	// GAME.EXE 004BC137 and 004BC167 draw (155,81,2,31) and (155,101,2,11).
	for _, sample := range []struct {
		x, y int
		want uint16
	}{
		{154, 81, 0}, {155, 80, 0}, {155, 81, background}, {156, 100, background},
		{155, 101, poisonFill}, {156, 111, poisonFill}, {157, 111, 0}, {155, 112, 0},
	} {
		if got := pixels.Pix[sample.y*pixels.Stride+sample.x]; got != sample.want {
			t.Errorf("health bar pixel (%d,%d) = %#x, want %#x", sample.x, sample.y, got, sample.want)
		}
	}
	if got := uint16(noxcolor.ToRGBA5551Color(renderData.Color2())); got != poisonFill {
		t.Errorf("final primitive color = %#x, want %#x", got, poisonFill)
	}
}
