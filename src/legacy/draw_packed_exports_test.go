//go:build cgo

package legacy

import (
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestLegacyDrawingExportsKeepPackedColors(t *testing.T) {
	const (
		width   = 12
		height  = 8
		surface = 0x21f0
		red     = 0x7c00
		green   = 0x03e0
	)
	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	data := &noxrender.RenderData{}
	r.SetData(data)
	frame := noximage.NewImage16(image.Rect(0, 0, width, height))
	r.SetPixBuffer(frame)
	oldClient := GetClient
	t.Cleanup(func() { GetClient = oldClient })
	GetClient = func() Client {
		return clientMeterWindowTestClient{render: meterRasterTestRenderer{NoxRender: r}}
	}

	t.Run("color setters", func(t *testing.T) {
		text := uint32(0x80010002)
		primary := uint32(0x04b77c00)
		nox_xxx_drawSetTextColor_434390(int32(text))
		nox_xxx_drawSetColor_4343E0(int32(primary))
		if got := data.TextColorPacked(); got != text {
			t.Errorf("text color = %08x, want %08x", got, text)
		}
		if got := data.ColorPacked(); got != primary {
			t.Errorf("primary color = %08x, want %08x", got, primary)
		}
	})
	reset := func() []uint16 {
		for i := range frame.Pix {
			frame.Pix[i] = surface
		}
		data.SetColor2Packed(green<<16 | red)
		return slices.Clone(frame.Pix)
	}
	t.Run("rectangle", func(t *testing.T) {
		want := reset()
		for y := 1; y < 3; y++ {
			copy(want[y*width+1:], []uint16{red, green, red})
		}
		nox_client_drawRectFilledOpaque_49CE30(1, 1, 3, 2)
		if !slices.Equal(frame.Pix, want) {
			t.Fatalf("rectangle row = %04x, want %04x", frame.Row(1)[1:4], want[width+1:width+4])
		}
	})
	t.Run("border", func(t *testing.T) {
		want := reset()
		copy(want[2*width+3:], []uint16{red, red, green, red, green})
		want[3*width+3], want[3*width+7] = red, red
		copy(want[4*width+3:], []uint16{red, red, green, red, red})
		nox_client_drawBorderLines_49CC70(3, 2, 5, 3)
		if !slices.Equal(frame.Pix, want) {
			t.Fatalf("border top = %04x, want %04x", frame.Row(2)[3:8], want[2*width+3:2*width+8])
		}
	})
	t.Run("circle", func(t *testing.T) {
		reset()
		word := uint32(0x800103e0)
		nox_video_drawCircleColored_4C3270(5, 3, 2, int32(word))
		if got := data.Color2Packed(); got != word {
			t.Errorf("circle color = %08x, want %08x", got, word)
		}
		if got := frame.RGBA5551At(7, 3).Color16(); got != green {
			t.Errorf("circle pixel = %04x, want %04x", got, green)
		}
	})
}
