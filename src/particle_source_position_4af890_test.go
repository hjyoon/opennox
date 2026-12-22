package opennox

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/opennox/v1/client"
)

func TestParticleSourcePosition4AF890(t *testing.T) {
	for _, tc := range []struct {
		name           string
		world, want    image.Point
		header, bounds uint32
		z, spriteZ     int16
	}{
		{"drawn sprite", image.Pt(1000, 800), image.Pt(982, 776), 1<<16 | 24<<8 | 18, 48<<16 | 36, 0, 0},
		{"signed heights", image.Pt(1000, 800), image.Pt(982, 787), 1<<16 | 24<<8 | 18, 48<<16 | 36, -7, -4},
		{"unsigned anchors", image.Pt(1000, 800), image.Pt(800, 533), 1<<16 | 240<<8 | 200, 0xffffffff, 13, 14},
		{"DWORD subtraction", image.Pt(math.MinInt32, math.MinInt32), image.Pt(math.MaxInt32, math.MaxInt32-2), 1<<16 | 1, 0, 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			drawable := &client.Drawable{
				WorldPosition:            tc.world,
				ImageAnchorAndBoundsFlag: tc.header,
				ImageBoundsSize:          tc.bounds,
				Elevation:                uint16(tc.z),
				SpriteZOffset:            uint16(tc.spriteZ),
			}
			fx := &spriteParticleEffect{drawable: drawable}
			fx.setSourceImagePosition_4AF890()
			if fx.imageOrigin != tc.want {
				t.Errorf("origin = %v, want %v", fx.imageOrigin, tc.want)
			}
		})
	}
}
