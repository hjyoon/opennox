package legacy

/*
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "cgo_const.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func scriptCallbackQualifyExportCall542BF0(placementOrdinal, offsetX, offsetY int32) {
	C.sub_542BF0(C.int32_t(placementOrdinal), C.int32_t(offsetX), C.int32_t(offsetY))
}

func scriptCallbackQualifyNameExportCall5435C0(name string, placementOrdinal, offsetX, offsetY int32) (string, uintptr) {
	cname, freeName := alloc.CString(name)
	defer freeName()
	result := C.sub_5435C0(
		(*C.char)(unsafe.Pointer(cname)),
		C.int32_t(placementOrdinal), C.int32_t(offsetX), C.int32_t(offsetY),
	)
	return alloc.GoString((*byte)(unsafe.Pointer(result))), uintptr(unsafe.Pointer(cname))
}

func scriptObjectQualifyNameExportCall543620(name string, value int32) (string, uintptr) {
	cname, freeName := alloc.CString(name)
	defer freeName()
	result := C.sub_543620((*C.char)(unsafe.Pointer(cname)), C.int32_t(value))
	return alloc.GoString((*byte)(unsafe.Pointer(result))), uintptr(unsafe.Pointer(cname))
}

func scriptQualifierInput(name *C.nox_cgo_const_char) string {
	if name == nil {
		return "(null)"
	}
	return alloc.GoString((*byte)(unsafe.Pointer(name)))
}

//export sub_5435C0
func sub_5435C0(name *C.nox_cgo_const_char, placementOrdinal, offsetX, offsetY C.int32_t) *C.char {
	value := scriptNameWithQualifiers(scriptQualifierInput(name), int32(placementOrdinal), int32(offsetX), int32(offsetY))
	return (*C.char)(unsafe.Pointer(writeQualifiedScriptName(value, scriptCallbackNameLimit)))
}

//export sub_543620
func sub_543620(name *C.nox_cgo_const_char, value C.int32_t) *C.char {
	qualified := scriptNameWithQualifiers(scriptQualifierInput(name), int32(value))
	return (*C.char)(unsafe.Pointer(writeQualifiedScriptName(qualified, scriptObjectNameLimit)))
}

//export sub_542BF0
func sub_542BF0(placementOrdinal, offsetX, offsetY C.int32_t) *C.char {
	scriptCallbackQualifyCall542BF0(int32(placementOrdinal), int32(offsetX), int32(offsetY))
	return nil
}
