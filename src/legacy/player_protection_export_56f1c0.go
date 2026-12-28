package legacy

/*
#include "GAME5_2.h"
*/
import "C"

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_56F1C0
func sub_56F1C0() C.int { return C.int(initializePlayerProtectionRecords_56F1C0()) }

//export nox_xxx_protect_56F240
func nox_xxx_protect_56F240() C.int { return C.int(nextPlayerProtectionMask_56F240()) }

//export sub_56F250
func sub_56F250() C.int { return C.int(insertReservedPlayerProtectionRecords_56F250()) }

//export nox_xxx_protectionCreateStructForInt_56F280
func nox_xxx_protectionCreateStructForInt_56F280(token, value C.int) C.int {
	return C.int(createPlayerProtectionRecord(uint32(token), uint32(value)))
}

//export sub_56F2F0
func sub_56F2F0(words *C.uint32_t) C.int {
	ptr := unsafe.Pointer(words)
	if ptr != nil {
		// The public insertion entry transfers the caller's CRT allocation.
		alloc.AdoptCAllocation(ptr, unsafe.Sizeof(playerProtectionRecord{}))
	}
	return C.int(insertPlayerProtectionRecord_56F2F0((*playerProtectionRecord)(ptr)))
}

//export sub_56F3B0
func sub_56F3B0() *C.uint32_t {
	ClearPlayerProtectionRecords_56F3B0()
	return nil
}

//export nox_xxx_protectionCreateInt_56F400
func nox_xxx_protectionCreateInt_56F400(value C.int) C.int {
	return C.int(createPlayerIntProtectionToken_56F400(int32(value)))
}

//export nox_xxx_protectionCreateStructForFloat_56F480
func nox_xxx_protectionCreateStructForFloat_56F480(token C.int, value C.float) C.int {
	return C.int(createPlayerProtectionRecord(uint32(token), math.Float32bits(float32(value))))
}

//export sub_56F4F0
func sub_56F4F0(token *C.int) C.int {
	result := removePlayerProtectionRecord_56F510(uint32(*token))
	if result != 0 {
		*token = 0
	}
	return C.int(result)
}

//export sub_56F510
func sub_56F510(token C.int) C.int { return C.int(removePlayerProtectionRecord_56F510(uint32(token))) }

//export sub_56F590
func sub_56F590(token C.int) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(findPlayerProtectionRecord_56F590(uint32(token))))
}

//export nox_xxx_protectData_56F5C0
func nox_xxx_protectData_56F5C0() C.int { return C.int(refreshPlayerProtectionRecords_56F5C0()) }

//export sub_56F6F0
func sub_56F6F0(index C.int) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(playerProtectionRecordAtIndex_56F6F0(int32(index))))
}

//export sub_56F720
func sub_56F720(first, second *C.int) {
	swapPlayerProtectionRecordWords_56F720((*[2]uint32)(unsafe.Pointer(first)), (*[2]uint32)(unsafe.Pointer(second)))
}

//export nox_xxx_unkDoubleSmth_56FE30
func nox_xxx_unkDoubleSmth_56FE30() float64 {
	return nextPlayerProtectionRandom_56FE30(playerProtectionRandomState(), playerProtectionRandomConstants())
}

//export sub_56FF00
func sub_56FF00(seed int32) { seedPlayerProtectionRandomState_56FF00(seed) }

//export sub_56FF80
func sub_56FF80(low, high int32) int32 { return playerProtectionRandomRange_56FF80(low, high) }
