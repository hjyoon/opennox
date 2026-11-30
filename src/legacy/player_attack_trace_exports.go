package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var publicAttackTrace538330 server.PlayerAttackTraceState538330

//export nox_xxx_playerTraceAttack_538330
func nox_xxx_playerTraceAttack_538330(attacker *nox_object_t, info *C.nox_player_attack_info_native_t) C.int {
	if attacker == nil || info == nil {
		return 0
	}
	attack := (*server.PlayerAttackData538330)(unsafe.Pointer(info))
	return C.int(publicAttackTrace538330.Trace(asObjectS(attacker), attack, playerAttackTraceRuntime538330()))
}

//export nox_xxx_playerTraceAttackNative_538330
func nox_xxx_playerTraceAttackNative_538330(attacker *nox_object_t, info *C.nox_player_attack_info_native_t) C.int {
	if attacker == nil || info == nil {
		return 0
	}
	attack := (*server.PlayerAttackData538330)(unsafe.Pointer(info))
	var state server.PlayerAttackTraceState538330
	return C.int(state.Trace(asObjectS(attacker), attack, playerAttackTraceRuntime538330()))
}

//export sub_538510
func sub_538510(candidate *nox_object_t, info *C.nox_player_attack_info_native_t) {
	if candidate == nil || info == nil {
		return
	}
	attack := (*server.PlayerAttackData538330)(unsafe.Pointer(info))
	publicAttackTrace538330.Hit(asObjectS(candidate), attack, playerAttackTraceRuntime538330())
}

//export sub_5386A0
func sub_5386A0(candidate, attacker *nox_object_t) {
	if candidate == nil || attacker == nil || candidate == attacker {
		return
	}
	publicAttackTrace538330.Select(asObjectS(candidate), asObjectS(attacker), playerAttackTargetRuntime5386A0(GetServer().S()))
}
