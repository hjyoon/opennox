package client

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestDrawableSetLightIntensityWithoutLegacyBlobInit(t *testing.T) {
	var dr Drawable
	dr.SetLightIntensity(75.5)
	if dr.LightIntensity != 63 || dr.LightIntensityFixed16 != 63*0x10000 || dr.LightRadius != 181 {
		t.Fatalf("light intensity = %v, fixed %d, radius %d; want 63, %d, 181",
			dr.LightIntensity, dr.LightIntensityFixed16, dr.LightRadius, 63*0x10000)
	}
}

func TestDrawableLinkTypePreservesOriginalUnorderedLight(t *testing.T) {
	for _, tc := range []struct {
		name        string
		input, want uint32
	}{
		{"positive quiet NaN", 0x7FC12345, 0xFFC12345},
		{"negative quiet NaN", 0xFFC12345, 0x7FC12345},
		{"positive signaling NaN", 0x7F812345, 0xFFC12345},
		{"negative signaling NaN", 0xFF812345, 0x7FC12345},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// On an unordered comparison, 0044D200 reverses the sign.
			// The FSTP quiets signaling NaNs, and 0044D239 skips light setup.
			color := noxrender.RGB{R: 120, G: 110, B: 100}
			var drawable Drawable
			drawable.LinkType(1, &ObjectType{
				LightIntensity: math.Float32frombits(tc.input),
				LightColor:     color,
			})
			if got := math.Float32bits(drawable.LightIntensity); got != tc.want || drawable.SubtractLight != 1 {
				t.Fatalf("light intensity = %#08x with subtract %d, want %#08x with subtract 1",
					got, drawable.SubtractLight, tc.want)
			}
			if drawable.LightFlags != lightColorSourceUnset || drawable.LightColor != color ||
				drawable.LightRadius != 0 || drawable.LightIntensityFixed16 != 0 {
				t.Fatalf("light setup changed source, color, radius or fixed intensity: %d %+v %d %d",
					drawable.LightFlags, drawable.LightColor, drawable.LightRadius, drawable.LightIntensityFixed16)
			}
		})
	}
}
