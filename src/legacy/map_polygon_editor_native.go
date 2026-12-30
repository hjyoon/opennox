package legacy

/*
#include "GAME1_1.h"
#include "GAME2_1.h"

*/
import "C"

import "unsafe"

//export sub_420E80
func sub_420E80(x, y, limit C.float) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(NearestMapPolygonVertex_420E80(float32(x), float32(y), float32(limit))))
}

//export sub_420DA0
func sub_420DA0(x, y C.float) *C.uint {
	return (*C.uint)(appendMapPolygonDraftVertex_420DA0(float32(x), float32(y)))
}

//export sub_421160
func sub_421160(raw unsafe.Pointer) C.int {
	resetMapPolygonFields_421160((*mapPolygonRecord)(raw))
	return 0
}

//export sub_4211D0
func sub_4211D0(raw unsafe.Pointer) C.int {
	loadMapPolygonEditorFields_4211D0((*mapPolygonRecord)(raw))
	return 0
}

//export sub_421230
func sub_421230() *C.uchar {
	return (*C.uchar)(unsafe.Pointer(newMapPolygon_421230()))
}

//export sub_4214D0
func sub_4214D0() { commitMapPolygonDraft_4214D0() }

//export nox_xxx_polygonDrawColor_421B80
func nox_xxx_polygonDrawColor_421B80() { UpdateCameraPolygonLightingAndAudio_421B80() }
