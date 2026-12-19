//go:build !server

package opennox

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	// Direct registered callbacks share the world's native light, RNG and
	// raster implementation rather than entering the decoded PE32 C bodies.
	legacy.Nox_thing_magic_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawMagicOrb4B98A0(dr, vp, false)
	}
	legacy.Nox_thing_magic_missle_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawMagicOrb4B98A0(dr, vp, true)
	}
	legacy.Nox_thing_magic_missle_tail_link_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawMagicTail4B5E10(dr, vp, true)
	}
	legacy.Nox_thing_magic_tail_link_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawMagicTail4B5E10(dr, vp, false)
	}
}

var (
	magicDrawLight4B98A0        = noxrender.RGB{R: 200, G: 200, B: 255}
	magicMissileLight4B99F0     = noxrender.RGB{R: 255, G: 180, B: 50}
	magicTailLight4B5E10        = noxrender.RGB{R: 128, G: 128, B: 255}
	magicMissileTailLight4B5F30 = noxrender.RGB{R: 255, G: 128, B: 50}
)

type magicOrbPalette struct {
	initialized uint32 // GAME.EXE 007151A0.
	magic       uint32 // GAME.EXE 007151A4.
	missile     uint32 // GAME.EXE 007151A8.
}

type magicDrawableDrawKind4B98A0 uint8

const (
	magicDrawableDrawUnknown4B98A0 magicDrawableDrawKind4B98A0 = iota
	magicDrawableDrawOrb4B98A0
	magicDrawableDrawMissile4B99F0
	magicDrawableDrawTail4B5E10
	magicDrawableDrawMissileTail4B5F30
)

func magicDrawableDrawKindFor4B98A0(fn unsafe.Pointer) magicDrawableDrawKind4B98A0 {
	switch fn {
	case legacy.Get_nox_thing_magic_draw():
		return magicDrawableDrawOrb4B98A0
	case legacy.Get_nox_thing_magic_missle_draw():
		return magicDrawableDrawMissile4B99F0
	case legacy.Get_nox_thing_magic_tail_link_draw():
		return magicDrawableDrawTail4B5E10
	case legacy.Get_nox_thing_magic_missle_tail_link_draw():
		return magicDrawableDrawMissileTail4B5F30
	default:
		return magicDrawableDrawUnknown4B98A0
	}
}

func (c *Client) callMagicDrawableDraw4B98A0(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	switch magicDrawableDrawKindFor4B98A0(dr.DrawFuncPtr) {
	case magicDrawableDrawOrb4B98A0:
		return c.drawMagicOrb4B98A0(dr, vp, false), true
	case magicDrawableDrawMissile4B99F0:
		return c.drawMagicOrb4B98A0(dr, vp, true), true
	case magicDrawableDrawTail4B5E10:
		return c.drawMagicTail4B5E10(dr, vp, false), true
	case magicDrawableDrawMissileTail4B5F30:
		return c.drawMagicTail4B5E10(dr, vp, true), true
	default:
		return 0, false
	}
}

func magicDrawPoint4B98A0(dr *client.Drawable, vp *noxrender.Viewport) image.Point {
	height := int32(dr.Z()) + int32(int16(dr.SpriteZOffset))
	return projectileScreenPoint_4B5E34(vp, dr.Pos(), height)
}

// MagicDraw and MagicMissileDraw initialize the shared glow palette before
// testing the viewport and read the display's white word after the glow.
func (c *Client) drawMagicOrb4B98A0(dr *client.Drawable, vp *noxrender.Viewport, missile bool) int {
	const paletteOffset_7151A0 = 0x7151A0 - 0x5D4594
	palette := memmap.PtrT[magicOrbPalette](0x5D4594, paletteOffset_7151A0)
	if palette.initialized == 0 {
		palette.magic = noxcolor.RGB5551Color(0, 200, 255).Color32()
		palette.missile = noxcolor.RGB5551Color(255, 255, 50).Color32()
		palette.initialized = 1
	}
	point := magicDrawPoint4B98A0(dr, vp)
	x, y := int32(point.X), int32(point.Y)
	if x-10 < int32(vp.Screen.Min.X) || y-10 < int32(vp.Screen.Min.Y) ||
		x+10 >= int32(vp.Screen.Max.X) || y+10 >= int32(vp.Screen.Max.Y) {
		return 1
	}
	radius := c.srv.Rand.Other.Int(1, 4)
	glow, light := palette.magic, magicDrawLight4B98A0
	if missile {
		glow, light = palette.missile, magicMissileLight4B99F0
	}
	c.r.DrawGlow_4B6720(point, noxcolor.RGBA5551(glow), 2*radius+1, radius/2+3)
	white := legacy.Get_nox_color_white_2523948()
	c.r.Data().SetColor2Packed(white)
	half := int32(radius / 2)
	c.r.DrawRectFilledOpaquePacked(int(x-half), int(y-half), radius, radius, white)
	dr.SetLightColorRGB(light)
	dr.SetLightIntensity(magicDrawSpill32_4B98A0(c.srv.RandomFloat416090(0, 100)))
	return 1
}

// Magic tails set their light before painting the palette color at GAME.EXE
// 004B5EDD and 004B5FF9.
func (c *Client) drawMagicTail4B5E10(dr *client.Drawable, vp *noxrender.Viewport, missile bool) int {
	frame := c.srv.Frame()
	span := c.srv.TickRate()
	colorBase := legacy.MagicTailGradientOffset_714C88
	light := magicTailLight4B5E10
	if missile {
		span /= 3
		colorBase = legacy.MagicMissileTailGradientOffset_714D88
		light = magicMissileTailLight4B5F30
	}
	state := projectileTailState_4B5E10(dr, vp, frame, span, 0, !missile)
	if state.remaining == 0 {
		return 1
	}
	color := memmap.Uint32(0x5D4594, colorBase+uintptr(4*state.paletteIndex))
	dr.SetLightColorRGB(light)
	if !missile {
		span = c.srv.TickRate() // GAME.EXE 004B5EB5 reads it again for light intensity.
	}
	intensity := magicDrawSpill32_4B98A0(float64(state.remaining) * 20 / float64(int32(span)))
	dr.SetLightIntensity(intensity)
	c.drawProjectileTailSegment_4B5EDD(state, color)
	return 1
}
