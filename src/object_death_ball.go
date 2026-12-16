package opennox

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE VA 0x53D080, PE32 file offset 0x13D080.
func updateDeathBall_53D080(obj *server.Object) {
	sobj := asObjectS(obj)
	s := sobj.getServer()
	// 0053D0F5 and 0053D154 compare the wrapped frame difference as signed.
	elapsed := int32(s.Frame() - obj.LifetimeStartFrame)
	if s.Frame()%(s.TickRate()/3) != 0 {
		found := false
		cancelRange := s.Balance.Float32("DeathBallCancelRange")
		s.Map.EachMissileInCircle(obj.WorldPosition, cancelRange, func(it *server.Object) bool {
			if it == obj {
				return true
			}
			if int(it.TypeInd) != s.Types.DeathBallID() {
				return true
			}
			if !s.MapTraceVision(obj, it) {
				return true
			}
			found = true
			if !it.Flags().Has(object.FlagDestroyed) {
				s.SendGreenBoltFX_523790(obj.WorldPosition.Point(), it.WorldPosition.Point(), 10)
				legacy.Nox_xxx_sMakeScorch_537AF0(it.WorldPosition, 1)
				asObjectS(it).Delete()
			}
			return true
		})
		if found {
			legacy.Nox_xxx_sMakeScorch_537AF0(obj.WorldPosition, 1)
			sobj.Delete()
		}
	}
	if elapsed > 10 {
		outerRadius := s.Balance.Float32("DeathBallOutRadius")
		innerRadius := s.Balance.Float32("DeathBallInRadius")
		damage := server.X87TruncateSignedDWORD419A70(s.Balance.Float32("DeathBallNearbyDamage"))
		s.Nox_xxx_mapDamageUnitsAround(obj.WorldPosition, outerRadius, innerRadius, int(damage), object.DamageCrush, obj, nil, wallDamageEnabled_5B8198)
	}
	if elapsed > int32(s.SecToFrames(4)) {
		sobj.Delete()
	}
}

// GAME.EXE VA 0x4E9E90, PE32 file offset 0x0E9E90.
func collideDeathBall_4E9E90(ball *server.Object, target *server.Object, contact *types.Pointf) {
	s := noxServer
	s.S().DeathBallCollide4E9E90(ball, target, contact, server.DeathBallCollideRuntime4E9E90{
		TraceReady: legacy.ProjectileWallTraceReady_833EC0,
		TracePoint: func() *ntype.Point32 {
			return memmap.PtrT[ntype.Point32](0x5D4594, legacy.ProjectileWallTraceGridOffset_833EB8)
		},
		DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
			s.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
		},
	})
}

// GAME.EXE VA 0x52BD30, PE32 file offset 0x12BD30.
func spawnDeathBallFragments_52BD30(ball *server.Object) {
	s := asObjectS(ball).getServer()
	for i := 0; i < 3; i++ {
		fragment := s.NewObjectByTypeID("DeathBallFragment")
		if fragment != nil {
			s.CreateObjectAt(fragment, ball.ObjOwner, ball.WorldPosition)
			fragment.FacingDirection = server.Dir16(s.Rand.Logic.IntClamp(0, math.MaxUint8))
			cos, sin := server.SinCosDir(byte(fragment.FacingDirection))
			fragment.HorizontalVelocity.X = cos * fragment.MovementSpeed
			fragment.HorizontalVelocity.Y = sin * fragment.MovementSpeed
		}
	}
}
