package legacy

/*
#include "GAME5.h"
*/
import "C"

import "unsafe"

//export nox_xxx_loadMonsterBin_517010
func nox_xxx_loadMonsterBin_517010() C.int {
	return C.int(Nox_xxx_loadMonsterBin_517010())
}

//export nox_xxx_monsterListFree_5174F0
func nox_xxx_monsterListFree_5174F0() *C.uint32_t {
	nox_xxx_monsterListFree_5174F0_native()
	return nil
}

//export nox_xxx_monsterList_517520
func nox_xxx_monsterList_517520() C.int {
	return C.int(nox_xxx_monsterList_517520_native())
}

//export nox_xxx_monsterDefByTT_517560
func nox_xxx_monsterDefByTT_517560(typ C.int) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_monsterDefByTT_517560_native(int(typ)))
}

//export nox_xxx_gamedataGetFloat_419D40
func nox_xxx_gamedataGetFloat_419D40(k *C.char) C.double {
	key := GoString(k)
	val := C.double(GetServer().S().Balance.Float(key))
	return val
}

//export nox_xxx_gamedataGetFloatTable_419D70
func nox_xxx_gamedataGetFloatTable_419D70(k *C.char, i_cgo int32) C.double {
	i := int(i_cgo)
	key := GoString(k)
	val := C.double(GetServer().S().Balance.FloatInd(key, i))
	return val
}
