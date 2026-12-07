package noxrender

import (
	"image"
	"image/color"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestOriginalCinemaAndScreenFadeSteps(t *testing.T) {
	const height = 480
	pixels := noximage.NewImage16(image.Rect(0, 0, 4, height))
	renderer := new(NoxRender)
	renderer.SetData(newRenderData(4, height))
	renderer.SetPixBuffer(pixels)
	const white = uint16(0x7fff)
	fill := func() {
		for i := range pixels.Pix {
			pixels.Pix[i] = white
		}
	}

	renderer.FadeInCinema(.16, 10, color.Black)
	for i := 0; i < 12; i++ {
		fill()
		renderer.DrawFade(false)
	}
	if bottomOfBar, next := pixels.Pix[pixels.PixOffset(2, 74)], pixels.Pix[pixels.PixOffset(2, 75)]; bottomOfBar != 0 || next != white {
		t.Fatalf("original retained bars are 75 pixels, got rows 74 and 75 as %#x and %#x", bottomOfBar, next)
	}

	renderer.FadeReset()
	renderer.FadeOutScreen(25, false, nil)
	for i := 0; i <= 25; i++ {
		fill()
		renderer.DrawFade(false)
	}
	want := uint16(noxcolor.RGB5551Color(247, 247, 247))
	if got := pixels.Pix[0]; got != want {
		t.Fatalf("last 25-frame fade-out pixel = %#x, want %#x", got, want)
	}
}
