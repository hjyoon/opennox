package legacy

/*
#include "GAME2_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

//export nox_xxx_edgeDraw_480EF0
func nox_xxx_edgeDraw_480EF0(sprite *nox_video_bag_image_t, x, y C.int, startLight, endLight *C.int,
	bottom, left, right, trimBottom, unused C.int,
) *C.int {
	return (*C.int)(drawWallEdge_480EF0(noxrender.ImageHandle(unsafe.Pointer(sprite)), int32(x), int32(y),
		(*[3]uint32)(unsafe.Pointer(startLight)), (*[3]uint32)(unsafe.Pointer(endLight)),
		int32(bottom), int32(left), int32(right), int32(trimBottom)))
}
