package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_playerAttackSelectCandidateNative_5386A0
func nox_xxx_playerAttackSelectCandidateNative_5386A0(candidate, attacker *nox_object_t, distance *C.float, closest **nox_object_t) {
	if candidate == nil || attacker == nil || distance == nil || closest == nil || candidate == attacker {
		return
	}
	s := GetServer().S()
	chosen := asObjectS(*closest)
	server.PlayerAttackSelectCandidate5386A0(asObjectS(candidate), asObjectS(attacker), (*float32)(unsafe.Pointer(distance)), &chosen,
		playerAttackTargetRuntime5386A0(s))
	*closest = asObjectC(chosen)
}
