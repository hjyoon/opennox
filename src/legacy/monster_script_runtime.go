package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
	"strings"
)

func ForgetCachedScriptObject_511DE0(unit *server.Object) {
	forgetCachedScriptObject(unit)
}

func Nox_xxx_mobSetFightTarg_515D30(unit, target *server.Object) {
	GetServer().S().MonsterSetFightTarget515D30(unit, target)
}

func Nox_server_scriptFleeFrom_515F70(unit, target *server.Object, durationFrames int) {
	GetServer().S().MonsterScriptFleeFrom515F70(unit, target, durationFrames)
}

func Nox_xxx_monsterGoPatrol_515680(unit *server.Object, start, end types.Pointf, distance float32) {
	GetServer().S().MonsterGoPatrol515680(unit, start, end, distance)
}

func Nox_xxx_monsterActionMelee_515A30(unit *server.Object, pos types.Pointf) {
	GetServer().S().MonsterScriptHitMelee515A30(unit, pos)
}

func Nox_xxx_monsterMissileAttack_515B80(unit *server.Object, pos types.Pointf) {
	GetServer().S().MonsterScriptHitMissile515B80(unit, pos)
}

func MonsterScriptPause_516090(unit *server.Object, durationFrames int) {
	GetServer().S().MonsterScriptPause516090(unit, durationFrames)
}

func FindCachedScriptObject_511C50(scriptID int) *server.Object {
	if node := findScriptObjectCacheNode(int32(scriptID), false); node != nil {
		return *scriptObjectCacheSlot(node)
	}
	return nil
}

func Nox_xxx_scriptPrepareFoundUnit_511D70(unit *server.Object) {
	rememberScriptObject(unit, nil)
}

func Nox_xxx_getObjectByScrName_4DA4F0(name string) *server.Object {
	name, _, _ = strings.Cut(name, "\x00")
	return GetServer().S().Objs.FindByScriptName(name)
}

func Nox_server_scriptMoveTo_5123C0(unit *server.Object, waypoint *server.Waypoint) {
	GetServer().S().ScriptMoveTo5123C0(unit, waypoint, server.ScriptMoveRuntime5123C0{
		MoverTypeID: func() uint32 {
			return uint32(Get_dword_5d4594_2386836())
		},
		SetOn: TurnObjectOn_4E75B0,
	})
}

func MonsterScriptRaiseZombie_516D00(unit *server.Object) {
	GetServer().S().ScriptRaiseZombie516D00(unit, monsterRaiseZombieRuntime534AB0())
}

func Nox_server_gotoHome(unit *server.Object) {
	GetServer().S().ScriptMonsterGoHome512A00(unit)
}

func RefreshMonsterAction_50A910(unit *server.Object) {
	GetServer().S().MonsterActionRefresh50A910(unit)
}

func Nox_xxx_monsterPlayHurtSound_532800(unit *server.Object) {
	GetServer().S().MonsterHurtSound532800(unit)
}

func PlayMonsterIdleSound_5469B0(unit *server.Object) {
	GetServer().S().MonsterIdleSound5469B0(unit)
}

func Nox_xxx_monsterPolygonEnter_421FF0(unit *server.Object) {
	GetServer().MonsterPolygonEnterNative421FF0(unit)
}

func MonsterInvestigateSound_5466F0(unit *server.Object) int {
	s := GetServer()
	return s.S().MonsterInterestingSound5466F0(unit, Nox_xxx_tileNFromPoint_411160, s.PathPositionWalkable_50B810)
}

func Nox_xxx_mobHealSomeone_5411A0(unit *server.Object) {
	GetServer().S().MonsterHealSomeone5411A0(unit)
}

func Nox_xxx_mobActionCast_5413B0(unit *server.Object, mode int) {
	monsterActionCastCall5413B0(unit, int32(mode))
}
