package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "server__magic__plyrspel.h"


void nox_xxx_updateProjectile_53AC10(nox_object_t* a1);
void nox_xxx_updateDeathBall_53D080(nox_object_t* a1);
void nox_xxx_updateOneSecondDie_53CB60_go(nox_object_t* source);
void nox_xxx_updateExpire_53DB00_go(nox_object_t* source);
void nox_xxx___mkgmtime_538280(nox_object_t* a1);
_Static_assert(_Generic(&nox_xxx_warcryStunMonsters_539B90, void (*)(void*, void*): 1, default: 0),
	"Warcry uses the native map enumeration callback ABI");
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

var objectUpdateIDs = objectUpdateIdentities{
	Player:              C.nox_xxx_updatePlayer_4F8100,
	Projectile:          C.nox_xxx_updateProjectile_53AC10,
	SpellProjectile:     C.nox_xxx_spellFlyUpdate_53B940,
	AntiSpellProjectile: C.nox_xxx_updateAntiSpellProj_53BB00,
	Door:                C.nox_xxx_updateDoor_53AC50,
	Spark:               C.nox_xxx_updateSpark_53ADC0,
	ProjectileTrail:     C.nox_xxx_updateProjTrail_53AEC0,
	Push:                C.nox_xxx_updatePush_53B030,
	Trigger:             C.nox_xxx_updateTrigger_53B1B0,
	Toggle:              C.nox_xxx_updateToggle_53B060,
	Monster:             C.nox_xxx_unitUpdateMonster_50A5C0,
	LoopAndDamage:       C.sub_53B300,
	Elevator:            C.nox_xxx_updateElevator_53B5D0,
	ElevatorShaft:       C.nox_xxx_updateElevatorShaft_53B380,
	PhantomPlayer:       C.nox_xxx_updatePhantomPlayer_53B860,
	Obelisk:             C.nox_xxx_updateObelisk_53C580,
	Lifetime:            C.nox_xxx_updateLifetime_53B8F0,
	MagicMissile:        C.nox_xxx_updateMagicMissile_53BDA0,
	Pixie:               C.nox_xxx_updatePixie_53CD20,
	Skull:               C.nox_xxx_updateShootingTrap_54F9A0,
	Pentagram:           C.nox_xxx_updateTeleportPentagram_53BEF0,
	InvisiblePentagram:  C.nox_xxx_updateInvisiblePentagram_53C0C0,
	Switch:              C.nox_xxx_updateSwitch_53B320,
	Blow:                C.nox_xxx_updateBlow_53C160,
	Mover:               C.nox_xxx_unitUpdateMover_54F740,
	BlackPowderBarrel:   C.nox_xxx_updateBlackPowderBarrel_53C9A0,
	OneSecondDie:        C.nox_xxx_updateOneSecondDie_53CB60_go,
	WaterBarrel:         C.nox_xxx_updateWaterBarrel_53CB90,
	SelfDestruct:        C.nox_xxx_updateSelfDestruct_53CC90,
	BlackPowderBurn:     C.nox_xxx_updateBlackPowderBurn_53CCB0,
	DeathBall:           C.nox_xxx_updateDeathBall_53D080,
	DeathBallFragment:   C.nox_xxx_updateDeathBallFragment_53D220,
	Moonglow:            C.nox_xxx_updateMoonglow_53D270,
	SentryGlobe:         C.nox_xxx_updateSentryGlobe_510E60,
	Telekinesis:         C.nox_xxx_updateTelekinesis_53D330,
	Fist:                C.nox_xxx_updateFist_53D400,
	MeteorShower:        C.nox_xxx_updateMeteorShower_53D5A0,
	Meteor:              C.nox_xxx_meteorExplode_53D6E0,
	ToxicCloud:          C.nox_xxx_updateToxicCloud_53D850,
	SmallToxicCloud:     C.nox_xxx_updateSmallToxicCloud_53D960,
	Arachnaphobia:       C.nox_xxx_updateArachnaphobia_53DA60,
	Expire:              C.nox_xxx_updateExpire_53DB00_go,
	Break:               C.nox_xxx_updateBreak_53DB30,
	Open:                C.nox_xxx_updateOpen_53DBB0,
	BreakAndRemove:      C.nox_xxx_updateBreakAndRemove_53DC30,
	ChakramInMotion:     C.nox_xxx_updateChakramInMotion_53DCC0,
	Flag:                C.nox_xxx_updateFlag_53DDF0,
	TrapDoor:            C.nox_xxx_updateTrapDoor_53DE80,
	Ball:                C.nox_xxx_updateGameBall_53DF40,
	Crown:               C.nox_xxx_updateCrown_53E1D0,
	UndeadKiller:        C.nox_xxx_updateUndeadKiller_53E190,
	Harpoon:             C.nox_xxx_updateHarpoon_54F380,
	MonsterGenerator:    C.nox_xxx_updateMonsterGenerator_54E930,
	MonsterIdle:         C.nox_xxx___mkgmtime_538280,
}

// 189 native pointer slots plus one pointer-alignment unit on 64-bit targets.
// This includes the sixteen path-waypoint pointers at PE32 fields 75..90.
// The 32-bit layout remains the original 2200-byte GAME.EXE record.
const monsterUpdateDataNativeSize = 2200 + 190*(cgoABIPointerSize-4)

var _ = [1]struct{}{}[monsterUpdateDataNativeSize-unsafe.Sizeof(server.MonsterUpdateData{})]

// Twenty-one pointer/native-word slots widen in place. On 64-bit targets they
// also introduce three four-byte internal alignment gaps and four bytes of
// trailing alignment. The 32-bit record remains the original 556 bytes.
const playerUpdateDataNativeSize = 556 + 25*(cgoABIPointerSize-4)

var _ = [1]struct{}{}[playerUpdateDataNativeSize-unsafe.Sizeof(server.PlayerUpdateData{})]

//export nox_xxx_updatePlayer_4F8100
func nox_xxx_updatePlayer_4F8100(up *nox_object_t) { Nox_xxx_updatePlayer_4F8100(asObjectS(up)) }

//export nox_xxx_objectApplyForce_52DF80
func nox_xxx_objectApplyForce_52DF80(vec *C.float, obj *nox_object_t, force C.float) {
	applyForceExport52DF80(asObjectS(obj), unsafe.Pointer(vec), float32(force))
}

//export nox_xxx_updatePixie_53CD20
func nox_xxx_updatePixie_53CD20(cobj *nox_object_t) { Nox_xxx_updatePixie_53CD20(asObjectS(cobj)) }

//export nox_xxx_enemyAggro_5335D0
func nox_xxx_enemyAggro_5335D0(cobj *nox_object_t, r float32) *nox_object_t {
	return asObjectC(GetServer().S().EnemyAggroYyy(asObjectS(cobj), r))
}

//export sub_5336D0
func sub_5336D0(cobj *nox_object_t) C.double {
	return C.double(GetServer().S().Sub5336D0(asObjectS(cobj)))
}

//export nox_xxx_updatePlayerObserver_4E62F0
func nox_xxx_updatePlayerObserver_4E62F0(a1p *nox_object_t) {
	Nox_xxx_updatePlayerObserver_4E62F0(asObjectS(a1p))
}

//export nox_xxx_updateProjectile_53AC10
func nox_xxx_updateProjectile_53AC10(a1 *nox_object_t) {
	Nox_xxx_updateProjectile_53AC10(asObjectS(a1))
}

//export nox_xxx_updateDeathBall_53D080
func nox_xxx_updateDeathBall_53D080(a1 *nox_object_t) {
	Nox_xxx_updateDeathBall_53D080(asObjectS(a1))
}

func lifetimeUpdateExportCall53B8F0(source *server.Object) {
	C.nox_xxx_updateLifetime_53B8F0(asObjectC(source))
}

//export nox_xxx_updateLifetime_53B8F0
func nox_xxx_updateLifetime_53B8F0(source *nox_object_t) {
	lifetimeUpdateCall53B8F0(asObjectS(source))
}

func oneSecondDieUpdateExportCall53CB60(source *server.Object) {
	C.nox_xxx_updateOneSecondDie_53CB60_go(asObjectC(source))
}

//export nox_xxx_updateOneSecondDie_53CB60_go
func nox_xxx_updateOneSecondDie_53CB60_go(source *nox_object_t) {
	oneSecondDieUpdateCall53CB60(asObjectS(source))
}

func expireUpdateExportCall53DB00(source *server.Object) {
	C.nox_xxx_updateExpire_53DB00_go(asObjectC(source))
}

//export nox_xxx_updateExpire_53DB00_go
func nox_xxx_updateExpire_53DB00_go(source *nox_object_t) {
	expireUpdateCall53DB00(asObjectS(source))
}

//export nox_xxx___mkgmtime_538280
func nox_xxx___mkgmtime_538280(a1 *nox_object_t) {
	Nox_xxx___mkgmtime_538280(asObjectS(a1))
}

func Sub_4E4100() uint32 {
	return uint32(C.sub_4E4100())
}
func Nox_call_objectType_parseUpdate_go(a1 unsafe.Pointer, a2 string, a3 unsafe.Pointer) int {
	cstr := CString(a2)
	defer StrFree(cstr)
	return ccall.CallIntPtr2(a1, unsafe.Pointer(cstr), a3)
}

//export nox_server_playerCanMove_4F9BC0
func nox_server_playerCanMove_4F9BC0(unit *nox_object_t) C.int {
	return C.int(server.PlayerCanMove4F9BC0(asObjectS(unit)))
}

func Sub_4F9AB0(a1 *server.Object) int {
	return int(C.sub_4F9AB0(asObjectC(a1)))
}
func Nox_xxx_playerConfusedGetDirection_4F7A40(a1 *server.Object) server.Dir16 {
	return GetServer().S().PlayerConfusedDirection4F7A40(a1)
}

//export nox_server_playerCanAttack_4F9C40
func nox_server_playerCanAttack_4F9C40(unit *nox_object_t) C.int {
	return C.int(server.PlayerCanAttack4F9C40(asObjectS(unit)))
}

func playerAttackNativeData538960(unit *server.Object) int {
	if unit == nil {
		return 0
	}
	if unit.Class().Has(object.ClassMonster) && unit.MonsterClass().Has(object.MonsterNPC) {
		return playerAttackNativeNPCData538960(unit)
	}
	if !unit.Class().Has(object.ClassPlayer) {
		return 0
	}
	update := unit.UpdateDataPlayer()
	if update == nil || update.Player == nil {
		return 0
	}
	return playerMeleeUpdate538960(unit, update, update.Player)
}

func playerAttackNativeNPCData538960(unit *server.Object) int {
	update := unit.UpdateDataMonster()
	if update == nil {
		return 0
	}
	// GAME.EXE 005389BB reads byte +481, not DWORD field index 481.
	// This same native byte is sent in complex NPC animation packets.
	storedFrame := update.Field120_1
	originalAnimation := uint8(update.Field517)
	storedAnimation := originalAnimation
	result := npcMeleeUpdate538960(unit, unit.NPCEquippedWeapon538960(), update.WeaponEquipFlags,
		storedFrame, storedAnimation, &storedFrame, &storedAnimation)
	update.Field120_1 = storedFrame
	if storedAnimation != originalAnimation {
		update.Field517 = update.Field517&^0xff | uint32(storedAnimation)
	}
	return result
}

//export nox_xxx_playerAttackNPCUseWeaponNative_538960
func nox_xxx_playerAttackNPCUseWeaponNative_538960(owner, weapon *nox_object_t) C.int {
	return C.int(GetServer().S().UseByNetCode53F8E0(asObjectS(owner), asObjectS(weapon)))
}

func playerAttackNativeEntry538960(unit *server.Object) int {
	return int(C.nox_xxx_playerAttack_538960(asObjectC(unit)))
}

//export nox_xxx_playerAttack_538960
func nox_xxx_playerAttack_538960(unit *nox_object_t) C.int {
	return C.int(playerAttackNativeData538960(asObjectS(unit)))
}

func playerAttackWarcryStunnable538960(target *server.Object) bool {
	return target != nil &&
		target.Class().Has(object.ClassMonster) &&
		target.MonsterClass().Has(object.MonsterWarcryStun) &&
		!target.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
}

func playerAttackWarcryStun539B90(target, source *server.Object, apply func(*server.Object, int32, int16, int8)) {
	if source != nil && playerAttackWarcryStunnable538960(target) {
		apply(target, int32(server.ENCHANT_HELD), 90, 3)
	}
}

//export nox_xxx_warcryStunMonsters_539B90
func nox_xxx_warcryStunMonsters_539B90(target, source unsafe.Pointer) {
	playerAttackWarcryStun539B90((*server.Object)(target), (*server.Object)(source), buffApplyExportImpl4FF380)
}

func playerAttackWarcryStunCallC539B90(target, source *server.Object) {
	C.nox_xxx_warcryStunMonsters_539B90(unsafe.Pointer(target), unsafe.Pointer(source))
}

func playerAttackWarcryNative538960(unit *server.Object) {
	if unit == nil {
		return
	}
	srv := GetServer().S()
	pos := unit.Pos()
	srv.Nox_xxx_earthquakeSend_4D9110(pos, 15)
	srv.Map.EachObjInCircle(pos, 300, func(target *server.Object) bool {
		playerAttackWarcryStun539B90(target, unit, buffApplyLegacy4FF380)
		return true
	})
	Nox_xxx_castCounterSpell_52BBB0(spell.SPELL_COUNTERSPELL, unit, unit, unit, nil, 0)
}

//export nox_xxx_playerAttackWarcryNative_538960
func nox_xxx_playerAttackWarcryNative_538960(unit *nox_object_t) {
	playerAttackWarcryNative538960(asObjectS(unit))
}

func playerAttackBerserkNative538960(unit *server.Object) {
	if unit == nil {
		return
	}
	speed := float64(unit.SpeedBase) * 6.0
	cosine, sine := server.SinCosDir(byte(unit.Direction1))
	unit.SpeedCur = float32(speed)
	unit.ForceVec.X = float32(speed*float64(cosine) + float64(unit.ForceVec.X))
	unit.ForceVec.Y = float32(speed*float64(sine) + float64(unit.ForceVec.Y))
}

//export nox_xxx_playerAttackBerserkNative_538960
func nox_xxx_playerAttackBerserkNative_538960(unit *nox_object_t) {
	playerAttackBerserkNative538960(asObjectS(unit))
}

//export nox_xxx_playerAttackNative_538960
func nox_xxx_playerAttackNative_538960(unit *nox_object_t) C.int {
	return C.int(playerAttackNativeData538960(asObjectS(unit)))
}

func Nox_xxx_playerAttack_538960(a1 *server.Object) int {
	return playerAttackNativeData538960(a1)
}

func Sub_4F9A80(a1 *server.Object) int {
	return int(C.sub_4F9A80(asObjectC(a1)))
}
func Nox_xxx_monsterTestBlockShield_533E70(a1 *server.Object) int {
	return monsterTestBlockShield533E70(a1)
}
func Nox_common_mapPlrActionToStateId_4FA2B0(a1 *server.Object) int {
	return int(GetServer().S().PlayerActionState4FA2B0(a1))
}

func Nox_xxx_checkWinkFlags_4F7DF0(a1 *server.Object) int {
	return int(winkGameBallReleaseCall4F7DF0(a1))
}

func playerScheduledSpellRuntime4FB0E0(s *server.Server) server.PlayerScheduledSpellRuntime4FB0E0 {
	return server.PlayerScheduledSpellRuntime4FB0E0{
		InformText: func(index ntype.PlayerInd, code byte, value int) {
			s.NetInformTextMsg(index, code, value)
		},
		AudioEvent: func(id sound.ID, unit *server.Object, kind int, code uint32) {
			s.Audio.EventObj(id, unit, kind, code)
		},
		CastSpell: func(id spell.ID, unit *server.Object, arg *server.SpellAcceptArg) {
			Nox_xxx_castSpellByUser_4FDD20(int32(id), unit, arg)
		},
	}
}

func playerDoScheduledSpellLegacy4FB0E0(unit, target *server.Object) int32 {
	s := GetServer().S()
	return s.PlayerDoScheduledSpell4FB0E0(unit, target, playerScheduledSpellRuntime4FB0E0(s))
}

func playerDoScheduledSpellQueueLegacy4FB1D0(unit, target *server.Object) int32 {
	s := GetServer().S()
	return s.PlayerDoScheduledSpellQueue4FB1D0(unit, target, playerScheduledSpellRuntime4FB0E0(s))
}

func Nox_xxx_playerDoSchedSpell_4FB0E0(a1 *server.Object, a2 *server.Object) {
	playerDoScheduledSpellLegacy4FB0E0(a1, a2)
}
func Nox_xxx_playerDoSchedSpellQueue_4FB1D0(a1 *server.Object, a2 *server.Object) {
	playerDoScheduledSpellQueueLegacy4FB1D0(a1, a2)
}

func Sub_4D79C0(a1 *server.Object) {
	questPlayerStateRemove4D79C0(a1)
}
