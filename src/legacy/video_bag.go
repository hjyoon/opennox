package legacy

/*
#include "defs.h"
#include "cgo_const.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

type nox_video_bag_image_t = C.nox_video_bag_image_t

func asImageH(p *nox_video_bag_image_t) noxrender.ImageHandle {
	return noxrender.ImageHandle(unsafe.Pointer(p))
}

func asImage(p *nox_video_bag_image_t) *noxrender.Image {
	return GetClient().R2().GetBag().AsImage(asImageH(p))
}

func asImageRef(p *nox_things_imageRef_t) *ImageRef {
	return AsImageRefP(unsafe.Pointer(p))
}

type nox_things_imageRef_t = C.nox_things_imageRef_t

//export nox_video_bag_image_type
func nox_video_bag_image_type(img *nox_video_bag_image_t) int32 {
	return int32(asImage(img).Type())
}

//export nox_xxx_readImgMB_42FAA0
func nox_xxx_readImgMB_42FAA0(imageIndex C.int, externalType C.char, externalName *C.char) *nox_video_bag_image_t {
	return (*nox_video_bag_image_t)(GetClient().R2().GetBag().ImageRef(int(imageIndex), byte(externalType), GoString(externalName)).C())
}

//export nox_xxx_gLoadImg_42F970
func nox_xxx_gLoadImg_42F970(name *C.nox_cgo_const_char) *nox_video_bag_image_t {
	if name == nil {
		return nil
	}
	return loadImageHandle(GoString(name))
}

func loadImageHandle(name string) *nox_video_bag_image_t {
	return (*nox_video_bag_image_t)(Nox_xxx_gLoadImg(name).C())
}

//export nox_xxx_gLoadAnim_42FA20
func nox_xxx_gLoadAnim_42FA20(name *C.char) *nox_things_imageRef_t {
	if name == nil {
		return nil
	}
	return (*nox_things_imageRef_t)(Nox_xxx_gLoadAnim(GoString(name)).C())
}
