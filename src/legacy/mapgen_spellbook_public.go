package legacy

/*
#include "GAME4_2.h"
#include "cgo_const.h"
*/
import "C"

import "unsafe"

//export nox_xxx_mapGenMakeSpellbook_5220E0
func nox_xxx_mapGenMakeSpellbook_5220E0(theme *C.uint8_t, name *C.nox_mapgen_spell_name_t) *nox_object_t {
	return asObjectC(makeMapgenSpellbook((*mapgenThemeRecord)(unsafe.Pointer(theme)), (*byte)(unsafe.Pointer(name))))
}

//export nox_xxx_mapGenFinishSpellbook_527DB0
func nox_xxx_mapGenFinishSpellbook_527DB0(unit *nox_object_t, id C.char) C.int {
	return C.int(bool2int(finishMapgenSpellbook(asObjectS(unit), byte(id))))
}
