package opennox

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/noximage/pcx"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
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
	draw.Draw(art, frame.Inset(6), image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(art, frame.Inset(8), image.NewUniform(backdrop), image.Point{}, draw.Src)
	art.Set(frame.Min.X, frame.Min.Y, color.Black)
	background := noxrender.NewRawImage(3, pcx.Encode(&pcx.Image{
		Image:     art,
		ImageMeta: pcx.ImageMeta{Type: 3, Point: artOrigin},
	}))
	t.Cleanup(background.Free)

	for _, size := range []image.Point{{360, 33}, {140, 42}} {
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
		if edge := color.NRGBAModel.Convert(got.At(1, 0)); edge != metal {
			t.Errorf("panel %v outer edge = %v, want metal without the surrounding texture", size, edge)
		}
		if corner := color.NRGBAModel.Convert(got.At(0, 0)); corner != (color.NRGBA{}) {
			t.Errorf("panel %v exterior corner = %v, want transparent", size, corner)
		}
		// Sample both the center tile and the black pixels inside the left bevel.
		mid := size.Div(2)
		wantFill := color.NRGBA{A: 255}
		for _, pt := range []image.Point{mid, image.Pt(6, mid.Y)} {
			if pixel := color.NRGBAModel.Convert(got.At(pt.X, pt.Y)); pixel != wantFill {
				t.Errorf("panel %v interior at %v = %v, want %v", size, pt, pixel, wantFill)
			}
		}

		renderer := noxrender.NewRender(nil, nil)
		renderer.SetData(&noxrender.RenderData{})
		canvas := noximage.NewImage16(image.Rectangle{Max: size.Add(image.Pt(2, 2))})
		renderer.SetPixBuffer(canvas)
		renderer.ClearScreen(backdrop)
		origin := image.Pt(1, 1)
		renderer.DrawImage16(sprite, origin)
		if pixel := color.NRGBAModel.Convert(canvas.At(origin.X, origin.Y)); pixel != backdrop {
			t.Errorf("panel %v painted over the backdrop at its corner: got %v, want %v", size, pixel, backdrop)
		}
		inside := origin.Add(mid)
		if pixel := color.NRGBAModel.Convert(canvas.At(inside.X, inside.Y)); pixel != wantFill {
			t.Errorf("panel %v failed to fill its interior: got %v, want %v", size, pixel, wantFill)
		}

		// Check the panel without stock artwork, including its inactive label.
		renderer.ClearScreen(backdrop)
		g := gui.New(renderer)
		t.Cleanup(g.DestroyAll)
		c := &Client{Client: &client.Client{GUI: g}, r: NewNoxRender(renderer)}
		root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, canvas.Rect.Dx(), canvas.Rect.Dy(), nil)
		root.DrawData().SetBackgroundColor(color.Transparent)
		panel := c.addOptionsPanel(root, 1, image.Rectangle{Min: origin, Max: origin.Add(size)}, gui.StatusEnabled)
		label := g.NewStaticText(panel, 2, 2, 1, 20, 9, true, false, "")
		label.DrawData().SetTextColor(color.Transparent)
		g.Draw()
		for _, pt := range []image.Point{{}, origin, origin.Add(image.Pt(3, 2))} {
			if pixel := color.NRGBAModel.Convert(canvas.At(pt.X, pt.Y)); pixel != backdrop {
				t.Errorf("panel %v drew outside the inset at %v: got %v, want %v", size, pt, pixel, backdrop)
			}
		}
		if pixel := color.NRGBAModel.Convert(canvas.At(inside.X, inside.Y)); pixel != wantFill {
			t.Errorf("panel %v without art failed to fill its interior: got %v, want %v", size, pixel, wantFill)
		}
	}
}
