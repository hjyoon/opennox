package legacy

/*
#include "GAME3_2.h"
#include "cgo_const.h"
#include "script_raise_zombie_516d00.h"

int nox_xxx_playDialogFile_44D900(unsigned char* a1, int a2);
int sub_467B00(int type_id, int amount);
*/
import "C"
import (
	"unsafe"
)

//export nox_xxx_getObjectByScrName_4DA4F0
func nox_xxx_getObjectByScrName_4DA4F0(name *C.char) *nox_object_t {
	return asObjectC(GetServer().S().Objs.FindByScriptName(GoString(name)))
}

//export sub_4DA5C0
func sub_4DA5C0(obj *nox_object_t, name *C.nox_cgo_const_char) *nox_object_t {
	return asObjectC(asObjectS(obj).FindByScriptName(GoStringP(unsafe.Pointer(name)), true))
}

//export sub_4DA660
func sub_4DA660(obj *nox_object_t, name *C.nox_cgo_const_char) *nox_object_t {
	return asObjectC(asObjectS(obj).FindByScriptName(GoStringP(unsafe.Pointer(name)), false))
}
