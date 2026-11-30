package legacy

/*
#include "defs.h"
#include "GAME1_1.h"
#include "GAME2_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "noxstring_format_abi.h"
#include "server__script__script.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	for typ, a := range map[ai.ActionType]struct {
		Start, Update, End, Cancel unsafe.Pointer
	}{
		ai.ACTION_ESCORT:            {},
		ai.ACTION_GUARD:             {}, // Native Go update; the public C bridge remains available.
		ai.ACTION_HUNT:              {},
		ai.ACTION_RETREAT:           {},
		ai.ACTION_MOVE_TO:           {},
		ai.ACTION_FAR_MOVE_TO:       {},
		ai.ACTION_DODGE:             {},
		ai.ACTION_ROAM:              {},
		ai.ACTION_PICKUP_OBJECT:     {},
		ai.ACTION_RETREAT_TO_MASTER: {},
		ai.ACTION_FIGHT:             {},
		ai.ACTION_MELEE_ATTACK:      {},
		ai.ACTION_MISSILE_ATTACK:    {},
		ai.ACTION_BLOCK_ATTACK:      {},
		ai.ACTION_BLOCK_FINISH:      {},
		ai.ACTION_WEAPON_BLOCK:      {},
		ai.ACTION_FLEE:              {},
		ai.ACTION_FACE_LOCATION:     {Update: C.sub_545210, Cancel: C.nox_ai_action_pop_532100},
		ai.ACTION_FACE_OBJECT:       {Update: C.sub_545300, Cancel: C.nox_ai_action_pop_532100},
		ai.ACTION_FACE_ANGLE:        {Update: C.sub_545340, Cancel: C.nox_ai_action_pop_532100},
		ai.ACTION_SET_ANGLE:         {Update: C.sub_5453E0, Cancel: C.nox_ai_action_pop_532100},
		ai.ACTION_RANDOM_WALK:       {},
		ai.ACTION_DYING:             {Start: C.nox_xxx_mobGenericDeath_544C40, Update: C.sub_544D60, End: C.nox_xxx_zombieBurnDeleteCheck_544CA0},
		ai.ACTION_DEAD:              {Start: C.nox_xxx_mobActionDead1_544D80, Update: C.nox_xxx_mobActionDead2_544EC0},
		ai.ACTION_GET_UP:            {},
		ai.ACTION_CONFUSED:          {},
		ai.ACTION_MOVE_TO_HOME:      {},
	} {
		server.RegisterAIAction(cgoAIAction{typ: typ, start: a.Start, update: a.Update, end: a.End, cancel: a.Cancel})
	}
}

type cgoAIAction struct {
	typ                        ai.ActionType
	start, update, end, cancel unsafe.Pointer
}

func (a cgoAIAction) Type() ai.ActionType {
	return a.typ
}

func monsterFightStartRuntime531E20() server.MonsterActionFightStartRuntime531E20 {
	return server.MonsterActionFightStartRuntime531E20{
		AudioEvent: func(id uint32, unit *server.Object) {
			C.nox_xxx_aud_501960(C.int(id), asObjectC(unit), 0, 0)
		},
		ScriptCallback: func(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
			GetServer().NoxScriptC().ScriptCallback(block, caller, trigger, event)
		},
		CopyFrameCounter: func() {
			*memmap.PtrUint32(0x5D4594, 2487684) = GetServer().S().Frame()
		},
		UpdateSight: Nox_xxx_unitUpdateSightMB_5281F0,
	}
}

func (a cgoAIAction) Start(u *server.Object) {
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
	case ai.ACTION_FLEE, ai.ACTION_MOVE_TO_HOME, ai.ACTION_RETREAT_TO_MASTER:
		GetServer().S().MonsterActionRunStart534750(u)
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
		ccall.CallVoidPtr(a.start, u.CObj())
	}
}

func (a cgoAIAction) Update(u *server.Object) {
	switch a.typ {
	case ai.ACTION_ESCORT:
		GetServer().S().MonsterActionEscort546430(u, Sub_5466F0)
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
		GetServer().S().MonsterActionPickupObject544B90(u, Nox_xxx_inventoryServPlace_4F36F0)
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
		s.S().MonsterActionMoveTo5443F0(u, s.Sub_50CB20, s.Nox_xxx_creatureSetDetailedPath_50D220)
		return
	case ai.ACTION_FAR_MOVE_TO:
		s := GetServer()
		s.S().MonsterActionFarMoveTo5445C0(u, s.Sub_50CB20, s.Nox_xxx_creatureSetDetailedPath_50D220)
		return
	case ai.ACTION_MOVE_TO_HOME:
		s := GetServer()
		s.S().MonsterActionMoveToHome544950(u, s.Sub_50CB20, s.Nox_xxx_creatureSetDetailedPath_50D220)
		return
	case ai.ACTION_FLEE:
		s := GetServer()
		s.S().MonsterActionFlee544760(u, s.Nox_xxx_generateRetreatPath_50CA00)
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
		s.S().MonsterActionGuard546010(u, Sub_5466F0)
		return
	}
	if a.typ == ai.ACTION_ROAM {
		s := GetServer()
		s.S().MonsterActionRoam5457E0(u, Sub_5466F0, s.Sub_50CB20, s.Nox_xxx_creatureSetDetailedPath_50D220)
		return
	}
	if a.update != nil {
		ccall.CallVoidPtr(a.update, u.CObj())
	}
}

func (a cgoAIAction) End(u *server.Object) {
	switch a.typ {
	case ai.ACTION_FIGHT:
		GetServer().S().MonsterActionFightEnd531E90(u)
		return
	case ai.ACTION_ESCORT, ai.ACTION_FLEE, ai.ACTION_MOVE_TO_HOME, ai.ACTION_RETREAT_TO_MASTER:
		GetServer().S().MonsterActionRunEnd534780(u)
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
		ccall.CallVoidPtr(a.end, u.CObj())
	}
}

func (a cgoAIAction) Cancel(u *server.Object) {
	switch a.typ {
	case ai.ACTION_ESCORT:
		GetServer().S().MonsterActionRunEnd534780(u)
		return
	case ai.ACTION_MELEE_ATTACK, ai.ACTION_MISSILE_ATTACK,
		ai.ACTION_BLOCK_ATTACK, ai.ACTION_BLOCK_FINISH, ai.ACTION_WEAPON_BLOCK:
		u.MonsterPopAction()
		return
	case ai.ACTION_FACE_LOCATION, ai.ACTION_FACE_OBJECT, ai.ACTION_FACE_ANGLE, ai.ACTION_SET_ANGLE:
		u.MonsterPopAction()
		return
	case ai.ACTION_MOVE_TO_HOME:
		GetServer().S().MonsterActionRunEnd534780(u)
		return
	}
	if a.typ == ai.ACTION_ROAM {
		GetServer().S().MonsterActionRoamCancel5457C0(u)
		return
	}
	if a.cancel != nil {
		ccall.CallVoidPtr(a.cancel, u.CObj())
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
			C.nox_xxx_aud_501960(C.int(id), asObjectC(unit), 0, 0)
		},
		BuffOff:      Nox_xxx_spellBuffOff_4FF5B0,
		PlayerAttack: Nox_xxx_playerAttack_538960,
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
		PlayerAttack: Nox_xxx_playerAttack_538960,
		CreateObjectAt: func(obj, owner *server.Object, pos types.Pointf) {
			srv.CreateObjectAt(obj, owner, pos)
		},
		DelayedDelete: srv.DelayedDelete,
	}
}

//export nox_ai_debug_vprintf_5341A0
func nox_ai_debug_vprintf_5341A0(format *C.nox_format_byte, args *C.nox_format_args) {
	if !noxflags.HasEngine(noxflags.EngineShowAI) {
		return
	}
	text := memmap.PtrUint8(0x5D4594, 2487996)
	legacyFormat(text, math.MaxInt32, (*byte)(unsafe.Pointer(format)), args)
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		ai.Log.Printf("%s", GoString((*C.char)(unsafe.Pointer(text))))
	}
}

//export sub_545E60
func sub_545E60(a1c *nox_object_t) int32 { return int32(asObjectS(a1c).Sub_545E60()) }

//export nox_xxx_gameSetAudioFadeoutMb_501AC0
func nox_xxx_gameSetAudioFadeoutMb_501AC0(v_cgo int32) {
	v := int(v_cgo)
	Nox_xxx_gameSetAudioFadeoutMb_501AC0(v)
}

//export nox_xxx_monsterPopAction_50A160
func nox_xxx_monsterPopAction_50A160(a1 *nox_object_t) int32 {
	return int32(asObjectS(a1).MonsterPopAction())
}

//export nox_xxx_monsterPushAction_50A260_impl
func nox_xxx_monsterPushAction_50A260_impl(u *nox_object_t, act_cgo int32, file *C.char, line_cgo int32) unsafe.Pointer {
	act := int(act_cgo)
	line := int(line_cgo)
	return asObjectS(u).MonsterPushActionImpl(ai.ActionType(act), GoString(file), line).C()
}

//export nox_xxx_unitUpdateMonster_50A5C0
func nox_xxx_unitUpdateMonster_50A5C0(a1 *nox_object_t) {
	Nox_xxx_unitUpdateMonster_50A5C0(asObjectS(a1))
}

//export nox_xxx_unitUpdateSightMB_5281F0
func nox_xxx_unitUpdateSightMB_5281F0(monster *nox_object_t) {
	monsterUpdateSightNative5281F0(asObjectS(monster))
}

//export nox_xxx_aiLostSight_528560
func nox_xxx_aiLostSight_528560(monster *nox_object_t, index C.int) C.int {
	return C.int(bool2int(monsterLostSightNative528560(asObjectS(monster), int(index))))
}

//export sub_528610
func sub_528610(monster *nox_object_t) {
	monsterSelectEnemyNative528610(asObjectS(monster))
}

//export nox_xxx_monsterUpdateSeenEnemies_5286D0
func nox_xxx_monsterUpdateSeenEnemies_5286D0(candidate, monster *nox_object_t) {
	monsterUpdateSeenNative5286D0(asObjectS(candidate), asObjectS(monster))
}

//export nox_xxx_monsterVisionSeeEnemy_5287B0
func nox_xxx_monsterVisionSeeEnemy_5287B0(monster, target *nox_object_t) {
	monsterSeeEnemyNative5287B0(asObjectS(monster), asObjectS(target))
}

//export sub_528910
func sub_528910(monster, target *nox_object_t) C.int {
	obj := asObjectS(monster)
	targ := asObjectS(target)
	if obj == nil || targ == nil || !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	index := obj.UpdateDataMonster().MonsterSeenEnemyIndex528950(targ)
	return C.int(bool2int(monsterLostSightNative528560(obj, index)))
}

//export sub_528990
func sub_528990(target *nox_object_t) C.int {
	for monster := GetServer().S().Objs.UpdatableList; monster != nil; monster = monster.UpdatableNext {
		if !monster.Class().Has(object.ClassMonster) || monster.Flags().Has(object.FlagDestroyed) {
			continue
		}
		sub_528910(asObjectC(monster), target)
		monsterSelectEnemyNative528610(monster)
	}
	return 0
}

//export sub_528950
func sub_528950(monster, target *nox_object_t) C.int {
	obj := asObjectS(monster)
	if obj == nil || target == nil || !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	return C.int(bool2int(obj.UpdateDataMonster().MonsterHasSeenEnemy528950(asObjectS(target))))
}

//export nox_xxx_monsterClearActionStack_50A3A0
func nox_xxx_monsterClearActionStack_50A3A0(a1 *nox_object_t) {
	asObjectS(a1).ClearActionStack()
}

//export nox_xxx_checkMobAction_50A0D0
func nox_xxx_checkMobAction_50A0D0(a1 *nox_object_t, a2_cgo int32) int32 {
	a2 := int(a2_cgo)
	return int32(bool2int(asObjectS(a1).UpdateDataMonster().HasAction(ai.ActionType(a2))))
}

//export nox_xxx_generateRetreatPath_50CA00
func nox_xxx_generateRetreatPath_50CA00(ptr unsafe.Pointer, sz_cgo int32, obj *nox_object_t, p *C.float2) int32 {
	sz := int(sz_cgo)
	return int32(GetServer().Nox_xxx_generateRetreatPath_50CA00(unsafe.Slice((*types.Pointf)(ptr), sz), asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p))))
}

//export nox_xxx_creatureSetDetailedPath_50D220
func nox_xxx_creatureSetDetailedPath_50D220(obj *nox_object_t, p *C.float2) {
	GetServer().Nox_xxx_creatureSetDetailedPath_50D220(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p)))
}

//export sub_50B810
func sub_50B810(obj *nox_object_t, p *C.float2) int32 {
	return int32(bool2int(GetServer().Sub_50B810(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p)))))
}

//export sub_50CB20
func sub_50CB20(obj *nox_object_t, p *C.float2) *nox_waypoint_t {
	return asWaypointC(GetServer().Sub_50CB20(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p))))
}

//export sub_50B500
func sub_50B500() {
	GetServer().S().AI.Paths.Sub_50B500()
}

//export sub_50B510
func sub_50B510() {
	GetServer().S().AI.Paths.Sub_50B510()
}

//export sub_50CB00
func sub_50CB00() int32 {
	points := GetServer().S().AI.Paths.Points()
	return int32(len(points))
}

//export sub_50CB10
func sub_50CB10() unsafe.Pointer {
	points := GetServer().S().AI.Paths.Points()
	if len(points) == 0 {
		return nil
	}
	return unsafe.Pointer(&points[0])
}

func Nox_xxx_mobSearchEdible_544A00(a1 *server.Object, a2 float32) *server.Object {
	return asObjectS(C.nox_xxx_mobSearchEdible_544A00(asObjectC(a1), C.float(a2)))
}
func Nox_xxx_weaponGetStaminaByType_4F7E80(a1 int) int {
	return int(server.WeaponStaminaByType4F7E80(uint32(a1)))
}
