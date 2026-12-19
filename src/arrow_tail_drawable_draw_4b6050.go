//go:build !server

package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	// Registered C entries use the same native lifetime, palette, alpha,
	// geometry, clipping and raster implementation as world dispatch.
	legacy.Nox_thing_arrow_tail_link_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawArrowTail4B6050(dr, vp, false)
	}
	legacy.Nox_thing_weak_arrow_tail_link_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawArrowTail4B6050(dr, vp, true)
	}
}

type arrowTailDrawKind4B6050 uint8

const (
	arrowTailDrawUnknown4B6050 arrowTailDrawKind4B6050 = iota
	arrowTailDrawStrong4B6050
	arrowTailDrawWeak4B6120
)

func arrowTailDrawKindFor4B6050(fn unsafe.Pointer) arrowTailDrawKind4B6050 {
	switch fn {
	case legacy.Get_nox_thing_arrow_tail_link_draw():
		return arrowTailDrawStrong4B6050
	case legacy.Get_nox_thing_weak_arrow_tail_link_draw():
		return arrowTailDrawWeak4B6120
	default:
		return arrowTailDrawUnknown4B6050
	}
}

func (c *Client) callArrowTailDraw4B6050(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	switch arrowTailDrawKindFor4B6050(dr.DrawFuncPtr) {
	case arrowTailDrawStrong4B6050:
		return c.drawArrowTail4B6050(dr, vp, false), true
	case arrowTailDrawWeak4B6120:
		return c.drawArrowTail4B6050(dr, vp, true), true
	default:
		return 0, false
	}
}

// Arrow tails use one third of the tick rate and draw four pixels above the
// signed sprite height at GAME.EXE 004B60E5 and 004B61B5.
func (c *Client) drawArrowTail4B6050(dr *client.Drawable, vp *noxrender.Viewport, weak bool) int {
	state := projectileTailState_4B5E10(dr, vp, c.srv.Frame(), c.srv.TickRate()/3, 4, false)
	if state.remaining == 0 {
		return 1
	}
	colorBase := legacy.ArrowTailGradientOffset_714E88
	if weak {
		colorBase = legacy.WeakArrowTailGradientOffset_714F88
	}
	color := memmap.Uint32(0x5D4594, colorBase+uintptr(4*state.paletteIndex))
	c.drawProjectileTailSegment_4B5EDD(state, color)
	return 1
}
