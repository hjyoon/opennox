package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s *Server) updateUnitsAAA() { // nox_xxx_updateUnits_51B100_A
	for _, u := range s.Players.ListUnits() {
		s.ItemsApplyUpdateEffect(u)
		ud := u.UpdateDataPlayer()
		ud.CursorTarget = legacy.FindServerObjectAtCursor_54AF40(u)
	}
}

func (s *Server) updateUnitsBBB() { // nox_xxx_updateUnits_51B100_B
	var next *Object
	for obj := asObjectS(s.Objs.UpdatableList); obj != nil; obj = next {
		next = asObjectS(obj.UpdatableNext)
		if obj.Flags().Has(object.FlagDestroyed) {
			continue
		}
		if obj4 := asObjectS(obj.DamageSource); obj4 != nil && obj4.Flags().Has(object.FlagDestroyed) {
			if obj5 := asObjectS(obj4.ObjOwner); obj5 == nil || obj5.Flags().Has(object.FlagDestroyed) {
				obj.DamageSource = nil
			} else {
				obj.DamageSource = obj5.SObj()
			}
		}
		if obj.Update != nil {
			if !obj.Flags().Has(object.FlagNoUpdate) {
				obj.CallUpdate()
			}
			if obj.Class().Has(object.ClassPlayer) {
				s.Players.Control.Player(obj.ControllingPlayer().Index()).Reset()
			}
		}
		if obj.Class().Has(object.ClassMonster) {
			obj.NeedSync()
		}
		legacy.Nox_xxx_updateFallLogic_51B870(obj.SObj())
		if h := obj.HealthData; h != nil {
			h.Baseline = h.Cur
		}
		obj.ObjFlags &^= object.FlagOnObject
		dxr := fabs(obj.NewPos.X - obj.PosVec.X)
		dyr := fabs(obj.NewPos.Y - obj.PosVec.Y)
		const dpos = 0.01
		if obj.ForceVec.X <= -dpos || obj.ForceVec.X >= dpos || obj.ForceVec.Y <= -dpos || obj.ForceVec.Y >= dpos ||
			obj.VelVec.X <= -dpos || obj.VelVec.X >= dpos || obj.VelVec.Y <= -dpos || obj.VelVec.Y >= dpos ||
			dxr <= -dpos || dxr >= dpos || dyr <= -dpos || dyr >= dpos ||
			obj.Elevation <= -dpos || obj.Elevation >= dpos || obj.VerticalSpeed <= -dpos || obj.VerticalSpeed >= dpos {
			legacy.QueueObjectCollision_537610(obj.SObj())
			obj.ObjFlags &^= object.FlagStill
		} else {
			obj.ForceVec = types.Pointf{}
			obj.VelVec = types.Pointf{}
			obj.SetZ(0.0)
			obj.NewPos = obj.PosVec
			obj.VerticalSpeed = 0
			obj.ObjFlags |= object.FlagStill
			if obj.Update == nil {
				s.Objs.RemoveFromUpdatable(obj.SObj())
			}
		}
	}
}

func (s *Server) updateUnitsCallUpdate() { // nox_xxx_updateUnits_51B100_callUpdate
	for obj := s.Objs.MissileList; obj != nil; obj = obj.Next() {
		if obj.Flags().HasAny(object.FlagNoUpdateMask) {
			continue
		}
		asObjectS(obj).CallUpdate()
		legacy.Nox_xxx_updateFallLogic_51B870(obj)
		legacy.IntegrateObjectMotion_51B810(obj)
		s.ProjectileCollisionDispatch537770(obj, server.ProjectileCollisionRuntime537770{
			SetTraceReady:  legacy.SetProjectileWallTraceReady_833EC0,
			StoreTraceGrid: legacy.StoreProjectileTraceGrid537850,
			WallNormal:     legacy.ProjectileWallNormal537850,
		})
		prev := obj.Pos()
		obj.Direction1 = obj.Direction2
		npos := obj.NewPos
		obj.PrevPos = prev
		obj.PosVec = npos
		obj.ForceVec = types.Pointf{}
		s.nox_xxx_moveUpdateSpecial_517970(obj)
	}
}
