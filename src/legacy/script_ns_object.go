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
func nox_xxx_getObjectByScrName_4DA4F0(query *C.char) *nox_object_t {
	return asObjectC(GetServer().S().Objs.FindByScriptName(GoString(query)))
}

//export sub_4DA5C0
func sub_4DA5C0(root *nox_object_t, query *C.nox_cgo_const_char) *nox_object_t {
	return asObjectC(asObjectS(root).FindObjectByQualifiedScriptName_4DA5C0(GoStringP(unsafe.Pointer(query))))
}

//export sub_4DA660
func sub_4DA660(root *nox_object_t, query *C.nox_cgo_const_char) *nox_object_t {
	return asObjectC(asObjectS(root).FindObjectByUnqualifiedScriptName_4DA660(GoStringP(unsafe.Pointer(query))))
}
