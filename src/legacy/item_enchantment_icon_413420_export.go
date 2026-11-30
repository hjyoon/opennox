package legacy

/*
#include "GAME1.h"
#include "GAME1_2.h"
*/
import "C"

import (
	"unsafe"
)

//export sub_413420
func sub_413420(flag C.char) *nox_video_bag_image_t {
	return (*nox_video_bag_image_t)(itemEnchantmentIconCall413420(byte(flag)))
}

func itemEnchantmentIconCEntry413420(flag byte) unsafe.Pointer {
	return unsafe.Pointer(C.sub_413420(C.char(flag)))
}
