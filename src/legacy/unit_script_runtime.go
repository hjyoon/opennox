package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

const (
	unitFreezeGateOffset_753174 = 1567712
)

func SetUnitFreezeGate_4E79B0(value uint32) uint32 {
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

func UnitBecomeEnemy_4E7B60(owner *server.Object, pet *server.Object) {
	unitBecomeEnemyRuntime4E7B60(owner, pet)
}

func Nox_xxx_monsterWalkTo_514110(unit *server.Object, x float32, y float32) {
	monsterWalkToCall514110(unit, x, y)
}

func Nox_xxx_monsterLookAt_5125A0(unit *server.Object, direction int) {
	monsterLookAtCall5125A0(unit, int32(direction))
}

func Nox_xxx_unitFreeze_4E79C0(unit *server.Object, source int) {
	unitFreezeRuntime4E79C0(unit, uint32(source))
}

func Nox_xxx_unitUnFreeze_4E7A60(unit *server.Object, force int) {
	unitUnfreezeRuntime4E7A60(unit, uint32(force))
}

func Nox_xxx_scriptMonsterRoam_512930(unit *server.Object) {
	monsterWanderCall512930(unit)
}

func Nox_xxx_unitIdle_515820(unit *server.Object) {
	unitIdleCall515820(unit)
}

func Nox_xxx_unitSetFollow_5158C0(unit *server.Object, target *server.Object) {
	unitFollowCall5158C0(unit, target)
}

// ObjectIsAliveForAI_528190 checks the health used by sight and hearing.
// GAME.EXE 00528190 (PE32 file offset 0x128190) accepts a health record with
// nonzero current health or a zero maximum.
func ObjectIsAliveForAI_528190(unit *server.Object) bool {
	if unit == nil {
		return false
	}
	return server.ObjectKillableNative528190(unit) != 0
}

func Nox_xxx_checkIsKillable_528190(unit *server.Object) int {
	return bool2int(ObjectIsAliveForAI_528190(unit))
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
	return memmap.PtrUint32(0x5D4594, unitFreezeGateOffset_753174)
}

func unitFreezeRuntime4E79C0(obj *server.Object, source uint32) byte {
	return unitFreezeNative4E79C0(obj, source, unitFreezeGateRuntimeRef4E79B0(), unitFreezeRuntimeDeps4E79C0())
}

func unitUnfreezeRuntime4E7A60(obj *server.Object, force uint32) byte {
	return unitUnfreezeNative4E7A60(obj, force, unitFreezeGateRuntimeRef4E79B0(), unitFreezeRuntimeDeps4E79C0())
}

func netReportPlayerStatusNative4D8270(obj *server.Object) int {
	return netReportPlayerStatusNativeWithSend4D8270(obj, func(playerInd byte, packet []byte) int {
		return GetServer().S().QueueUnsequencedImportantPacket_4E5420(int(playerInd), packet, nil, 1)
	})
}

func unitFreezeRuntimeDeps4E79C0() unitFreezeNativeDeps4E79C0 {
	return unitFreezeNativeDeps4E79C0{
		reportStatus: func(obj *server.Object) byte {
			return byte(netReportPlayerStatusNative4D8270(obj))
		},
		setPlayerIdle: func(obj *server.Object) {
			Nox_xxx_playerSetState_4FA020(obj, server.PlayerStateIdle)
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
		MonsterDefByType: MonsterDefinitionByType_517560,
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
