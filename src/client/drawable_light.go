package client

import (
	"math"

	"github.com/opennox/opennox/v1/client/noxrender"
)

const (
	// DrawableLightConeMode is written by GAME.EXE 00484C23 and 0044B31E.
	DrawableLightConeMode = 0
	// DrawableLightRadialMode selects radial falloff at GAME.EXE 00469252.
	DrawableLightRadialMode = 0xFFFF
)

// These values record the source of the RGB channels in the PE32 light block.
const (
	lightColorSourceUnset        = 0
	lightColorSourceDefaultWhite = 1 // GAME.EXE 0044D252 supplies white for a light without a color.
	lightColorSourceExplicit     = 2 // GAME.EXE 0044B2B7 and 00484BF3 store an RGB triplet.
)

func (s *Drawable) SetLightColor(r, g, b byte) {
	s.SetLightColorRGB(noxrender.RGB{R: int(r), G: int(g), B: int(b)})
}

func (s *Drawable) SetLightColorRGB(color noxrender.RGB) {
	if s == nil {
		return
	}
	s.LightFlags = lightColorSourceExplicit
	s.LightColor = color
}

func (s *Drawable) SetLightDirection(degrees int32) int64 {
	value := drawableLightAngle(degrees)
	if s != nil {
		s.LightDir = uint16(value)
		s.LightDirectionMode = DrawableLightConeMode
	}
	return value
}

func (s *Drawable) SetLightPenumbra(degrees int32) int64 {
	value := drawableLightAngle(degrees)
	if s != nil {
		s.LightPenumbra = uint16(value)
	}
	return value
}

func drawableLightAngle(degrees int32) int64 {
	// The PE32 binary32 multiplier times 65536 is exactly 0xb60b61 / 65536.
	// The 0.5 bias and the integer boundaries are exact at x87 precision53.
	return (int64(degrees)*0xb60b61 + (1 << 15)) / (1 << 16)
}

// SetLightIntensity stores the three drawable light values written by GAME.EXE 00484D70.
func (s *Drawable) SetLightIntensity(intensity float32) {
	if s == nil {
		return
	}
	if intensity > 63 {
		intensity = 63
	}
	s.LightIntensity = intensity
	s.LightIntensityFixed16 = encodeDrawableLightIntensity_484D70(intensity)
	s.LightRadius = uint32(LightRadius_484C60(intensity))
}

func encodeDrawableLightIntensity_484D70(intensity float32) uint32 {
	fixed := float64(intensity) * 65536
	biased := float64(fixed + 0.5)
	// The multiplication is exact. For large negative values, chop the
	// addition toward zero before converting to a signed QWORD.
	if biased < 0 && biased-fixed < 0.5 {
		biased = math.Nextafter(biased, 0)
	}
	if !(biased >= -0x1p63 && biased < 0x1p63) {
		return 0 // Low DWORD of the x87 integer-indefinite value.
	}
	return uint32(int64(biased))
}

// LightRadius_484C60 computes the world-pixel radius at GAME.EXE 00484C60.
func LightRadius_484C60(intensity float32) int {
	const (
		minIntensity = 1.0
		bias         = 4.0
		divisor      = 961.0
		scale        = float64(float32(0.001))
	)
	if !(intensity > minIntensity) {
		return 0
	}
	value := float64(intensity)
	falloff := (bias+min(value, 31))/(bias+minIntensity) + 1
	radius := math.Sqrt(falloff * (value * value / (divisor * scale)))
	if !(radius < 0x1p63) {
		return 0
	}
	return int(int32(int64(radius)))
}
