package legacy

/*
#include <stddef.h>
#include <stdlib.h>
#include "cgo_const.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func internCStr(s string) *C.char {
	p := alloc.InternCString(s)
	return (*C.char)(unsafe.Pointer(p))
}

func internWStr(s string) *wchar2_t {
	p := alloc.InternCString16(s)
	return (*wchar2_t)(unsafe.Pointer(p))
}

//export nox_strman_loadString_40F1D0
func nox_strman_loadString_40F1D0(name *C.nox_cgo_const_char, strOut **C.char, srcFile *C.nox_cgo_const_char, srcLine_cgo int32) *wchar2_t {
	if strOut != nil {
		*strOut = nil
		v, _ := GetServer().S().Strings().GetVariantInFile(strman.ID(GoString(name)), GoString(srcFile))
		*strOut = (*C.char)(unsafe.Pointer(DialogFileRef_40F2A9(v.Str2)))
		return internWStr(v.Str)
	}
	return (*wchar2_t)(unsafe.Pointer(loadLocalizedString(GoString(name), GoString(srcFile))))
}

//export nox_strman_get_lang_code
func nox_strman_get_lang_code() int32 {
	return int32(GetServer().S().Strings().Lang())
}
