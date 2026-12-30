//go:build !server

package opennox

import (
	"sync"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

// dispatchDrawableDraw serves the world, pre-wall, overlay and summon draw sites.
// They call the drawable's DRAW slot at PE32 00475D55, 00475F58, 0047601D and 004B7EC4.
func (c *Client) dispatchDrawableDraw(dr *client.Drawable, vp *noxrender.Viewport) int {
	if dr == nil {
		return 0
	}
	typ := c.Things.TypeByInd(int(dr.TypeIDVal))
	// An intentionally empty draw slot is considered handled.
	repairDrawableDrawCallback(dr, typ, client.ThingDrawDefault)
	if dr.DrawFuncPtr == nil {
		return 1
	}
	if result, ok := c.callIndicatorDraw4B9790(dr, vp); ok {
		return result
	}
	if result, ok := c.callBubbleVortexDraw4B7540(dr, vp); ok {
		return result
	}
	if result, ok := c.callSimpleProjectileDraw4B9D70(dr, vp); ok {
		return result
	}
	if result, ok := c.callBoulderDraw4B9B50(dr, vp); ok {
		return result
	}
	if result, ok := c.callMonsterGeneratorDraw4BC750(dr, vp); ok {
		return result
	}
	if result, ok := c.callUndeadKillerDraw4B7A80(dr, vp); ok {
		return result
	}
	if result, ok := c.callSummonEffectDraw4B7D00(dr, vp); ok {
		return result
	}
	if result, ok := c.callSphericalShieldDraw4B8020(dr, vp); ok {
		return result
	}
	if result, ok := c.callArrowDraw4B7920(dr, vp); ok {
		return result
	}
	if result, ok := c.callArrowTailDraw4B6050(dr, vp); ok {
		return result
	}
	if result, ok := c.callMagicDrawableDraw4B98A0(dr, vp); ok {
		return result
	}
	if result, ok := c.callRainDrawableDraw4B7310(dr, vp); ok {
		return result
	}
	if dr.DrawFuncPtr == legacy.Get_nox_thing_pixie_draw() {
		return c.drawPixie4B6E80(dr, vp)
	}
	if bright, dim, ok := sparkleDrawColors4B6770(dr.DrawFuncPtr, c.srv.Rand.Other.Int); ok {
		return c.drawSparkle4B6770(dr, vp, bright, dim)
	}
	// Revalidate immediately before the indirect call so the generic fallback
	// never dispatches a pointer outside the registered DRAW callback set.
	repairDrawableDrawCallback(dr, typ, client.ThingDrawDefault)
	if dr.DrawFuncPtr == nil {
		return 1
	}
	return legacy.CallDrawFunc(dr, vp)
}

// repairDrawableDrawCallback restores a corrupt draw slot from the object type.
// A valid nil slot leaves update-only objects invisible. If the type is missing
// or has an invalid draw callback, use the default drawer when it is callable.
func repairDrawableDrawCallback(dr *client.Drawable, typ *client.ObjectType, fallback unsafe.Pointer) {
	if dr == nil || drawableDrawCallbackValid(dr.DrawFuncPtr, dr.ClientUpdateFuncPtr, fallback) {
		return
	}
	callback := fallback
	if typ != nil {
		callback = typ.DrawFunc
	}
	if !drawableDrawCallbackValid(callback, dr.ClientUpdateFuncPtr, fallback) {
		callback = fallback
		if !drawableDrawCallbackValid(callback, dr.ClientUpdateFuncPtr, fallback) {
			callback = nil
		}
	}
	dr.DrawFuncPtr = callback
}

func drawableDrawCallbackValid(callback, update, fallback unsafe.Pointer) bool {
	if callback == nil {
		return true
	}
	if callback == update || isDrawableUpdateCallback(callback) {
		return false
	}
	return callback == fallback || client.IsRegisteredDrawFunc(callback)
}

var (
	drawableUpdateCallbacksOnce sync.Once
	drawableUpdateCallbacks     map[unsafe.Pointer]struct{}
)

// isDrawableUpdateCallback recognizes the callback tokens used by the primary
// and secondary drawable updates. They require the update calling convention.
func isDrawableUpdateCallback(fn unsafe.Pointer) bool {
	if fn == nil {
		return false
	}
	drawableUpdateCallbacksOnce.Do(func() {
		callbacks := []unsafe.Pointer{
			legacy.Get_nox_xxx_updDrawDBall_4CDF80(),
			legacy.DeathBallFragmentUpdateCallback_4CE0A0(),
			legacy.Get_nox_xxx_updDrawDBallCharge_4CE0C0(),
			legacy.Get_nox_xxx_updDrawMagic_4CDD80(),
			legacy.Get_nox_xxx_updDrawVortexSource_4CC950(),
			legacy.MeteorUpdateCallback_4CCD00(),
			legacy.Get_nox_xxx_updDrawFist_4CCDB0(),
			legacy.Get_nox_xxx_updDrawColorlight_4CE390(),
			legacy.Get_nox_xxx_updDrawUndeadKiller_4CCCF0(),
			legacy.Get_nox_xxx_updDrawMonsterGen_4BC920(),
			legacy.Get_nox_xxx_updDrawCloud_4CE1D0(),
			legacy.ShortCloudUpdateCallback_4CE360(),
			legacy.LinearOrbUpdateCallback_4CA650(),
			legacy.CharmRayUpdateCallback_4CD400(),
			legacy.FireballUpdateCallback_4CCE70(),
			legacy.StrongFireballUpdateCallback_4CD090(),
			legacy.MediumFireballUpdateCallback_4CD0C0(),
			legacy.WeakFireballUpdateCallback_4CD0F0(),
			legacy.SmallFireballUpdateCallback_4CD120(),
			legacy.HealRayUpdateCallback_4CD450(),
			legacy.DrainManaRayUpdateCallback_4CD690(),
			legacy.Get_nox_xxx_updDrawManabombCharge_4CCAC0(),
			legacy.Get_nox_xxx_updDrawTeleportWake_4CD8D0(),
			legacy.Get_nox_xxx_updDrawSparkleTrail_4CDBF0(),
			legacy.Get_nox_xxx_updDrawMagicMissile_4CD9E0(),
			legacy.ManaBombOrbUpdateCallback_4CA720(),
			legacy.CloudParticleRiseCallback_4CE340(),
			legacy.Get_nox_xxx_sprite_4CA540(),
		}
		drawableUpdateCallbacks = make(map[unsafe.Pointer]struct{}, len(callbacks))
		for _, callback := range callbacks {
			if callback != nil {
				drawableUpdateCallbacks[callback] = struct{}{}
			}
		}
	})
	_, ok := drawableUpdateCallbacks[fn]
	return ok
}
