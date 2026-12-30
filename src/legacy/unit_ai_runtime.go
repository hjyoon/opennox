package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

type monsterActionNativeCallbacks struct {
	start, update, end, cancel unsafe.Pointer
}

func init() {
	for _, action := range [...]ai.ActionType{
		ai.ACTION_ESCORT,
		ai.ACTION_GUARD,
		ai.ACTION_HUNT,
		ai.ACTION_RETREAT,
		ai.ACTION_MOVE_TO,
		ai.ACTION_FAR_MOVE_TO,
		ai.ACTION_DODGE,
		ai.ACTION_ROAM,
		ai.ACTION_PICKUP_OBJECT,
		ai.ACTION_RETREAT_TO_MASTER,
		ai.ACTION_FIGHT,
		ai.ACTION_MELEE_ATTACK,
		ai.ACTION_MISSILE_ATTACK,
		ai.ACTION_BLOCK_ATTACK,
		ai.ACTION_BLOCK_FINISH,
		ai.ACTION_WEAPON_BLOCK,
		ai.ACTION_FLEE,
		ai.ACTION_FACE_LOCATION,
		ai.ACTION_FACE_OBJECT,
		ai.ACTION_FACE_ANGLE,
		ai.ACTION_SET_ANGLE,
		ai.ACTION_RANDOM_WALK,
		ai.ACTION_DYING,
		ai.ACTION_DEAD,
		ai.ACTION_GET_UP,
		ai.ACTION_CONFUSED,
		ai.ACTION_MOVE_TO_HOME,
	} {
		server.RegisterAIAction(monsterAIAction{typ: action, monsterActionNativeCallbacks: monsterActionNativeSlots(action)})
	}
}

type monsterAIAction struct {
	typ ai.ActionType
	monsterActionNativeCallbacks
}

func (a monsterAIAction) Type() ai.ActionType {
	return a.typ
}

func monsterFightStartRuntime531E20() server.MonsterActionFightStartRuntime531E20 {
	return server.MonsterActionFightStartRuntime531E20{
		AudioEvent: func(id uint32, unit *server.Object) {
			GetServer().S().Audio.EventObj(sound.ID(int32(id)), unit, 0, 0)
		},
		ScriptCallback: func(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
			GetServer().NoxScriptC().ScriptCallback(block, caller, trigger, event)
		},
		OverrideSightScanThisFrame: func() {
			server.SetMonsterSightScanOverrideFrame_833B18(GetServer().S().Frame())
		},
		UpdateSight: UpdateMonsterSight_5281F0,
	}
}

func (a monsterAIAction) Start(u *server.Object) {
	switch a.typ {
	case ai.ACTION_FIGHT:
		GetServer().S().MonsterActionFightStart531E20(u, monsterFightStartRuntime531E20())
		return
	case ai.ACTION_MELEE_ATTACK:
		GetServer().S().MonsterActionMeleeStart532130(u, monsterActionMeleeRuntime532130())
		return
	case ai.ACTION_MISSILE_ATTACK:
		GetServer().S().MonsterActionMissileStart532540(u, monsterActionMissileRuntime532540())
		return
	case ai.ACTION_FLEE:
		GetServer().S().StartMonsterFlee_544740(u)
		return
	case ai.ACTION_MOVE_TO_HOME:
		GetServer().S().StartMonsterReturnToHome_544920(u)
		return
	case ai.ACTION_RETREAT_TO_MASTER:
		GetServer().S().StartMonsterRetreatToMaster_5456B0(u)
		return
	case ai.ACTION_ROAM:
		GetServer().S().MonsterActionRoamStart545790(u)
		return
	case ai.ACTION_DYING:
		if GetServer().S().MonsterActionDyingStart544C40(u, monsterActionDyingRuntime544C40()) {
			return
		}
		if unsafe.Sizeof(uintptr(0)) != 4 {
			GetServer().DelayedDelete(u)
			return
		}
	case ai.ACTION_DEAD:
		if GetServer().S().MonsterActionDeadStart544D80(u, monsterActionDeadRuntime544D80()) {
			return
		}
		if unsafe.Sizeof(uintptr(0)) != 4 {
			GetServer().DelayedDelete(u)
			return
		}
	}
	if a.start != nil {
		invokeMonsterActionNative(a.start, u)
	}
}

func (a monsterAIAction) Update(u *server.Object) {
	switch a.typ {
	case ai.ACTION_ESCORT:
		GetServer().S().MonsterActionEscort546430(u, MonsterInvestigateSound_5466F0)
		return
	case ai.ACTION_FIGHT:
		GetServer().S().MonsterActionFight531EC0(u, monsterFightActionRuntime531EC0())
		return
	case ai.ACTION_MELEE_ATTACK:
		GetServer().S().MonsterActionMeleeUpdate532440(u, monsterActionMeleeRuntime532130())
		return
	case ai.ACTION_MISSILE_ATTACK:
		GetServer().S().MonsterActionMissileUpdate532610(u, monsterActionMissileRuntime532540())
		return
	case ai.ACTION_BLOCK_ATTACK:
		GetServer().S().MonsterActionBlockAttack532070(u, server.MonsterActionBlockRuntime532070{
			TestShield: Nox_xxx_monsterTestBlockShield_533E70,
		})
		return
	case ai.ACTION_BLOCK_FINISH:
		GetServer().S().MonsterActionBlockFinish5320E0(u)
		return
	case ai.ACTION_WEAPON_BLOCK:
		GetServer().S().MonsterActionWeaponBlock532110(u)
		return
	case ai.ACTION_RETREAT:
		GetServer().S().MonsterActionRetreat545440(u)
		return
	case ai.ACTION_PICKUP_OBJECT:
		GetServer().S().MonsterActionPickupObject544B90(u, PlaceInventoryItem_4F36F0)
		return
	case ai.ACTION_RETREAT_TO_MASTER:
		GetServer().S().MonsterActionRetreatToMaster5456D0(u)
		return
	case ai.ACTION_HUNT:
		GetServer().S().MonsterActionHunt5449D0(u)
		return
	case ai.ACTION_DODGE:
		GetServer().S().MonsterActionDodge544640(u)
		return
	case ai.ACTION_MOVE_TO:
		s := GetServer()
		s.S().MonsterActionMoveTo5443F0(u, s.FindReachableWaypoint_50CB20, s.SetDetailedCreaturePath_50D220)
		return
	case ai.ACTION_FAR_MOVE_TO:
		s := GetServer()
		s.S().MonsterActionFarMoveTo5445C0(u, s.FindReachableWaypoint_50CB20, s.SetDetailedCreaturePath_50D220)
		return
	case ai.ACTION_MOVE_TO_HOME:
		s := GetServer()
		s.S().MonsterActionMoveToHome544950(u, s.FindReachableWaypoint_50CB20, s.SetDetailedCreaturePath_50D220)
		return
	case ai.ACTION_FLEE:
		s := GetServer()
		s.S().MonsterActionFlee544760(u, s.BuildRetreatPath_50CA00)
		return
	case ai.ACTION_FACE_LOCATION:
		GetServer().S().MonsterActionFaceLocation545210(u)
		return
	case ai.ACTION_FACE_OBJECT:
		GetServer().S().MonsterActionFaceObject545300(u)
		return
	case ai.ACTION_FACE_ANGLE:
		GetServer().S().MonsterActionFaceAngle545340(u)
		return
	case ai.ACTION_SET_ANGLE:
		GetServer().S().MonsterActionSetAngle5453E0(u)
		return
	case ai.ACTION_RANDOM_WALK:
		GetServer().S().MonsterActionRandomWalk545020(u, Nox_xxx_tileNFromPoint_411160)
		return
	case ai.ACTION_CONFUSED:
		GetServer().S().MonsterActionConfused545140(u, Nox_xxx_tileNFromPoint_411160)
		return
	case ai.ACTION_GET_UP:
		GetServer().S().MonsterActionGetUp534A90(u)
		return
	case ai.ACTION_DYING:
		if GetServer().S().MonsterActionDyingUpdate544D60(u) {
			return
		}
	case ai.ACTION_DEAD:
		if GetServer().S().MonsterActionDeadUpdate544EC0(u, monsterActionDeadRuntime544D80()) {
			return
		}
		if unsafe.Sizeof(uintptr(0)) != 4 {
			GetServer().DelayedDelete(u)
			return
		}
	}
	if a.typ == ai.ACTION_GUARD {
		s := GetServer()
		s.S().MonsterActionGuard546010(u, MonsterInvestigateSound_5466F0)
		return
	}
	if a.typ == ai.ACTION_ROAM {
		s := GetServer()
		s.S().MonsterActionRoam5457E0(u, MonsterInvestigateSound_5466F0, s.FindReachableWaypoint_50CB20, s.SetDetailedCreaturePath_50D220)
		return
	}
	if a.update != nil {
		invokeMonsterActionNative(a.update, u)
	}
}

func (a monsterAIAction) End(u *server.Object) {
	switch a.typ {
	case ai.ACTION_FIGHT:
		GetServer().S().MonsterActionFightEnd531E90(u)
		return
	case ai.ACTION_ESCORT:
		GetServer().S().EndMonsterEscort_546410(u)
		return
	case ai.ACTION_FLEE:
		GetServer().S().EndMonsterFlee_544750(u)
		return
	case ai.ACTION_MOVE_TO_HOME:
		GetServer().S().EndMonsterReturnToHome_544930(u)
		return
	case ai.ACTION_RETREAT_TO_MASTER:
		GetServer().S().EndMonsterRetreatToMaster_5456C0(u)
		return
	case ai.ACTION_DYING:
		if GetServer().S().MonsterActionDyingEnd544CA0(u, monsterActionDyingRuntime544C40()) {
			return
		}
		if unsafe.Sizeof(uintptr(0)) != 4 {
			GetServer().DelayedDelete(u)
			return
		}
	}
	if a.end != nil {
		invokeMonsterActionNative(a.end, u)
	}
}

func (a monsterAIAction) Cancel(u *server.Object) {
	switch a.typ {
	case ai.ACTION_ESCORT:
		GetServer().S().CancelMonsterEscort_546420(u)
		return
	case ai.ACTION_MELEE_ATTACK, ai.ACTION_MISSILE_ATTACK,
		ai.ACTION_BLOCK_ATTACK, ai.ACTION_BLOCK_FINISH, ai.ACTION_WEAPON_BLOCK:
		u.MonsterPopAction()
		return
	case ai.ACTION_FACE_LOCATION, ai.ACTION_FACE_OBJECT, ai.ACTION_FACE_ANGLE, ai.ACTION_SET_ANGLE:
		u.MonsterPopAction()
		return
	case ai.ACTION_MOVE_TO_HOME:
		GetServer().S().CancelMonsterReturnToHome_544940(u)
		return
	}
	if a.typ == ai.ACTION_ROAM {
		GetServer().S().MonsterActionRoamCancel5457C0(u)
		return
	}
	if a.cancel != nil {
		invokeMonsterActionNative(a.cancel, u)
	}
}

func monsterActionMeleeCanStrike532440(fnc unsafe.Pointer) bool {
	return fnc == monsterCallbackIDs.strikeDefault ||
		fnc == monsterCallbackIDs.strikeSpider ||
		fnc == monsterCallbackIDs.strikeSpittingSpider
}

func monsterActionMeleeRuntime532130() server.MonsterActionMeleeRuntime532130 {
	return server.MonsterActionMeleeRuntime532130{
		AudioEvent: func(id uint32, unit *server.Object) {
			GetServer().S().Audio.EventObj(sound.ID(int32(id)), unit, 0, 0)
		},
		BuffOff:      Nox_xxx_spellBuffOff_4FF5B0,
		PlayerAttack: UpdateWeaponAttack_538960,
		CanStrike: func(fnc unsafe.Pointer) bool {
			_, ok := monsterStrikeNativeKind549220(fnc)
			return ok
		},
		Strike: func(unit *server.Object, fnc unsafe.Pointer) int {
			kind, ok := monsterStrikeNativeKind549220(fnc)
			if !ok {
				return 0
			}
			return GetServer().S().MonsterStrikeSpecial549220(unit, kind, monsterStrikeNativeSpecialRuntime549220())
		},
	}
}

func monsterActionMissileRuntime532540() server.MonsterActionMissileRuntime532540 {
	srv := GetServer()
	s := srv.S()
	return server.MonsterActionMissileRuntime532540{
		AudioEvent: func(id uint32, unit *server.Object) {
			s.Audio.EventObj(sound.ID(id), unit, 0, 0)
		},
		BuffOff:      Nox_xxx_spellBuffOff_4FF5B0,
		PlayerAttack: UpdateWeaponAttack_538960,
		CreateObjectAt: func(obj, owner *server.Object, pos types.Pointf) {
			srv.CreateObjectAt(obj, owner, pos)
		},
		DelayedDelete: srv.DelayedDelete,
	}
}

func monsterFightActionRuntime531EC0() server.MonsterActionFightRuntime531EC0 {
	return server.MonsterActionFightRuntime531EC0{
		Distance:  objectDistance_4E6C00,
		CanSummon: monsterFightSchedulerRuntime531B40().CanSummon,
	}
}

func monsterFightSchedulerRuntime531B40() server.MonsterFightSchedulerRuntime531B40 {
	return server.MonsterFightSchedulerRuntime531B40{
		CanSummon: func(unit *server.Object, guideIndex int) bool {
			return Nox_xxx_checkSummonedCreaturesLimit_500D70 != nil &&
				Nox_xxx_checkSummonedCreaturesLimit_500D70(unit, int32(guideIndex))
		},
	}
}
