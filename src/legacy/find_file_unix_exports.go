//go:build !windows

package legacy

/*
#include "windows_compat.h"
#include "cgo_const.h"
*/
import "C"

import "unsafe"

var (
	_ [C.sizeof_WIN32_FIND_DATAA - unsafe.Sizeof(WIN32_FIND_DATAA{})]struct{}
	_ [unsafe.Sizeof(WIN32_FIND_DATAA{}) - C.sizeof_WIN32_FIND_DATAA]struct{}
	_ [unsafe.Offsetof(C.WIN32_FIND_DATAA{}.cFileName) - unsafe.Offsetof(WIN32_FIND_DATAA{}.cFileName)]struct{}
	_ [unsafe.Offsetof(WIN32_FIND_DATAA{}.cFileName) - unsafe.Offsetof(C.WIN32_FIND_DATAA{}.cFileName)]struct{}
)

//export compatFindFirstFileA
func compatFindFirstFileA(pattern *C.nox_cgo_const_char, entry *C.WIN32_FIND_DATAA) C.HANDLE {
	return C.HANDLE(FindFirstFileA((*byte)(unsafe.Pointer(pattern)), (*WIN32_FIND_DATAA)(unsafe.Pointer(entry))))
}

//export compatFindNextFileA
func compatFindNextFileA(handle C.HANDLE, entry *C.WIN32_FIND_DATAA) C.int {
	return C.int(FindNextFileA(uintptr(handle), (*WIN32_FIND_DATAA)(unsafe.Pointer(entry))))
}

//export compatFindClose
func compatFindClose(handle C.HANDLE) C.int {
	return C.int(closeFileSearch(uintptr(handle)))
}
