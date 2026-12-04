package legacy

/*
#include "GAME1_1.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var _ [unsafe.Sizeof(C.int2{})]byte = [unsafe.Sizeof(rayPoint{})]byte{}

//export sub_4BEAD0
func sub_4BEAD0(a, b, c, d *C.int2, steps, thick C.int) {
	drawPlasmaCurve_4BEAD0((*rayPoint)(unsafe.Pointer(a)), (*rayPoint)(unsafe.Pointer(b)), (*rayPoint)(unsafe.Pointer(c)), (*rayPoint)(unsafe.Pointer(d)), int32(steps), int32(thick))
}

//export sub_4BEDE0
func sub_4BEDE0(a, b, c, d *C.int2, steps C.int, phase C.float, callback C.uintptr_t, arg unsafe.Pointer) {
	samplePlasmaSpline_4BEDE0(*(*rayPoint)(unsafe.Pointer(a)), *(*rayPoint)(unsafe.Pointer(b)), *(*rayPoint)(unsafe.Pointer(c)), *(*rayPoint)(unsafe.Pointer(d)), int32(steps), float32(phase), func(from, to *rayPoint) {
		ccall.CallVoidPtr3(unsafe.Pointer(uintptr(callback)), unsafe.Pointer(from), unsafe.Pointer(to), arg)
	})
}

//export sub_4BA670
func sub_4BA670(direction, x1, y1, x2, y2 C.int) {
	preparePlasmaPaths_4BA670(int32(direction), int32(x1), int32(y1), int32(x2), int32(y2))
}
