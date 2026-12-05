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
func nox_xxx_edgeDraw_480EF0(sprite *nox_video_bag_image_t, spriteScreenX, spriteScreenY C.int, startRGB, endRGB *C.int,
	bottomClipY, leftClipX, rightClipX, trimBottomRows, unused C.int,
) *C.int {
	return (*C.int)(drawGradientWallSprite_480EF0(noxrender.ImageHandle(unsafe.Pointer(sprite)), int32(spriteScreenX), int32(spriteScreenY),
		(*[3]uint32)(unsafe.Pointer(startRGB)), (*[3]uint32)(unsafe.Pointer(endRGB)),
		int32(bottomClipY), int32(leftClipX), int32(rightClipX), int32(trimBottomRows)))
}
