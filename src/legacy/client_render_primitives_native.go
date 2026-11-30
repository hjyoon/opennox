package legacy

/*
#include "GAME2_3.h"
#include "common/alloc/classes/alloc_class.h"
#include <stdlib.h>

*/
import "C"

import (
	"encoding/binary"
	"unsafe"
)

//export sub_49AEA0
func sub_49AEA0() C.int {
	if pool := legacyPointers.pixelSpanAllocator; pool != nil {
		nox_free_alloc_class((*C.nox_alloc_class)(pool))
		legacyPointers.pixelSpanAllocator = nil
	}
	if pixels := legacyPointers.pixelSpanBuffer; pixels != nil {
		C.free(pixels)
		legacyPointers.pixelSpanBuffer = nil
	}
	return 1
}

//export sub_49CD30
func sub_49CD30(x, y, width, height, color, level C.int) {
	drawGlowRect(int32(x), int32(y), int32(width), int32(height), int32(color), int32(level))
}

//export sub_49D1C0
func sub_49D1C0(dst unsafe.Pointer, color, size C.int) C.int {
	fillPixelWords(dst, uint32(color), int32(size))
	return 0
}

//export sub_49E3C0
func sub_49E3C0(dst *C.uint32_t, color C.int, size C.uint) {
	fillPixelWords(unsafe.Pointer(dst), uint32(color), int32(size))
}

func fillPixelWords(dst unsafe.Pointer, color uint32, size int32) {
	if size <= 0 {
		return
	}
	pixels := unsafe.Slice((*byte)(dst), int(size))
	for len(pixels) >= 4 {
		binary.LittleEndian.PutUint32(pixels, color)
		pixels = pixels[4:]
	}
	if len(pixels) >= 2 {
		binary.LittleEndian.PutUint16(pixels, uint16(color))
	}
}
