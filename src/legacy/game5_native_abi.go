package legacy

/*
#include "defs.h"
*/
import "C"

import "github.com/opennox/opennox/v1/server"

// Public ABI names share the restored Go handlers. No legacy body executes here.

//export sub_5485B0
func sub_5485B0(monster, candidate *nox_object_t) C.int { return sub_5485B0_go(monster, candidate) }

//export sub_5488B0
func sub_5488B0(door, circle *nox_object_t, moveCircle C.int) {
	sub_5488B0_go(door, circle, moveCircle)
}

//export sub_54A7D0
func sub_54A7D0(unit *nox_object_t) C.int { return nox_monster_die_callback_native(1, unit) }

//export sub_54A850
func sub_54A850(unit *nox_object_t) C.int {
	return C.int(server.UrchinShamanDie_54A850(asObjectS(unit), monsterDieCallbackRawRuntime54A7D0()))
}

//export sub_54A890
func sub_54A890(unit *nox_object_t) C.int {
	return C.int(server.ArcherDie_54A890(asObjectS(unit), monsterDieCallbackRawRuntime54A7D0()))
}

//export sub_54A900
func sub_54A900(unit *nox_object_t) C.int {
	return C.int(server.OgreDie_54A900(asObjectS(unit), monsterDieCallbackRawRuntime54A7D0()))
}

//export sub_54A950
func sub_54A950(unit *nox_object_t) C.int {
	return C.int(server.OgreWarlordDie_54A950(asObjectS(unit), monsterDieCallbackRawRuntime54A7D0()))
}

//export sub_54A990
func sub_54A990(center *C.float2, radius C.float, box *nox_object_t, normal *C.float2) C.double {
	return sub_54A990_go(center, radius, box, normal)
}

//export sub_54AD50
func sub_54AD50(circle, box *nox_object_t, moveBox C.int) {
	sub_54AD50_go(circle, box, moveBox)
}

//export sub_54CBD0
func sub_54CBD0(unit *nox_object_t) { nox_server_questPenalty_native_54CBD0(unit) }

//export sub_54CC40
func sub_54CC40(unit *nox_object_t) { nox_server_questLoseWeapon_native_54CC40(unit) }

//export sub_54CD30
func sub_54CD30(unit *nox_object_t) { nox_server_questLoseArmor_native_54CD30(unit) }

//export sub_54CE00
func sub_54CE00(unit *nox_object_t) { nox_server_questLoseSpell_native_54CE00(unit) }

//export sub_54CEE0
func sub_54CEE0(unit *nox_object_t) { nox_server_questLoseGuide_native_54CEE0(unit) }

//export sub_54CFB0
func sub_54CFB0(unit *nox_object_t) C.char { return nox_server_questLoseAbility_native_54CFB0(unit) }

//export sub_54D080
func sub_54D080(unit *nox_object_t) { nox_server_questLoseGems_native_54D080(unit) }

//export nox_xxx_collideTrigger_54FCD0
func nox_xxx_collideTrigger_54FCD0(trigger *nox_object_t, candidate *nox_object_t) {
	nox_xxx_collideTrigger_54FCD0_go(trigger, candidate)
}

//export sub_54FEF0
func sub_54FEF0(circle *nox_object_t) { sub_54FEF0_go(circle) }

//export sub_54FFC0
func sub_54FFC0(grid *C.int2, circle *nox_object_t) C.int { return sub_54FFC0_go(grid, circle) }

//export sub_550280
func sub_550280(tileOrigin *C.float2, minOffset, maxOffset C.float, clampMin, clampMax C.int, circleCenter, outNearest *C.float2) C.int {
	return sub_550280_go(tileOrigin, minOffset, maxOffset, clampMin, clampMax, circleCenter, outNearest)
}

//export sub_5502F0
func sub_5502F0(tileOrigin *C.float2, minOffset, maxOffset C.float, clampMin, clampMax C.int, circleCenter, outNearest *C.float2) C.int {
	return sub_5502F0_go(tileOrigin, minOffset, maxOffset, clampMin, clampMax, circleCenter, outNearest)
}

//export sub_550380
func sub_550380(wallDirection C.int, circle *nox_object_t, contact *C.float2) C.int {
	return sub_550380_go(wallDirection, circle, contact)
}

//export sub_5504B0
func sub_5504B0(box *nox_object_t) { sub_5504B0_go(box) }

//export nox_xxx_collisionCheckCircleCircle_550D00
func nox_xxx_collisionCheckCircleCircle_550D00(moving *nox_object_t, candidate *nox_object_t) {
	nox_xxx_collisionCheckCircleCircle_550D00_go(moving, candidate)
}

//export sub_550F80
func sub_550F80(firstBox, secondBox *nox_object_t) { sub_550F80_go(firstBox, secondBox) }

//export sub_551250
func sub_551250(door, box *nox_object_t, moveBox C.int) {
	sub_551250_go(door, box, moveBox)
}

//export sub_551AE0
func sub_551AE0(elevator, candidate *nox_object_t, candidateMoves C.int) {
	sub_551AE0_go(elevator, candidate, candidateMoves)
}

//export sub_551C40
func sub_551C40(shaft *nox_object_t, candidate *nox_object_t) { sub_551C40_go(shaft, candidate) }
