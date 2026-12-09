package opennox

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/opennox/libs/noximage/pcx"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestOptionsPanelFrameFitsItsWindow(t *testing.T) {
	art := image.NewNRGBA(image.Rect(0, 0, 220, 225))
	backdrop := color.NRGBA{R: 64, G: 32, B: 16, A: 255}
	metal := color.NRGBA{R: 184, G: 160, B: 128, A: 255}
	artOrigin := image.Pt(71, -2)
	imageOffset := image.Pt(2, 2)
	frame := image.Rect(107, 111, 257, 202).Sub(artOrigin.Add(imageOffset))
	draw.Draw(art, art.Bounds(), image.NewUniform(backdrop), image.Point{}, draw.Src)
	draw.Draw(art, frame, image.NewUniform(metal), image.Point{}, draw.Src)
	draw.Draw(art, frame.Inset(8), image.NewUniform(color.Black), image.Point{}, draw.Src)
	background := noxrender.NewRawImage(3, pcx.Encode(&pcx.Image{
		Image:     art,
		ImageMeta: pcx.ImageMeta{Type: 3, Point: artOrigin},
	}))
	t.Cleanup(background.Free)

	for _, size := range []image.Point{{470, 13}, {135, 36}, {140, 42}} {
		sprite := optionsPanelFrame(background, imageOffset, size)
		if sprite == nil {
			t.Fatalf("missing Options frame for %v", size)
		}
		got, err := pcx.Decode(bytes.NewReader(sprite.Pixdata()), byte(sprite.Type()))
		if err != nil {
			t.Fatal(err)
		}
		if got.Point != (image.Point{}) || got.Bounds() != (image.Rectangle{Max: size}) {
			t.Errorf("panel %v draws at %v with bounds %v", size, got.Point, got.Bounds())
		}
		if edge := color.NRGBAModel.Convert(got.At(0, 0)); edge != metal {
			t.Errorf("panel %v outer edge = %v, want metal without the surrounding texture", size, edge)
		}
		mid := size.Div(2)
		if interior := color.NRGBAModel.Convert(got.At(mid.X, mid.Y)); interior != (color.NRGBA{A: 255}) {
			t.Errorf("panel %v interior = %v, want opaque black", size, interior)
		}
	}
}
