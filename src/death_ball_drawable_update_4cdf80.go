package opennox

import (
	"image"
	"sync"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

var (
	drawableUpdateCallbacksOnce49BD70 sync.Once
	drawableUpdateCallbacks49BD70     map[unsafe.Pointer]struct{}
)

// isDrawableUpdateCallback49BD70 identifies callbacks whose ABI is
// client-update, not draw. Calling one through Drawable.DrawFuncPtr passes the
// viewport as its first argument and corrupts the drawable pointer on 64-bit
// hosts. Keep this list in sync with the native update dispatchers below.
func isDrawableUpdateCallback49BD70(fn unsafe.Pointer) bool {
	if fn == nil {
		return false
	}
	drawableUpdateCallbacksOnce49BD70.Do(func() {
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
		drawableUpdateCallbacks49BD70 = make(map[unsafe.Pointer]struct{}, len(callbacks))
		for _, callback := range callbacks {
			if callback != nil {
				drawableUpdateCallbacks49BD70[callback] = struct{}{}
			}
		}
	})
	_, ok := drawableUpdateCallbacks49BD70[fn]
	return ok
}

// updateDeathBallSparks4CDF80 uses the current source position for each spawn
// and reads it again for the fixed-point position after allocation.
func updateDeathBallSparks4CDF80(dr *client.Drawable, count int, typeID *int, runtime projectileSparkRuntime) int {
	cachedProjectileType(typeID, "DeathBallSpark", runtime.typeID)
	for range count {
		pos := dr.Pos()
		spark := runtime.spawn(*typeID, image.Pt(int(int32(pos.X)), int(int32(pos.Y))))
		if spark == nil {
			continue
		}
		effect := spark.UnionSpark()
		pos = dr.Pos()
		effect.PositionXFixed12 = uint32(pos.X) << 12
		effect.PositionYFixed12 = uint32(pos.Y) << 12
		spark.AngleOrIdleState = byte(runtime.random(0, 255))
		effect.Speed = uint32(runtime.random(1000, 3000))
		runtime.setProjectileSparkLifetime_4CDB0A(effect, 10, 40)
		spark.Elevation = 22
		spark.VerticalSpeed = int8(runtime.random(0, 4))
		runtime.activate(spark)
	}
	return 1
}

func (c *Client) updateDeathBallSparks4CDF80(dr *client.Drawable, count int) int {
	return updateDeathBallSparks4CDF80(dr, count, &c.projectileTrailTypes.deathBallSpark_7482D4, c.projectileSparkRuntime())
}

// updateDeathBallCharge4CE0C0 fixes the destination at the start of a charge
// update and projects each spawn around the current world position.
func updateDeathBallCharge4CE0C0(dr *client.Drawable, typeID *int, runtime projectileSparkRuntime) int {
	cachedProjectileType(typeID, "CharmOrb", runtime.typeID)
	origin := dr.Pos()
	route := [4]uint16{uint16(origin.X), uint16(origin.Y)}
	orbRuntime := legacy.TravelingOrbRuntime{
		Spawn:    runtime.spawn,
		Radius:   func() byte { return byte(runtime.random(3, 10)) },
		Activate: runtime.activate,
	}
	for range 10 {
		angle := uint8(runtime.random(0, 255))
		radius := runtime.random(2, 8)
		direction := sincosTable16[angle]
		pos := dr.Pos()
		route[2] = uint16(pos.X + radius*direction.X)
		route[3] = uint16(pos.Y + radius*direction.Y)
		if runtime.random(0, 100) < 50 {
			travelSpeed := byte(runtime.random(6, 10))
			dy := int32(runtime.random(-20, 20))
			dx := int32(runtime.random(-20, 20))
			legacy.SpawnTravelingOrb_499490(*typeID, &route, dx, dy, travelSpeed, 0, orbRuntime)
		}
	}
	return 1
}

func (c *Client) updateDeathBallCharge4CE0C0(dr *client.Drawable) int {
	return updateDeathBallCharge4CE0C0(dr, &c.projectileTrailTypes.deathBallOrb_7482D8, c.projectileSparkRuntime())
}

func (c *Client) updateLinearOrb4CA650(dr *client.Drawable) int {
	next, done := linearOrbStep4CA650(dr)
	if done {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	c.SetDrawablePosition_49AA90(dr, next.X, next.Y)
	return 1
}

func (c *Client) callDrawableUpdate49BD70(vp *noxrender.Viewport, dr *client.Drawable) int {
	switch fn := dr.ClientUpdateFuncPtr; fn {
	case nil:
		return 1
	case legacy.Get_nox_xxx_updDrawDBall_4CDF80():
		return c.updateDeathBallSparks4CDF80(dr, 3)
	case legacy.DeathBallFragmentUpdateCallback_4CE0A0():
		return c.updateDeathBallSparks4CDF80(dr, 1)
	case legacy.Get_nox_xxx_updDrawDBallCharge_4CE0C0():
		return c.updateDeathBallCharge4CE0C0(dr)
	case legacy.Get_nox_xxx_updDrawMagic_4CDD80():
		return c.updateMagicDrawable4CDD80(dr)
	case legacy.Get_nox_xxx_updDrawVortexSource_4CC950():
		return c.updateVortexSourceDrawable4CC950(dr)
	case legacy.MeteorUpdateCallback_4CCD00():
		return c.updateMeteorDrawable4CCD00(dr)
	case legacy.Get_nox_xxx_updDrawFist_4CCDB0():
		return c.updateFistDrawable4CCDB0(dr)
	case legacy.Get_nox_xxx_updDrawColorlight_4CE390():
		return c.updateColorLightDrawable4CE390(vp, dr)
	case legacy.Get_nox_xxx_updDrawUndeadKiller_4CCCF0(), legacy.Get_nox_xxx_updDrawMonsterGen_4BC920():
		return 1
	case legacy.Get_nox_xxx_updDrawCloud_4CE1D0():
		return c.updateCloudDrawable4CE1D0(dr, 75)
	case legacy.ShortCloudUpdateCallback_4CE360():
		return c.updateCloudDrawable4CE1D0(dr, 35)
	case legacy.LinearOrbUpdateCallback_4CA650():
		return c.updateLinearOrb4CA650(dr)
	case legacy.CharmRayUpdateCallback_4CD400():
		return c.updateCharmRay4CD400(vp, dr)
	case legacy.FireballUpdateCallback_4CCE70():
		return c.updateFireballDrawable4CCE70(dr, 5)
	case legacy.StrongFireballUpdateCallback_4CD090():
		return c.updateFireballDrawable4CCE70(dr, 4)
	case legacy.MediumFireballUpdateCallback_4CD0C0():
		return c.updateFireballDrawable4CCE70(dr, 3)
	case legacy.WeakFireballUpdateCallback_4CD0F0():
		return c.updateFireballDrawable4CCE70(dr, 2)
	case legacy.SmallFireballUpdateCallback_4CD120():
		return c.updateFireballDrawable4CCE70(dr, 1)
	case legacy.HealRayUpdateCallback_4CD450():
		return c.updateHealRay4CD450(vp, dr)
	case legacy.DrainManaRayUpdateCallback_4CD690():
		return c.updateDrainManaRay4CD690(vp, dr)
	case legacy.Get_nox_xxx_updDrawManabombCharge_4CCAC0():
		return c.updateManaBombCharge4CCAC0(dr)
	case legacy.Get_nox_xxx_updDrawTeleportWake_4CD8D0():
		return c.updateTeleportWakeDrawable4CD8D0(dr)
	case legacy.Get_nox_xxx_updDrawSparkleTrail_4CDBF0():
		return c.updateSparkleTrailDrawable4CDBF0(dr)
	case legacy.Get_nox_xxx_updDrawMagicMissile_4CD9E0():
		return c.updateMagicMissileDrawable4CD9E0(dr)
	case legacy.ManaBombOrbUpdateCallback_4CA720():
		return c.updateManaBombOrb4CA720(dr)
	default:
		// All callbacks accepted by the thing parser, plus the dynamically
		// assigned mana-bomb callback, are dispatched above. Do not call an
		// unknown legacy callback: many of them still pass newly allocated
		// drawable pointers through PE32-sized ints and crash on 64-bit hosts.
		return 1
	}
}

func (c *Client) callDrawableSecondaryUpdate49BD70(vp *noxrender.Viewport, dr *client.Drawable) {
	switch fn := dr.SecondaryClientUpdateFuncPtr; fn {
	case nil:
		return
	case legacy.CloudParticleRiseCallback_4CE340():
		updateCloudParticleRise4CE340(dr)
	case legacy.Get_nox_xxx_sprite_4CA540():
		c.updateClientPredictLinear4CA540(vp, dr)
	default:
		// Unknown legacy callbacks cannot be called safely on a native-width
		// build.
		return
	}
}
