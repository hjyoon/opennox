//go:build !server

package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	legacy.Nox_thing_arrow_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawArrowWithTail4B7920(dr, vp, false)
	}
	legacy.Nox_thing_weak_arrow_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawArrowWithTail4B7920(dr, vp, true)
	}
}

type arrowDrawKind4B7920 uint8

const (
	arrowDrawUnknown4B7920 arrowDrawKind4B7920 = iota
	arrowDrawStrong4B7920
	arrowDrawWeak4B79D0
)

func arrowDrawKindFor4B7920(fn unsafe.Pointer) arrowDrawKind4B7920 {
	switch fn {
	case legacy.Get_nox_thing_arrow_draw():
		return arrowDrawStrong4B7920
	case legacy.Get_nox_thing_weak_arrow_draw():
		return arrowDrawWeak4B79D0
	default:
		return arrowDrawUnknown4B7920
	}
}

type arrowDrawHooks4B7920 struct {
	projectileTrailRuntime
	slaveDraw func(*noxrender.Viewport, *client.Drawable) int
}

// drawArrow4B7920 resolves the tail type before testing the movement from
// drawable +0x144/+0x148, then draws the arrow image through SlaveDraw.
func drawArrow4B7920(dr *client.Drawable, vp *noxrender.Viewport, tailType string, cache *int, hooks arrowDrawHooks4B7920) int {
	typeID := cachedProjectileType(cache, tailType, hooks.typeID)
	if projectileTrailNeedsSegment_4B7959(dr.Pos(), dr.EffectReferenceX, dr.EffectReferenceY) {
		hooks.spawnProjectileTrail_4B7970(dr, &dr.EffectReferenceX, &dr.EffectReferenceY, typeID, 3)
	}
	return hooks.slaveDraw(vp, dr)
}

func (c *Client) callArrowDraw4B7920(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	kind := arrowDrawKindFor4B7920(dr.DrawFuncPtr)
	if kind == arrowDrawUnknown4B7920 {
		return 0, false
	}
	return c.drawArrowWithTail4B7920(dr, vp, kind == arrowDrawWeak4B79D0), true
}

func (c *Client) drawArrowWithTail4B7920(dr *client.Drawable, vp *noxrender.Viewport, weak bool) int {
	hooks := arrowDrawHooks4B7920{
		projectileTrailRuntime: c.projectileTrailRuntime(),
		slaveDraw:              legacy.Nox_thing_slave_draw,
	}
	if weak {
		return drawArrow4B7920(dr, vp, "WeakArrowTailLink", &c.projectileTrailTypes.weakArrow_715150, hooks)
	}
	return drawArrow4B7920(dr, vp, "ArrowTailLink", &c.projectileTrailTypes.arrow_71514C, hooks)
}
