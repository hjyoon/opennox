package legacy

/*
#include <stdbool.h>
*/
import "C"

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

//export nox_xxx_setGameFlags_40A4D0
func nox_xxx_setGameFlags_40A4D0(flags C.uint) {
	noxflags.SetGame(noxflags.GameFlag(flags))
}

//export nox_common_gameFlags_unset_40A540
func nox_common_gameFlags_unset_40A540(flags C.uint) {
	noxflags.UnsetGame(noxflags.GameFlag(flags))
}

//export nox_common_gameFlags_getVal_40A5B0
func nox_common_gameFlags_getVal_40A5B0() C.uint {
	return C.uint(noxflags.GetGame())
}

//export nox_common_gameFlags_check_40A5C0
func nox_common_gameFlags_check_40A5C0(flags C.uint) C.bool {
	return C.bool(noxflags.HasGame(noxflags.GameFlag(flags)))
}

//export nox_xxx_GetGameplayFlags_417D90
func nox_xxx_GetGameplayFlags_417D90() int32 {
	return int32(int(noxflags.GetGamePlay()))
}

//export nox_xxx_CheckGameplayFlags_417DA0
func nox_xxx_CheckGameplayFlags_417DA0(flags int32) C.bool {
	mask := int(flags)
	return C.bool(noxflags.HasGamePlay(noxflags.GameplayFlag(mask)))
}

//export nox_xxx_SetGameplayFlag_417D50
func nox_xxx_SetGameplayFlag_417D50(flags int32) {
	mask := int(flags)
	noxflags.SetGamePlay(noxflags.GameplayFlag(mask))
}

//export nox_xxx_UnsetGameplayFlags_417D70
func nox_xxx_UnsetGameplayFlags_417D70(flags int32) {
	mask := int(flags)
	noxflags.UnsetGamePlay(noxflags.GameplayFlag(mask))
}

//export nox_xxx_moveUpdateSpecial_517970
func nox_xxx_moveUpdateSpecial_517970(cunit *nox_object_t) {
	Nox_xxx_moveUpdateSpecial_517970(asObjectS(cunit))
}
