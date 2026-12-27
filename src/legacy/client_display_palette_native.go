package legacy

/*
#include "GAME1_2.h"
#include "GAME2_3.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_48C580
func sub_48C580(colors *C.pixel8888, count C.int) {
	if count > 0 {
		sortDisplayPaletteColors_48C580(unsafe.Slice((*[4]byte)(unsafe.Pointer(colors)), int(count)))
	}
}

//export sub_435040
func sub_435040() { RebuildSortedRenderPalette_435040() }

//export sub_435120
func sub_435120(dst, src unsafe.Pointer) { ExpandRenderPaletteRGB_435120(dst, src) }

//export sub_435150
func sub_435150(dst *C.uint8_t, src *C.char) {
	PackRenderPaletteRGB_435150(unsafe.Pointer(dst), unsafe.Pointer(src))
}
