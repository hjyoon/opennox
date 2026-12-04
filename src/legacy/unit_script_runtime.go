package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

func Sub_4E79B0(value uint32) uint32 {
	return unitFreezeGateSet4E79B0(value, func(value uint32) {
		*unitFreezeGateRuntimeRef4E79B0() = value
	})
}

var monsterLookAtCall5125A0 = server.MonsterLookAt5125A0

var monsterWalkToCall514110 = func(unit *server.Object, x, y float32) {
	GetServer().S().MonsterWalkTo514110(unit, x, y)
}

var monsterWanderCall512930 = func(unit *server.Object) {
	GetServer().S().ScriptMonsterRoam512930(unit)
}

func Nox_xxx_monsterRemoveMonitors_4E7B60(a1 *server.Object, a2 *server.Object) {
	unitBecomeEnemyRuntime4E7B60(a1, a2)
}

func Nox_xxx_monsterWalkTo_514110(a1 *server.Object, a2 float32, a3 float32) {
	monsterWalkToCall514110(a1, a2, a3)
}

func Nox_xxx_monsterLookAt_5125A0(a1 *server.Object, a2 int) {
	monsterLookAtCall5125A0(a1, int32(a2))
}

func Nox_xxx_unitFreeze_4E79C0(a1 *server.Object, a2 int) {
	unitFreezeRuntime4E79C0(a1, uint32(a2))
}

func Nox_xxx_unitUnFreeze_4E7A60(a1 *server.Object, a2 int) {
	unitUnfreezeRuntime4E7A60(a1, uint32(a2))
}

func Nox_xxx_scriptMonsterRoam_512930(a1 *server.Object) {
	monsterWanderCall512930(a1)
}

func Nox_xxx_unitIdle_515820(a1 *server.Object) {
	unitIdleCall515820(a1)
}

func Nox_xxx_unitSetFollow_5158C0(a1 *server.Object, a2 *server.Object) {
	unitFollowCall5158C0(a1, a2)
}

func monsterSightKillable528190(obj *server.Object) bool {
	if obj == nil {
		return false
	}
	return server.ObjectKillableNative528190(obj) != 0
}

func Nox_xxx_checkIsKillable_528190(a1 *server.Object) int {
	return bool2int(monsterSightKillable528190(a1))
}

var unitBanishCall5017F0 = func(unit *server.Object) {
	srv := GetServer()
	srv.S().BanishUnit5017F0(unit, server.UnitBanishRuntime5017F0{
		DelayedDelete: srv.DelayedDelete,
		SendPointFX:   srv.S().SendPointFX_522FF0,
	})
}

func Nox_xxx_banishUnit_5017F0(unit *server.Object) {
	unitBanishCall5017F0(unit)
}

var unitFollowCall5158C0 = func(unit, target *server.Object) {
	GetServer().S().UnitSetFollow5158C0(unit, target)
}

func unitFreezeGateRuntimeRef4E79B0() *uint32 {
	return memmap.PtrUint32(0x5D4594, 1567712)
}

func unitFreezeRuntime4E79C0(obj *server.Object, source uint32) byte {
	return unitFreezeNative4E79C0(obj, source, unitFreezeGateRuntimeRef4E79B0(), unitFreezeRuntimeDeps4E79C0())
}

func unitUnfreezeRuntime4E7A60(obj *server.Object, force uint32) byte {
	return unitUnfreezeNative4E7A60(obj, force, unitFreezeGateRuntimeRef4E79B0(), unitFreezeRuntimeDeps4E79C0())
}

func netReportPlayerStatusNative4D8270(obj *server.Object) int {
	return netReportPlayerStatusNativeWithSend4D8270(obj, func(playerInd byte, packet []byte) int {
		return GetServer().S().NetSendPacketXxx0(int(playerInd), packet, nil, 1)
	})
}

func unitFreezeRuntimeDeps4E79C0() unitFreezeNativeDeps4E79C0 {
	return unitFreezeNativeDeps4E79C0{
		reportStatus: func(obj *server.Object) byte {
			return byte(netReportPlayerStatusNative4D8270(obj))
		},
		setPlayerIdle: func(obj *server.Object) {
			Nox_xxx_playerSetState_4FA020(obj, server.PlayerState13)
		},
		raiseZero: func(obj *server.Object) {
			Nox_xxx_unitRaise_4E46F0(obj, 0)
		},
		resetPaths: func() {
			GetServer().S().AI.Paths.ResetPathCalculation_50B510()
		},
		pushIdle: func(obj *server.Object) byte {
			item := obj.MonsterPushAction(ai.ACTION_IDLE)
			return byte(uintptr(unsafe.Pointer(item)))
		},
		popAction: func(obj *server.Object) byte {
			return byte(obj.MonsterPopAction())
		},
	}
}

var unitIdleCall515820 = func(unit *server.Object) {
	GetServer().S().UnitIdle515820(unit)
}

func unitOrderRuntime533900() server.UnitOrderRuntime533900 {
	return server.UnitOrderRuntime533900{
		MonsterDefByType: Nox_xxx_monsterDefByTT_517560,
		Banish:           Nox_xxx_banishUnit_5017F0,
		Observe:          Nox_xxx_playerObserveMonster_4DDE80,
	}
}

var unitOrderCall533900 = func(owner, creature *server.Object, order uint32) {
	GetServer().S().OrderUnit533900(owner, creature, order, unitOrderRuntime533900())
}

func Nox_xxx_orderUnit_533900(owner, creature *server.Object, order uint32) {
	unitOrderCall533900(owner, creature, order)
}

func unitBecomePetRuntime4E7B00(owner, pet *server.Object) {
	s := GetServer().S()
	unitBecomePetNative4E7B00(owner, pet, unitPetRuntimeDeps4E7B00(s))
}

func unitBecomeEnemyRuntime4E7B60(owner, pet *server.Object) {
	s := GetServer().S()
	unitBecomeEnemyNative4E7B60(owner, pet, unitPetRuntimeDeps4E7B00(s))
}

// Nox_xxx_unitBecomePet_4E7B00 exposes the native-width implementation to
// script builtins without routing server.Object pointers through PE32 C code.
func Nox_xxx_unitBecomePet_4E7B00(owner, pet *server.Object) {
	unitBecomePetRuntime4E7B00(owner, pet)
}
