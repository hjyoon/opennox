//go:build !server

package opennox

import (
	"image"
	"math"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	legacy.Nox_thing_glow_orb_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(legacy.DrawGlowOrb_4B6B80(vp, dr, false))
	}
	legacy.Nox_thing_glow_orb_move_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(legacy.DrawGlowOrb_4B6B80(vp, dr, true))
	}
}

func init() {
	// Registered C entries use the same palette selection, RNG, lifetime,
	// clipping and raster implementation as the existing native world route.
	legacy.DrawLifetimeSparkle = func(dr *client.Drawable, vp *noxrender.Viewport, bright, dim noxcolor.RGBA5551) int {
		return noxClient.drawSparkle4B6770(dr, vp, bright, dim)
	}
	legacy.Nox_thing_magic_sparkle_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		bright, dim, _ := sparkleDrawColors4B6770(legacy.Get_nox_thing_magic_sparkle_draw(), noxClient.srv.Rand.Other.Int)
		return noxClient.drawSparkle4B6770(dr, vp, bright, dim)
	}
	legacy.Nox_thing_pixie_dust_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		bright, dim, _ := sparkleDrawColors4B6770(legacy.Get_nox_thing_pixie_dust_draw(), noxClient.srv.Rand.Other.Int)
		return noxClient.drawSparkle4B6770(dr, vp, bright, dim)
	}
}

func init() {
	// The registered PixieDraw entry keeps the existing altitude, RNG,
	// tail geometry, clipping and raster implementation used by the world.
	legacy.Nox_thing_pixie_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawPixie4B6E80(dr, vp)
	}
}

func init() {
	legacy.Nox_thing_blue_rain_spark_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(legacy.DrawBlueRainSpark_4B7060(vp, dr))
	}
}

var (
	blueSparkBright4B6880   = noxcolor.RGB5551Color(0, 200, 255)
	blueSparkDim4B6880      = noxcolor.RGB5551Color(0, 0, 255)
	pixieSparkBright4B6770  = noxcolor.RGB5551Color(255, 255, 100)
	pixieSparkDim4B6770     = noxcolor.RGB5551Color(255, 200, 0)
	manaBombOrbBright4B6B80 = noxcolor.RGB5551Color(255, 255, 255)
	manaBombOrbDim4B6B80    = noxcolor.RGB5551Color(200, 200, 200)
)

func sparkleDrawColors4B6770(fn unsafe.Pointer, random func(min, max int) int) (bright, dim noxcolor.RGBA5551, ok bool) {
	switch fn {
	case legacy.Get_nox_thing_magic_sparkle_draw():
		if random(0, 10) >= 5 {
			return manaBombOrbBright4B6B80, blueSparkBright4B6880, true
		}
		return blueSparkBright4B6880, blueSparkDim4B6880, true
	case legacy.Get_nox_thing_pixie_dust_draw():
		if random(0, 10) >= 5 {
			return manaBombOrbBright4B6B80, pixieSparkBright4B6770, true
		}
		return pixieSparkBright4B6770, pixieSparkDim4B6770, true
	default:
		return 0, 0, false
	}
}

func sparkleLifetime4B6770(dr *client.Drawable, frame uint32) (remaining, duration int32, alive bool) {
	effect := dr.UnionSpark()
	duration = int32(effect.ExpireFrame - effect.StartFrame)
	remaining = int32(effect.ExpireFrame - frame)
	if remaining == duration {
		remaining--
	}
	return remaining, duration, remaining > 0 && duration > 0
}

// MagicSparkleDraw and PixieDustDraw both use sub_4B6770. The original C
// routine derives the drawable fields through PE32 byte offsets, truncating
// native 64-bit pointers before its first position read.
func (c *Client) drawSparkle4B6770(dr *client.Drawable, vp *noxrender.Viewport, bright, dim noxcolor.RGBA5551) int {
	remaining, duration, alive := sparkleLifetime4B6770(dr, c.srv.Frame())
	if !alive {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	point := vp.ToScreenPos(dr.WorldPosition).Add(image.Pt(0, -int(int16(dr.SpriteZOffset))-int(int16(dr.Elevation))))
	if point.X-10 >= vp.Screen.Min.X && point.Y-10 >= vp.Screen.Min.Y &&
		point.X+10 < vp.Screen.Max.X && point.Y+10 < vp.Screen.Max.Y {
		radius := int(int64(remaining) * int64(c.srv.Rand.Other.Int(0, 4)) / int64(duration))
		if radius != 0 {
			c.r.DrawGlow_4B6720(point, dim, 2*radius+1, radius+1)
			c.r.Data().SetColor2(bright)
			c.r.DrawPoint(point, radius, bright)
		}
	}
	return 1
}

func advancePixieZ4B6E80(dr *client.Drawable, roll int) {
	z := int16(dr.Elevation)
	if roll < 50 {
		if z > 0 {
			z--
		}
	} else if z < 35 {
		z++
	}
	dr.Elevation = uint16(z)
}

func pixieDrawPoints4B6E80(dr *client.Drawable, vp *noxrender.Viewport) (point, tail image.Point) {
	z := int(int16(dr.Elevation))
	point = vp.ToScreenPos(dr.WorldPosition).Add(image.Pt(0, -int(int16(dr.SpriteZOffset))-z))
	previous := image.Pt(int(int32(dr.PreviousPositionX)), int(int32(dr.PreviousPositionY)))
	tail = vp.ToScreenPos(previous).Add(image.Pt(0, -z))
	dx, dy := point.X-tail.X, point.Y-tail.Y
	distanceSquared := int64(dx)*int64(dx) + int64(dy)*int64(dy)
	if distanceSquared > 400 {
		distance := int(math.Sqrt(float64(distanceSquared)))
		tail = image.Pt(point.X-20*dx/distance, point.Y-20*dy/distance)
	}
	return point, tail
}

// PixieDraw used an int copy of the drawable pointer before reading its
// position, altitude, and previous position. Keep those reads native-width.
func (c *Client) drawPixie4B6E80(dr *client.Drawable, vp *noxrender.Viewport) int {
	advancePixieZ4B6E80(dr, c.srv.Rand.Other.Int(0, 100))
	point, tail := pixieDrawPoints4B6E80(dr, vp)
	if point.X-10 >= vp.Screen.Min.X && point.Y-10 >= vp.Screen.Min.Y &&
		point.X+10 < vp.Screen.Max.X && point.Y+10 < vp.Screen.Max.Y {
		c.r.DrawGlow_4B6720(point, pixieSparkDim4B6770, 10, 4)
		c.r.Data().SetColor2(pixieSparkBright4B6770)
		c.r.DrawLine(point, tail, pixieSparkBright4B6770)
	}
	return 1
}
