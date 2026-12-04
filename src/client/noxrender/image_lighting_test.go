package noxrender

import (
	"encoding/binary"
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"
)

func TestSpriteLightingMatchesGAMEEXE(t *testing.T) {
	for _, test := range []struct {
		name       string
		alpha      byte
		command    byte
		source     []byte
		background []uint16
		want       []uint16
	}{
		{
			name:       "half alpha material at 004C94D0",
			alpha:      128,
			command:    3<<imageRunMaterialShift | imageRunMaterial,
			source:     []byte{0, 128, 255},
			background: []uint16{0x27bc, 0x6308, 0x4c02},
			want:       []uint16{0x04e8, 0x10e6, 0x1469},
		},
		{
			name:       "full global alpha with RGBA4444 at 004C97F0",
			alpha:      255,
			command:    imageRunColorAlpha,
			source:     []byte{0x0f, 0xf0, 0xff, 0xff, 0x00, 0x00, 0x62, 0x70},
			background: []uint16{0x7ebf, 0x58db, 0x6624, 0x0fc0},
			want:       []uint16{0x7822, 0x779d, 0x6624, 0x1341},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			width := len(test.want)
			pixels := noximage.NewImage16(image.Rect(0, 0, width, 1))
			copy(pixels.Pix, test.background)
			state := newRenderData(width, 1)
			state.SetClip(true)
			state.SetAlphaEnabled(true)
			state.SetAlpha(test.alpha)
			state.SetMaterialRGB(3, 201, 113, 247)
			state.SetColorMultiplication_4345F0(1)
			state.SetSpriteColorMultiplier(Color16{R: 64, G: 132, B: 150})
			render := NewRender(nil, nil)
			t.Cleanup(render.Part.Free)
			render.SetData(state)
			render.SetPixBuffer(pixels)

			data := make([]byte, imagePixelHeaderSize)
			binary.LittleEndian.PutUint32(data, uint32(width))
			binary.LittleEndian.PutUint32(data[4:], 1)
			data = append(data, test.command, byte(width))
			data = append(data, test.source...)
			render.DrawImage16(NewRawImage16(4, data), image.Point{})
			if got := pixels.Pix[:width]; !slices.Equal(got, test.want) {
				t.Fatalf("RGB555 pixels = %04x, want GAME.EXE %04x", got, test.want)
			}
		})
	}
}
