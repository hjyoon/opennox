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
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).skipMapgenConditionalToEnd_51E720())
}

//export sub_51E780
func sub_51E780(file *C.FILE) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).skipMapgenConditionalToElseOrEnd_51E780())
}

//export sub_51E670
func sub_51E670(file *C.FILE) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).dispatchMapgenConditionalToken_51E670())
}

//export nox_mapgenReadConditionNative_51E800
func nox_mapgenReadConditionNative_51E800(file *C.FILE, output *C.uint32_t) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).readCondition_51E800((*uint32)(unsafe.Pointer(output))))
}

//export sub_51E800
func sub_51E800(fileToken C.int, output *C.uint32_t) C.int {
	file := resolveMapgenPointer(uintptr(uint32(fileToken)))
	return C.int(legacyMapgenThemeReader(file).readCondition_51E800((*uint32)(unsafe.Pointer(output))))
}

//export nox_mapgenReadComparisonNative_51EAF0
func nox_mapgenReadComparisonNative_51EAF0(file *C.FILE, output *C.uint32_t) C.int {
	return C.int(legacyMapgenThemeReader(unsafe.Pointer(file)).readComparison((*uint32)(unsafe.Pointer(output))))
}

//export sub_51EAF0
func sub_51EAF0(fileToken C.int, output *C.uint32_t) C.int {
	file := resolveMapgenPointer(uintptr(uint32(fileToken)))
	return C.int(legacyMapgenThemeReader(file).readComparison((*uint32)(unsafe.Pointer(output))))
}
