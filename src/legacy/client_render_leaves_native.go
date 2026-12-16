package legacy

/*
#include "GAME2_2.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

//export sub_476080
func sub_476080(wallRecord *C.uchar) C.int {
	wall := (*server.Wall)(unsafe.Pointer(wallRecord))
	return C.int(client.WallDepthForPlayer_476080(wall, localPlayerDrawable_852980()))
}

//export sub_47D380
func sub_47D380(a, b C.int) C.int {
	return C.int(bool2int(setHorizontalSpriteClip_47D380(int32(a), int32(b))))
}

//export sub_47DBC0
func sub_47DBC0() C.uchar { return C.uchar(InputMouseButtonCount47DBC0()) }

//export sub_47FCE0
func sub_47FCE0(descriptor *C.uint32_t, unused C.int) C.int {
	return C.int(registerDisplayMode_47FCE0((*uint32)(unsafe.Pointer(descriptor))))
}

func init() {
	renderVideoDescriptorIdentity = C.sub_47FCE0
	rgb565PackCallback_480250 = C.sub_480250
	rgb565UnpackCallback_480220 = C.sub_480220
}

//export sub_480220
func sub_480220(rgb *C.uint8_t, packed *C.uint8_t) *C.uint8_t {
	unpackRGB565ToBGR_480220((*[3]byte)(unsafe.Pointer(rgb)), (*[2]byte)(unsafe.Pointer(packed)))
	return packed
}

//export sub_480250
func sub_480250(rgb *C.uint8_t, packed *C.uint16_t) *C.uint16_t {
	packBGRToRGB565_480250((*[3]byte)(unsafe.Pointer(rgb)), (*[2]byte)(unsafe.Pointer(packed)))
	return packed
}

//export nox_xxx_setSomeFunc_48A210
func nox_xxx_setSomeFunc_48A210(callback unsafe.Pointer) unsafe.Pointer {
	SetDisplayModeCallback_48A210(callback)
	return callback
}
