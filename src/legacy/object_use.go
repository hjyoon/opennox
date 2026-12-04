package legacy

/*
#include "GAME4_3.h"
*/
import "C"
import (
	"unsafe"
)

func Nox_call_objectType_parseUse_go(parse unsafe.Pointer, arguments string, useData unsafe.Pointer) int {
	text := CString(arguments)
	defer StrFree(text)
	return callObjectTypeParser(parse, text, useData)
}

//export nox_xxx_useMushroom_53ECE0
func nox_xxx_useMushroom_53ECE0(cobj1 *nox_object_t, cobj2 *nox_object_t) int32 {
	return int32(bool2int(Nox_xxx_useMushroom_53ECE0(asObjectS(cobj1), asObjectS(cobj2))))
}

//export nox_xxx_useCiderConfuse_53EF00
func nox_xxx_useCiderConfuse_53EF00(cobj1 *nox_object_t, cobj2 *nox_object_t) int32 {
	return int32(bool2int(Nox_xxx_useCiderConfuse_53EF00(asObjectS(cobj1), asObjectS(cobj2))))
}

//export nox_xxx_useEnchant_53ED60
func nox_xxx_useEnchant_53ED60(cobj1 *nox_object_t, cobj2 *nox_object_t) int32 {
	return int32(bool2int(Nox_xxx_useEnchant_53ED60(asObjectS(cobj1), asObjectS(cobj2))))
}

//export nox_xxx_useCast_53ED90
func nox_xxx_useCast_53ED90(cobj1 *nox_object_t, cobj2 *nox_object_t) int32 {
	return int32(bool2int(Nox_xxx_useCast_53ED90(asObjectS(cobj1), asObjectS(cobj2))))
}

//export nox_xxx_useConsume_53EE10
func nox_xxx_useConsume_53EE10(cobj1 *nox_object_t, cobj2 *nox_object_t) int32 {
	return int32(bool2int(Nox_xxx_useConsume_53EE10(asObjectS(cobj1), asObjectS(cobj2))))
}

//export nox_xxx_usePotion_53EF70
func nox_xxx_usePotion_53EF70(cobj1 *nox_object_t, cobj2 *nox_object_t) int32 {
	return int32(bool2int(Nox_xxx_usePotion_53EF70(asObjectS(cobj1), asObjectS(cobj2))))
}
