package legacy

/*
#include "GAME2_2.h"
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

//export nox_xxx_edgeDraw_480EF0
func nox_xxx_edgeDraw_480EF0(sprite *nox_video_bag_image_t, spriteScreenX, spriteScreenY C.int, startRGB, endRGB *C.int,
	bottomClipY, leftClipX, rightClipX, trimBottomRows, unused C.int,
) *C.int {
	if sprite == nil {
		return nil
	}
	img := GetClient().R2().GetBag().AsImage(noxrender.ImageHandle(unsafe.Pointer(sprite)))
	if img.Type()&wallSpriteImageTypeMask != wallSpriteGradientImageType {
		return (*C.int)(unsafe.Pointer(sprite))
	}
	data := img.Pixdata()
	if len(data) == 0 {
		return nil
	}
	drawGradientWallSprite_480EF0(data, image.Pt(int(spriteScreenX), int(spriteScreenY)),
		(*[3]uint32)(unsafe.Pointer(startRGB)), (*[3]uint32)(unsafe.Pointer(endRGB)),
		int32(bottomClipY), int32(leftClipX), int32(rightClipX), int32(trimBottomRows))
	return (*C.int)(unsafe.Pointer(&data[0]))
}
