package legacy

/*
#include "GAME4_2.h"
#include "mapgen_theme_native.h"
*/
import "C"

import "unsafe"

func mapgenThemeTokenBuffer() *C.uint8_t {
	return (*C.uint8_t)(unsafe.Pointer(mapgenTokenScratch()))
}

//export sub_51E720
func sub_51E720(file *C.FILE) C.int {
	return C.int(mapgenSkipConditional(unsafe.Pointer(file), false))
}

//export sub_51E780
func sub_51E780(file *C.FILE) C.int {
	return C.int(mapgenSkipConditional(unsafe.Pointer(file), true))
}

//export sub_51E670
func sub_51E670(file *C.FILE) C.int { return C.int(mapgenReadDirective(unsafe.Pointer(file))) }

//export nox_mapgenReadConditionNative_51E800
func nox_mapgenReadConditionNative_51E800(file *C.FILE, output *C.uint32_t) C.int {
	return C.int(mapgenReadCondition(unsafe.Pointer(file), (*uint32)(unsafe.Pointer(output))))
}

//export sub_51E800
func sub_51E800(fileToken C.int, output *C.uint32_t) C.int {
	file := resolveMapgenPointer(uintptr(uint32(fileToken)))
	return C.int(mapgenReadCondition(file, (*uint32)(unsafe.Pointer(output))))
}

//export nox_mapgenReadComparisonNative_51EAF0
func nox_mapgenReadComparisonNative_51EAF0(file *C.FILE, output *C.uint32_t) C.int {
	return C.int(mapgenReadComparison(unsafe.Pointer(file), (*uint32)(unsafe.Pointer(output))))
}

//export sub_51EAF0
func sub_51EAF0(fileToken C.int, output *C.uint32_t) C.int {
	file := resolveMapgenPointer(uintptr(uint32(fileToken)))
	return C.int(mapgenReadComparison(file, (*uint32)(unsafe.Pointer(output))))
}
