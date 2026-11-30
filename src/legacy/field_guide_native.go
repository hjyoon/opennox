package legacy

/*
#include "GAME1_1.h"
#include "cgo_const.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_loadGuides_427070
func nox_xxx_loadGuides_427070() C.int {
	return C.int(Nox_xxx_loadGuides_427070())
}

//export nox_xxx_guide_427010
func nox_xxx_guide_427010(name *C.nox_cgo_const_char) C.int {
	return C.int(server.RewardFieldGuideID4F0D20(GoString((*C.char)(unsafe.Pointer(name)))))
}

//export nox_xxx_guideNameByN_427230
func nox_xxx_guideNameByN_427230(id C.int) *C.char {
	if name := server.RewardFieldGuideName4F0D20(int(id)); name != "" {
		return internCStr(name)
	}
	return nil
}

//export nox_xxx_guiCreatureGetName_427240
func nox_xxx_guiCreatureGetName_427240(id C.int) *wchar2_t {
	if id > 0 && int(id) < len(fieldGuides) && fieldGuides[id].thingType != 0 {
		return (*wchar2_t)(unsafe.Pointer(fieldGuides[id].name))
	}
	return nil
}

//export nox_xxx_creatureIsCharmableByTT_4272B0
func nox_xxx_creatureIsCharmableByTT_4272B0(typ C.int) C.int {
	return C.int(creatureGuideIDFromType(uint32(typ)))
}

//export nox_xxx_guideGetDescById_4272E0
func nox_xxx_guideGetDescById_4272E0(id C.int) *wchar2_t {
	if id > 0 && int(id) < len(fieldGuides) {
		return (*wchar2_t)(unsafe.Pointer(fieldGuides[id].description))
	}
	return nil
}

//export nox_xxx_bookGetFirstCreMB_427300
func nox_xxx_bookGetFirstCreMB_427300() C.int {
	return nox_xxx_bookGetNextCre_427320(0)
}

//export nox_xxx_bookGetNextCre_427320
func nox_xxx_bookGetNextCre_427320(id C.int) C.int {
	for next := max(1, int64(id)+1); next < int64(len(fieldGuides)); next++ {
		if fieldGuides[next].thingType != 0 {
			return C.int(next)
		}
	}
	return 0
}

//export nox_xxx_bookGetCreatureImg_427400
func nox_xxx_bookGetCreatureImg_427400(id C.int) *nox_video_bag_image_t {
	if id > 0 && int(id) < len(fieldGuides) {
		return (*nox_video_bag_image_t)(fieldGuides[id].bookImage)
	}
	return nil
}

//export sub_427430
func sub_427430(id C.int) *nox_video_bag_image_t {
	if id > 0 && int(id) < len(fieldGuides) {
		return (*nox_video_bag_image_t)(fieldGuides[id].cageImage)
	}
	return nil
}

//export nox_xxx_guideGetUnitSize_427460
func nox_xxx_guideGetUnitSize_427460(id C.int) C.uchar {
	return C.uchar(fieldGuideUnitSize(int32(id)))
}
