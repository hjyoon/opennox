package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
	"strings"
)

func Sub_511DE0(a1 *server.Object) {
	forgetCachedScriptObject(a1)
}

func Nox_xxx_mobSetFightTarg_515D30(obj, targ *server.Object) {
	GetServer().S().MonsterSetFightTarget515D30(obj, targ)
}

func Nox_server_scriptFleeFrom_515F70(obj, targ *server.Object, df int) {
	GetServer().S().MonsterScriptFleeFrom515F70(obj, targ, df)
}

func Nox_xxx_monsterGoPatrol_515680(obj *server.Object, p1, p2 types.Pointf, dist float32) {
	GetServer().S().MonsterGoPatrol515680(obj, p1, p2, dist)
}

func Nox_xxx_monsterActionMelee_515A30(obj *server.Object, pos types.Pointf) {
	GetServer().S().MonsterScriptHitMelee515A30(obj, pos)
}

func Nox_xxx_monsterMissileAttack_515B80(obj *server.Object, pos types.Pointf) {
	GetServer().S().MonsterScriptHitMissile515B80(obj, pos)
}

func Sub_516090(obj *server.Object, df int) {
	GetServer().S().MonsterScriptPause516090(obj, df)
}

func Nox_xxx_script_511C50(a1 int) *server.Object {
	if node := findScriptObjectCacheNode(int32(a1), false); node != nil {
		return *scriptObjectCacheSlot(node)
	}
	return nil
}

func Nox_xxx_scriptPrepareFoundUnit_511D70(a1 *server.Object) {
	rememberScriptObject(a1, nil)
}

func Nox_xxx_getObjectByScrName_4DA4F0(name string) *server.Object {
	name, _, _ = strings.Cut(name, "\x00")
	return GetServer().S().Objs.FindByScriptName(name)
}

func Nox_server_scriptMoveTo_5123C0(a1 *server.Object, a2 *server.Waypoint) {
	GetServer().S().ScriptMoveTo5123C0(a1, a2, server.ScriptMoveRuntime5123C0{
		MoverTypeID: func() uint32 {
			return uint32(Get_dword_5d4594_2386836())
		},
		SetOn: Nox_xxx_objectSetOn_4E75B0,
	})
}

func Sub_516D00(a1 *server.Object) {
	GetServer().S().ScriptRaiseZombie516D00(a1, monsterRaiseZombieRuntime534AB0())
}

func Nox_server_gotoHome(a1 *server.Object) {
	GetServer().S().ScriptMonsterGoHome512A00(a1)
}

func Nox_xxx_mobAction_50A910(a1 *server.Object) {
	GetServer().S().MonsterActionRefresh50A910(a1)
}

func Nox_xxx_monsterPlayHurtSound_532800(a1 *server.Object) {
	GetServer().S().MonsterHurtSound532800(a1)
}

func Nox_xxx_mobAction_5469B0(a1 *server.Object) {
	GetServer().S().MonsterIdleSound5469B0(a1)
}

func Nox_xxx_monsterPolygonEnter_421FF0(a1 *server.Object) {
	GetServer().MonsterPolygonEnterNative421FF0(a1)
}

func Sub_5466F0(a1 *server.Object) int {
	s := GetServer()
	return s.S().MonsterInterestingSound5466F0(a1, Nox_xxx_tileNFromPoint_411160, s.PathPositionWalkable_50B810)
}

func Nox_xxx_mobHealSomeone_5411A0(a1 *server.Object) {
	GetServer().S().MonsterHealSomeone5411A0(a1)
}

func Nox_xxx_mobActionCast_5413B0(a1 *server.Object, a2 int) {
	monsterActionCastCall5413B0(a1, int32(a2))
}
