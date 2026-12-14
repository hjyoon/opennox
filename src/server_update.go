package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE PE32 0x11B4DD decrements a signed timer shared by slow and
// poison. The expiry restores the interval after removing the stacks.
func tickSlowAndPoisonDecay_51B4DD(unit *server.Object) {
	if (unit.SlowStacks == 0 && unit.PoisonLevel == 0) || int16(unit.StatusTimer) <= 0 {
		return
	}
	unit.StatusTimer--
	if unit.StatusTimer != 0 {
		return
	}
	if unit.SlowStacks != 0 {
		unit.SlowStacks--
	}
	if unit.PoisonLevel != 0 && !unit.Flags().Has(object.FlagDead) {
		legacy.UpdatePoison_4EE8F0(unit, 1)
	}
	unit.StatusTimer = 1000
}

// GAME.EXE PE32 0x11B546 begins this pass after buff updates. The sample at
// 0051B57D supplies both the grace-period and damage-interval checks.
func (s *Server) applyPoisonTickDamage_51B546(unit *server.Object) {
	if unit.PoisonLevel == 0 {
		return
	}
	health := unit.HealthData
	if health == nil || health.Max == 0 || health.Cur == 0 {
		return
	}
	damage := 1
	if noxflags.HasGame(noxflags.GameModeQuest) {
		damage++
	}
	frame := s.Frame()
	if applied := unit.HealthData.PoisonAppliedFrame; applied != 0 && frame-applied <= 60 {
		return
	}
	level := unit.PoisonLevel
	if level <= 8 && frame%uint32(128>>(level-1)) != 0 {
		return
	}
	unit.CallDamage(nil, nil, damage, object.DamagePoison)
}

// applyPlayerEquipmentAndUpdateCursorTargets_51B107 walks the live player
// list. GAME.EXE PE32 offset 0x11B107, with the update record cached at 0051B114.
func (s *Server) applyPlayerEquipmentAndUpdateCursorTargets_51B107() {
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		playerUpdate := (*server.PlayerUpdateData)(unit.UpdateData)
		s.ItemsApplyUpdateEffect(unit)
		playerUpdate.CursorTarget = legacy.FindServerObjectAtCursor_54AF40(unit)
	}
}

// updateUpdatableObjectsAndQueueCollisions_51B13B runs the non-missile
// update pass. GAME.EXE PE32 file offset 0x11B13B.
func (s *Server) updateUpdatableObjectsAndQueueCollisions_51B13B() {
	var next *server.Object
	for unit := s.Objs.UpdatableList; unit != nil; unit = next {
		next = unit.UpdatableNext
		if unit.Flags().Has(object.FlagDestroyed) {
			continue
		}
		if damageSource := unit.DamageSource; damageSource != nil && damageSource.Flags().Has(object.FlagDestroyed) {
			if sourceOwner := damageSource.ObjOwner; sourceOwner == nil || sourceOwner.Flags().Has(object.FlagDestroyed) {
				unit.DamageSource = nil
			} else {
				unit.DamageSource = sourceOwner
			}
		}
		if unit.Update != nil {
			// 0051B198 selects the player branch and 0051B1A1 caches
			// its update record before the callback can change either.
			wasPlayer := unit.Class().Has(object.ClassPlayer)
			var playerUpdate *server.PlayerUpdateData
			if wasPlayer {
				playerUpdate = (*server.PlayerUpdateData)(unit.UpdateData)
			}
			if !unit.Flags().Has(object.FlagNoUpdate) {
				asObjectS(unit).CallUpdate()
			}
			if wasPlayer {
				s.Players.Control.Player(playerUpdate.Player.Index()).Reset()
			}
		}
		if unit.Class().Has(object.ClassMonster) {
			unit.NeedSync()
		}
		legacy.Nox_xxx_updateFallLogic_51B870(unit)
		if health := unit.HealthData; health != nil {
			health.Baseline = health.Cur
		}
		unit.ObjFlags &^= object.FlagOnObject
		if unit.HasCollisionMotion_51B1FD() {
			legacy.QueueObjectCollision_537610(unit)
			unit.ObjFlags &^= object.FlagStill
			continue
		}
		unit.MovementForce = types.Pointf{}
		unit.HorizontalVelocity = types.Pointf{}
		unit.Raise(0)
		unit.NextPosition = unit.WorldPosition
		unit.VerticalSpeed = 0
		unit.ObjFlags |= object.FlagStill
		if unit.Update == nil {
			s.Objs.RemoveFromUpdatable(unit)
		}
	}
}

// updateMissilesAndCommitMovement_51B3C8 updates missiles, resolves their
// collisions, and commits their motion. GAME.EXE PE32 file offset 0x11B3C8.
func (s *Server) updateMissilesAndCommitMovement_51B3C8() {
	for missile := s.Objs.MissileList; missile != nil; missile = missile.Next() {
		if missile.Flags().HasAny(object.FlagNoUpdateMask) {
			continue
		}
		asObjectS(missile).CallUpdate()
		legacy.Nox_xxx_updateFallLogic_51B870(missile)
		legacy.IntegrateObjectMotion_51B810(missile)
		s.ProjectileCollisionDispatch537770(missile, server.ProjectileCollisionRuntime537770{
			SetTraceReady:  legacy.SetProjectileWallTraceReady_833EC0,
			StoreTraceGrid: legacy.StoreProjectileTraceGrid537850,
			WallNormal:     legacy.ProjectileWallNormal537850,
		})
		previousPosition := missile.WorldPosition
		missile.FacingDirection = missile.NextFacingDirection
		missile.PreviousPosition = previousPosition
		missile.WorldPosition = missile.NextPosition
		missile.MovementForce = types.Pointf{}
		s.reindexObjectAfterMovement_517970(missile)
	}
}
