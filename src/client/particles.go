package client

import (
	"image"
	"image/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

// tiltedProtectionOrbitRadius_474C44 is the original binary32 value 0x3F350481.
const tiltedProtectionOrbitRadius_474C44 float32 = 0.70709997

// drawProtectParticle_474DD0 draws a protection particle and its tail.
// GAME.EXE PE32 file offset 0x074DD0.
func (c *Client) drawProtectParticle_474DD0(viewport *noxrender.Viewport, particleWorld, tailWorld image.Point, glowColor, tailColor color.Color) {
	particleScreen := viewport.ToScreenPos(particleWorld)
	tailScreen := viewport.ToScreenPos(tailWorld)

	c.r.DrawGlow_4B6720(particleScreen, glowColor, 10, 12)
	c.r.DrawPoint(particleScreen, 3, tailColor)
	c.r.DrawLine(particleScreen, tailScreen, tailColor)
}

func (c *Client) DrawProtectEffectDefault(viewport *noxrender.Viewport, center image.Point, drawable *Drawable, phase, effect int, glowColor, tailColor color.Color, back bool) {
	opts := ProtectEffect{
		Cnt:       2,
		Height:    20,
		Speed:     10,
		Phase:     phase,
		Radius:    1.0,
		TailLeng:  6,
		GlowColor: glowColor,
		TailColor: tailColor,
	}
	switch effect {
	case 1:
		opts.Radius = tiltedProtectionOrbitRadius_474C44
		opts.Angle = +35
	case 2:
		opts.Radius = tiltedProtectionOrbitRadius_474C44
		opts.Angle = -35
	}
	c.drawProtectionOrbit_474BE0(viewport, center, drawable, opts, back)
}

type ProtectEffect struct {
	Cnt       int
	Height    int
	Speed     int
	Radius    float32
	Angle     int
	Phase     int
	TailLeng  int
	GlowColor color.Color
	TailColor color.Color
}

// protectionOrbitWorldPoint_474C58 adds the center before the binary32 store
// and signed X87 truncation. GAME.EXE PE32 file offset 0x074C58.
func protectionOrbitWorldPoint_474C58(center image.Point, angle uint8, radius float32) image.Point {
	direction := protectionOrbitDirections_5B5E58[angle]
	x := legacycrt.Add53TowardZero(float64(int32(center.X)), float64(2*direction.X)*float64(radius))
	y := legacycrt.Add53TowardZero(float64(int32(center.Y)), float64(2*direction.Y)*float64(radius))
	return image.Pt(
		int(server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(x))),
		int(server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(y))),
	)
}

// protectionOrbitSegment_474D04 selects the pass using the world Y coordinate
// before applying the inclination and elevation. GAME.EXE PE32 file offset 0x074D04.
func protectionOrbitSegment_474D04(center image.Point, elevation int, angle uint8, opts ProtectEffect, back bool) (particle, tail image.Point, visible bool) {
	particle = protectionOrbitWorldPoint_474C58(center, angle, opts.Radius)
	if (int32(particle.Y) < int32(center.Y)) != back {
		return image.Point{}, image.Point{}, false
	}
	tail = protectionOrbitWorldPoint_474C58(center, angle-uint8(opts.TailLeng), opts.Radius)
	verticalOffset := int32(opts.Angle) * (int32(center.X) - int32(particle.X)) / int32(2*protectionOrbitDirections_5B5E58[0].X)
	verticalOffset -= int32(opts.Height + elevation)
	particle.Y = int(int32(particle.Y) + verticalOffset)
	tail.Y = int(int32(tail.Y) + verticalOffset)
	return particle, tail, true
}

// drawProtectionOrbit_474BE0 advances the protection orbit using the scene
// frame and the drawable net code. GAME.EXE PE32 file offset 0x074BE0.
func (c *Client) drawProtectionOrbit_474BE0(viewport *noxrender.Viewport, center image.Point, drawable *Drawable, opts ProtectEffect, back bool) {
	tick := uint8(c.r.Frame() + drawable.RawNetCode())
	orbitAngle := uint8(opts.Phase + opts.Speed*int(tick))
	for particleIndex := 0; particleIndex < opts.Cnt; particleIndex++ {
		angle := orbitAngle + uint8((256/opts.Cnt)*particleIndex)
		particle, tail, visible := protectionOrbitSegment_474D04(center, drawable.Z(), angle, opts, back)
		if visible {
			c.drawProtectParticle_474DD0(viewport, particle, tail, opts.GlowColor, opts.TailColor)
		}
	}
}

// protectionOrbitDirections_5B5E58 holds the original 256 direction pairs
// at radius 16. GAME.EXE PE32 file offset 0x1B5E58.
var protectionOrbitDirections_5B5E58 = [...]image.Point{
	{16, 0}, {16, 0}, {16, 1}, {16, 1}, {16, 2}, {16, 2}, {16, 2}, {16, 3},
	{16, 3}, {16, 4}, {16, 4}, {15, 4}, {15, 5}, {15, 5}, {15, 5}, {15, 6},
	{15, 6}, {15, 6}, {14, 7}, {14, 7}, {14, 8}, {14, 8}, {14, 8}, {14, 9},
	{13, 9}, {13, 9}, {13, 10}, {13, 10}, {12, 10}, {12, 10}, {12, 11}, {12, 11},
	{11, 11}, {11, 12}, {11, 12}, {10, 12}, {10, 12}, {10, 13}, {10, 13}, {9, 13},
	{9, 13}, {9, 14}, {8, 14}, {8, 14}, {8, 14}, {7, 14}, {7, 14}, {6, 15},
	{6, 15}, {6, 15}, {5, 15}, {5, 15}, {5, 15}, {4, 15}, {4, 16}, {4, 16},
	{3, 16}, {3, 16}, {2, 16}, {2, 16}, {2, 16}, {1, 16}, {1, 16}, {0, 16},
	{0, 16}, {0, 16}, {0, 16}, {0, 16}, {-1, 16}, {-1, 16}, {-1, 16}, {-2, 16},
	{-2, 16}, {-3, 16}, {-3, 16}, {-3, 15}, {-4, 15}, {-4, 15}, {-4, 15}, {-5, 15},
	{-5, 15}, {-5, 15}, {-6, 14}, {-6, 14}, {-7, 14}, {-7, 14}, {-7, 14}, {-8, 14},
	{-8, 13}, {-8, 13}, {-9, 13}, {-9, 13}, {-9, 12}, {-9, 12}, {-10, 12}, {-10, 12},
	{-10, 11}, {-11, 11}, {-11, 11}, {-11, 10}, {-11, 10}, {-12, 10}, {-12, 10}, {-12, 9},
	{-12, 9}, {-13, 9}, {-13, 8}, {-13, 8}, {-13, 8}, {-13, 7}, {-13, 7}, {-14, 6},
	{-14, 6}, {-14, 6}, {-14, 5}, {-14, 5}, {-14, 5}, {-14, 4}, {-15, 4}, {-15, 4},
	{-15, 3}, {-15, 3}, {-15, 2}, {-15, 2}, {-15, 2}, {-15, 1}, {-15, 1}, {-15, 0},
	{-15, 0}, {-15, 0}, {-15, 0}, {-15, 0}, {-15, -1}, {-15, -1}, {-15, -1}, {-15, -2},
	{-15, -2}, {-15, -3}, {-15, -3}, {-14, -3}, {-14, -4}, {-14, -4}, {-14, -4}, {-14, -5},
	{-14, -5}, {-14, -5}, {-13, -6}, {-13, -6}, {-13, -7}, {-13, -7}, {-13, -7}, {-13, -8},
	{-12, -8}, {-12, -8}, {-12, -9}, {-12, -9}, {-11, -9}, {-11, -9}, {-11, -10}, {-11, -10},
	{-10, -10}, {-10, -11}, {-10, -11}, {-9, -11}, {-9, -11}, {-9, -12}, {-9, -12}, {-8, -12},
	{-8, -12}, {-8, -13}, {-7, -13}, {-7, -13}, {-7, -13}, {-6, -13}, {-6, -13}, {-5, -14},
	{-5, -14}, {-5, -14}, {-4, -14}, {-4, -14}, {-4, -14}, {-3, -14}, {-3, -15}, {-3, -15},
	{-2, -15}, {-2, -15}, {-1, -15}, {-1, -15}, {-1, -15}, {0, -15}, {0, -15}, {0, -15},
	{0, -15}, {0, -15}, {1, -15}, {1, -15}, {2, -15}, {2, -15}, {2, -15}, {3, -15},
	{3, -15}, {4, -15}, {4, -15}, {4, -14}, {5, -14}, {5, -14}, {5, -14}, {6, -14},
	{6, -14}, {6, -14}, {7, -13}, {7, -13}, {8, -13}, {8, -13}, {8, -13}, {9, -13},
	{9, -12}, {9, -12}, {10, -12}, {10, -12}, {10, -11}, {10, -11}, {11, -11}, {11, -11},
	{11, -10}, {12, -10}, {12, -10}, {12, -9}, {12, -9}, {13, -9}, {13, -9}, {13, -8},
	{13, -8}, {14, -8}, {14, -7}, {14, -7}, {14, -7}, {14, -6}, {14, -6}, {15, -5},
	{15, -5}, {15, -5}, {15, -4}, {15, -4}, {15, -4}, {15, -3}, {16, -3}, {16, -3},
	{16, -2}, {16, -2}, {16, -1}, {16, -1}, {16, -1}, {16, 0}, {16, 0}, {16, 0},
}
