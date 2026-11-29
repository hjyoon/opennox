package legacy

/*
#include "GAME4_3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func wandParserNativeTokens(args *C.char) func() string {
	return func() string {
		token, rest := nextCollideSpaceToken(args)
		args = rest
		return token
	}
}

//export sub_5361B0
func sub_5361B0(args *C.char, output unsafe.Pointer) C.int {
	return C.int(bool2int(parseWandCast5361B0(wandParserNativeTokens(args), (*server.WandUseData)(output))))
}

//export sub_536260
func sub_536260(args *C.char, output unsafe.Pointer) C.int {
	return C.int(bool2int(parseWandUse536260(wandParserNativeTokens(args), (*server.WandUseData)(output))))
}

//export nox_xxx_spellTurnUndeadUpdate_531410
func nox_xxx_spellTurnUndeadUpdate_531410() C.int {
	return 0
}

//export nox_xxx_unitIsMimic_534840
func nox_xxx_unitIsMimic_534840(unit *nox_object_t) C.int {
	cache := memmap.PtrUint32(0x5D4594, 2488524)
	if *cache == 0 {
		*cache = uint32(GetServer().S().Types.IndByID("Mimic"))
	}
	return C.int(bool2int(uint32(unit.typ_ind) == *cache))
}

//export sub_536B40
func sub_536B40(args *C.char, output unsafe.Pointer) C.int {
	parseObjectDeathText(GoString(args), (*server.CreateSpawnObjectDeathData54E010)(output))
	return 1
}

//export sub_5364E0
func sub_5364E0(args *C.char, output unsafe.Pointer) C.int {
	parseUpdateSkull((*byte)(unsafe.Pointer(args)), (*server.SkullUpdateData)(unsafe.Pointer(output)))
	return 1
}

//export sub_536550
func sub_536550(args *C.char, output *C.uint32_t) C.int {
	parseUpdatePush((*byte)(unsafe.Pointer(args)), (*server.PushUpdateData53B030)(unsafe.Pointer(output)))
	return 1
}

//export sub_536580
func sub_536580(args *C.char, output *C.int32_t) C.int {
	parseUpdateLoopDamage((*byte)(unsafe.Pointer(args)), (*[3]int32)(unsafe.Pointer(output)))
	return 1
}

//export sub_5365B0
func sub_5365B0(args *C.char, output unsafe.Pointer) C.int {
	parseUpdateTrigger((*byte)(unsafe.Pointer(args)), (*server.TriggerUpdateData)(unsafe.Pointer(output)))
	return 1
}

//export sub_536600
func sub_536600(args *C.char, output *C.int32_t) C.int {
	parseUpdateLifetime((*byte)(unsafe.Pointer(args)), (*int32)(unsafe.Pointer(output)))
	return 1
}
