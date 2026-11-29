package cfixture

/*
#include "GAME4_1.h"
#include "monster_look_at_5125a0.h"

_Static_assert(_Generic(&nox_xxx_monsterLookAt_5125A0,
	float* (*)(nox_object_t*, int): 1, default: 0), "monster look-at result ABI");
_Static_assert(_Generic(&sub_516F90,
	uint32_t* (*)(int, int): 1, default: 0), "pending owner result ABI");

static uintptr_t monster_look_at_result(nox_object_t* unit, int direction) {
	return (uintptr_t)nox_xxx_monsterLookAt_5125A0(unit, direction);
}

static uintptr_t pending_owner_result(int owner, int owned) {
	return (uintptr_t)sub_516F90(owner, owned);
}
*/
import "C"

import "unsafe"

func MonsterLookAtCResult5125A0(unit unsafe.Pointer, direction int32) uintptr {
	return uintptr(C.monster_look_at_result((*C.nox_object_t)(unit), C.int(direction)))
}

func PendingOwnerCResult516F90(owner, owned int32) uintptr {
	return uintptr(C.pending_owner_result(C.int(owner), C.int(owned)))
}
