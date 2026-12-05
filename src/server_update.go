package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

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
