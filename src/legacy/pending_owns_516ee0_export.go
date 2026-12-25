package legacy

/*
#include <stdint.h>
*/
import "C"

//export nox_xxx_allocPendingOwnsArray_516EE0
func nox_xxx_allocPendingOwnsArray_516EE0() C.int {
	return C.int(AllocPendingOwnership_516EE0())
}

//export sub_516F10
func sub_516F10() C.int {
	return C.int(mapOwnershipQueueForWorld(nil).Release_516F10())
}

//export sub_516F30
func sub_516F30() {
	ClearPendingOwnership_516F30()
}

//export nox_xxx_pendingOwnAdd_native_516F90
func nox_xxx_pendingOwnAdd_native_516F90(ownerScriptID, ownedScriptID C.int) C.int {
	if mapOwnershipQueueForWorld(nil).Enqueue_516F90(int32(ownerScriptID), int32(ownedScriptID)) {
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
	restoreMapObjectOwnership_516FC0(GetServer().S())
}
