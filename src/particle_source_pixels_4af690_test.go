package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestParticleSourcePixels4AF690(t *testing.T) {
	mixedRuns := []byte{
		0x11, 1, 2, 2, 1, 0, 2, 0, 3, 2, 0x34, 1, 21, 5, 2, 0, 0, 1, 0, 6, 1, 0, 0, 7, 1,
		1, 2, 2, 4, 3, 0, 4, 0, 5, 0, 6, 0, 1, 4,
	}
	for _, tc := range []struct {
		name                 string
		size, offset, origin image.Point
		runs                 []byte
		count                int
		points               []image.Point
	}{
		{"mixed draw opcodes", image.Pt(10, 2), image.Pt(-4, 7), image.Pt(140, 300), mixedRuns, 3,
			[]image.Point{{X: 139, Y: 307}, {X: 142, Y: 307}, {X: 140, Y: 308}}},
		{"request more samples than opaque pixels", image.Pt(10, 2), image.Pt(-4, 7), image.Pt(140, 300), mixedRuns, 12,
			[]image.Point{{X: 137, Y: 307}, {X: 138, Y: 307}, {X: 139, Y: 307}, {X: 140, Y: 307}, {X: 141, Y: 307},
				{X: 142, Y: 307}, {X: 138, Y: 308}, {X: 139, Y: 308}, {X: 140, Y: 308}, {X: 141, Y: 308}}},
		{"wide sprite and signed offset", image.Pt(258, 1), image.Pt(-258, 270), image.Pt(1000, 800),
			[]byte{1, 254, 4, 4, 24, 25, 26, 27}, 1, []image.Point{{X: 998, Y: 1070}}},
		{"tall sprite", image.Pt(1, 260), image.Pt(12, -70), image.Pt(100, 800),
			bytes.Repeat([]byte{4, 1, 1}, 260), 1, []image.Point{{X: 112, Y: 988}}},
		{"zero requested", image.Pt(10, 2), image.Pt(-4, 7), image.Pt(140, 300), mixedRuns, 0, nil},
		{"truncated run", image.Pt(10, 2), image.Pt(-4, 7), image.Pt(140, 300), mixedRuns[:len(mixedRuns)-3], 3, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data []byte
			for _, word := range []int{tc.size.X, tc.size.Y, tc.offset.X, tc.offset.Y} {
				data = binary.LittleEndian.AppendUint32(data, uint32(word))
			}
			data = append(data, 0x80)
			data = append(data, tc.runs...)
			sprite := noxrender.NewRawImage(3, data)
			t.Cleanup(sprite.Free)
			fx := spriteParticleEffect{sourceImage: sprite, imageOrigin: tc.origin, count: tc.count}
			var got []image.Point
			fx.sampleSourcePixels_4AF690(func(point image.Point) { got = append(got, point) })
			if !slices.Equal(got, tc.points) {
				t.Errorf("sample points = %v, want %v", got, tc.points)
			}
		})
	}
}
