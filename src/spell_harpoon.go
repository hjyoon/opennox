package opennox

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func breakPlayerHarpoon_537520(player *server.Object) {
	noxServer.abilities.harpoon.breakForOwner(player, true)
}

func collideHarpoonBolt_4EB6A0(bolt, target *server.Object, collision *types.Pointf) {
	noxServer.abilities.harpoon.Collide(bolt, target, collision)
}

func updateHarpoonBolt_54F380(bolt *server.Object) {
	noxServer.abilities.harpoon.Update(bolt)
}

type abilityHarpoon struct {
	s                  *Server
	damage             int32
	maxTetherDistance  float32
	minTetherDistance  float32
	maxFlightDistance  float32
	maxExistenceFrames float32
}

func (a *abilityHarpoon) Init(s *Server) {
	a.s = s
}

func (a *abilityHarpoon) Free() {
}

func (a *abilityHarpoon) activateHarpoon_540070(owner *server.Object) {
	setPlayerState_4FA020(owner, server.PlayerStateHarpoonThrow)
	if owner == nil {
		return
	}
	update := owner.UpdateDataPlayer()
	a.createBolt_538890(owner, update)
	update.HarpoonFirstReportFrame = 0
}

func (a *abilityHarpoon) createBolt_538890(owner *server.Object, update *server.PlayerUpdateData) {
	bolt := a.s.NewObjectByTypeID("HarpoonBolt")
	if bolt == nil {
		return
	}
	spawnDistance := owner.Shape.Circle.Radius + 1.0
	(*server.HarpoonCollideData)(bolt.CollideData).Owner = owner
	directionVector := owner.FacingDirection.Vec()
	spawnPosition := owner.Pos().Add(directionVector.Mul(spawnDistance))
	a.s.CreateObjectAt(bolt, owner, spawnPosition)
	bolt.HorizontalVelocity = directionVector.Mul(bolt.MovementSpeed)
	direction := owner.FacingDirection
	bolt.FacingDirection = direction
	bolt.NextFacingDirection = direction
	update.HarpoonBolt = bolt
	update.HarpoonFirstReportFrame = 0
}

func (a *abilityHarpoon) updatePlayer4F8100(owner *server.Object, update *server.PlayerUpdateData) {
	playerUpdateHarpoon4F8100(playerUpdateHarpoonHooks4F8100[*server.Object]{
		loadTarget: func() *server.Object {
			return update.HarpoonTarget
		},
		loadForce: func() float64 {
			return a.s.Balance.Float("HarpoonForce")
		},
		destroyed: func(target *server.Object) bool {
			// Direct access intentionally preserves the original fault when the
			// force callback clears a target that was non-nil on entry.
			return uint8(target.ObjFlags)&uint8(object.FlagDestroyed) != 0
		},
		breakOwner: func() {
			a.breakForOwner(owner, true)
		},
		attribution: func(target *server.Object) {
			recordPlayerAttribution_4E7540(owner, target)
		},
		applyForce: func(target *server.Object, force float64) {
			asObjectS(target).applyForce(owner.WorldPosition, force)
		},
	})
}

func (a *abilityHarpoon) breakForOwner(owner *server.Object, emitSound bool) {
	if owner == nil {
		return
	}
	update := owner.UpdateDataPlayer()
	if update.HarpoonBolt != nil {
		update.HarpoonTarget = nil
		a.s.abilities.DisableAbility(owner, server.AbilityHarpoon)
		asObjectS(update.HarpoonBolt).Delete()
		update.HarpoonBolt = nil
	}
	if emitSound {
		a.s.Audio.EventObj(sound.SoundHarpoonBroken, owner, 0, 0)
	}
}

func (a *abilityHarpoon) Collide(bolt, target *server.Object, collision *types.Pointf) {
	a.s.HarpoonCollide4EB6A0(bolt, target, collision, server.HarpoonCollideRuntime4EB6A0{
		LoadDamage:  func() int32 { return a.damage },
		StoreDamage: func(value int32) { a.damage = value },
		DamageMap: func(x, y, damage int32, typ object.DamageType, source *server.Object) {
			a.s.DamageWallAt_534BC0(int(x), int(y), int(damage), typ, source)
		},
		DisableAbility: a.s.abilities.DisableAbility,
		DelayedDelete:  a.s.DelayedDelete,
		MarkRelation: func(owner, target *server.Object) {
			recordPlayerAttribution_4E7540(owner, target)
		},
	})
}

func (a *abilityHarpoon) Update(bolt *server.Object) {
	if bolt == nil || bolt.Owner() == nil {
		return
	}

	// The 0054F3AF status test reloads on an equal or unordered comparison.
	if a.maxTetherDistance == 0 || math.IsNaN(float64(a.maxTetherDistance)) {
		a.maxTetherDistance = a.s.Balance.Float32("MaxHarpoonDistance")
		a.minTetherDistance = a.s.Balance.Float32("MinHarpoonDistance")
		a.maxFlightDistance = a.s.Balance.Float32("MaxHarpoonFlightDistance")
		a.maxExistenceFrames = a.s.Balance.Float32("MaxHarpoonExistence")
	}
	owner := bolt.Owner()
	if owner.Flags().HasAny(object.FlagDestroyed | object.FlagDead) {
		a.breakForOwner(owner, true)
		return
	}
	flight := (*server.HarpoonBoltUpdateData)(bolt.UpdateData)
	homingTarget := flight.HomingTarget
	if homingTarget != nil && homingTarget.Flags().HasAny(object.FlagDestroyed|object.FlagDead) {
		a.breakForOwner(owner, true)
		return
	}
	update := owner.UpdateDataPlayer()
	if update.HarpoonTarget == nil {
		if homingTarget == nil {
			aim := update.Player.CursorPos()
			acquiredTarget := a.s.FindSpellProjectileTarget_540610(&aim, bolt, 32, a.maxTetherDistance, 0, owner)
			flight.HomingTarget = acquiredTarget
			if acquiredTarget != nil && legacy.Nox_server_testTwoPointsAndDirection_4E6E50(bolt.Pos(), int16(bolt.FacingDirection), acquiredTarget.Pos())&0x1 == 0 {
				flight.HomingTarget = nil
			}
		} else {
			towardTarget := homingTarget.Pos().Sub(bolt.Pos())
			bolt.HorizontalVelocity = towardTarget.Normalize().Mul(bolt.MovementSpeed)
		}
	}
	// 0054F51A and 0054F715 compare the x87 collision distance directly.
	distance := server.ObjectDistance4E6C00(bolt, owner)
	if target := update.HarpoonTarget; target != nil {
		if distance > float64(a.maxTetherDistance) {
			a.breakForOwner(owner, true)
			return
		}
		// C0 at 0054F548 is also set for an unordered comparison.
		if !(distance >= float64(a.minTetherDistance)) {
			a.breakForOwner(owner, false)
			return
		}

		if elapsedFrames := a.s.Frame() - update.HarpoonFirstReportFrame; float64(elapsedFrames) > float64(a.maxExistenceFrames) {
			a.breakForOwner(owner, true)
			return
		}
		targetPosition := target.Pos()
		if a.s.Frame()-update.HarpoonLastMotionCheckFrame > 30 {
			update.HarpoonLastMotionCheckFrame = a.s.Frame()
			dx := legacycrt.Add53TowardZero(float64(update.HarpoonSampledTargetX), -float64(targetPosition.X))
			dy := legacycrt.Add53TowardZero(float64(update.HarpoonSampledTargetY), -float64(targetPosition.Y))
			movementSquared := legacycrt.Add53TowardZero(legacycrt.Mul53TowardZero(dx, dx), legacycrt.Mul53TowardZero(dy, dy))
			if !(movementSquared >= 1) {
				a.breakForOwner(owner, true)
				return
			}
			update.HarpoonSampledTargetX = targetPosition.X
			update.HarpoonSampledTargetY = targetPosition.Y
		}
		if !a.s.MapTraceRayAt(owner.Pos(), targetPosition, nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreNearbyWindows) {
			a.breakForOwner(owner, true)
			return
		}
		if target.Flags().HasAny(object.FlagDestroyed | object.FlagDead) {
			a.breakForOwner(owner, true)
			return
		}
		bolt.NextPosition = targetPosition
		bolt.WorldPosition = targetPosition
		bolt.PreviousPosition = targetPosition
		bolt.HorizontalVelocity = types.Pointf{}
		bolt.MovementForce = types.Pointf{}
		bolt.FacingDirection = target.FacingDirection
		a.s.reindexObjectAfterMovement_517970(bolt)
	} else if distance > float64(a.maxFlightDistance) {
		a.breakForOwner(owner, true)
		return
	}
	if update.HarpoonFirstReportFrame == 0 {
		a.s.NetHarpoonAttach(owner, bolt)
		update.HarpoonFirstReportFrame = a.s.Frame()
	}
}
