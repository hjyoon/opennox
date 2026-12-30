package legacy

/*
#include "GAME4_3.h"
#include "fist_collide_4eadf0.h"
#include "undead_killer_collide_4ebd40.h"
*/
import "C"

import "unsafe"

func init() {
	pendingCollisionRuntime537610.Fist = unsafe.Pointer(C.nox_xxx_collideFist_4EADF0)
	pendingCollisionRuntime537610.UndeadKiller = unsafe.Pointer(C.nox_xxx_collideUndeadKiller_4EBD40)
}

//export sub_537580
func sub_537580(o *nox_object_t) C.int {
	return C.int(pendingCollisionQueue537580.Contains(asObjectS(o)))
}

//export sub_537590
func sub_537590() C.int {
	return C.int(bool2int(pendingCollisionQueue537580.IsPendingCollisionQueueEmpty_537590()))
}

//export sub_5375A0
func sub_5375A0(o *nox_object_t) {
	pendingCollisionRemove5375A0(asObjectS(o))
}

//export nox_xxx_unitHasCollideOrUpdateFn_537610
func nox_xxx_unitHasCollideOrUpdateFn_537610(o *nox_object_t) C.char {
	return C.char(pendingCollisionEnqueue537610(asObjectS(o)))
}

//export sub_537700
func sub_537700() *nox_object_t {
	return asObjectC(PopPendingCollision_537700())
}

//export sub_537740
func sub_537740() *nox_object_t {
	return asObjectC(pendingCollisionQueue537580.FirstPendingCollision_537740())
}

//export sub_537750
func sub_537750(o *nox_object_t) C.uintptr_t {
	if o == nil {
		return 0
	}
	if next, known := pendingCollisionQueue537580.NextPendingCollision_537750(asObjectS(o)); known {
		return C.uintptr_t(uintptr(unsafe.Pointer(next)))
	}
	// Preserve an unowned object's raw PE32 link/sentinel as an integer. It is
	// never materialized as an invalid pointer on a Go stack.
	return C.uintptr_t(o.field_115)
}
