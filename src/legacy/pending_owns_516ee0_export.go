package legacy

/*
#include <stdint.h>
*/
import "C"

//export nox_xxx_allocPendingOwnsArray_516EE0
func nox_xxx_allocPendingOwnsArray_516EE0() C.int {
	if pendingOwns516EE0.alloc() {
		return 1
	}
	return 0
}

//export sub_516F10
func sub_516F10() C.int {
	return C.int(pendingOwns516EE0.free())
}

//export sub_516F30
func sub_516F30() {
	pendingOwns516EE0.clear()
}

//export nox_xxx_pendingOwnAdd_native_516F90
func nox_xxx_pendingOwnAdd_native_516F90(ownerScriptID, ownedScriptID C.int) C.int {
	if pendingOwns516EE0.add(int32(ownerScriptID), int32(ownedScriptID)) {
		return 1
	}
	return 0
}

//export nox_server_pending_owner_result_516f90
func nox_server_pending_owner_result_516f90(ownerScriptID, ownedScriptID C.int) C.uintptr_t {
	return C.uintptr_t(nox_xxx_pendingOwnAdd_native_516F90(ownerScriptID, ownedScriptID))
}

//export sub_516FC0
func sub_516FC0() {
	resolvePendingOwnsRuntime516FC0()
}
