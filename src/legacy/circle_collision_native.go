package legacy

/*
#include "GAME5.h"
#include "GAME4_3.h"
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

//export sub_54A990_go
func sub_54A990_go(center *C.float2, radius C.float, box *nox_object_t, normal *C.float2) C.double {
	return C.double(server.CircleBoxGeometry54A990(*(*types.Pointf)(unsafe.Pointer(center)), float32(radius), asObjectS(box), (*types.Pointf)(unsafe.Pointer(normal)), func() types.Pointf { return circleCollisionDirection550D00(true) }))
}

//export sub_54AD50_go
func sub_54AD50_go(circle, box *nox_object_t, move C.int) {
	collideCircleWithBox(asObjectS(circle), asObjectS(box), int32(move))
}

//export nox_xxx_collisionCheckCircleCircle_550D00_go
func nox_xxx_collisionCheckCircleCircle_550D00_go(first, second *nox_object_t) {
	collideCircles(asObjectS(first), asObjectS(second))
}

//export sub_54FEF0_go
func sub_54FEF0_go(obj *nox_object_t) {
	collideCircleWithWall(asObjectS(obj))
}

//export sub_54FFC0_go
func sub_54FFC0_go(grid *C.int2, obj *nox_object_t) C.int {
	return C.int(bool2int(server.CircleWallAt54FFC0(image.Pt(int(grid.field_0), int(grid.field_4)), asObjectS(obj), circleWallRuntimeNative54FEF0())))
}

//export sub_550380_go
func sub_550380_go(_ C.int, obj *nox_object_t, point *C.float2) C.int {
	return C.int(bool2int(server.CircleWallResponse550380(asObjectS(obj), *(*types.Pointf)(unsafe.Pointer(point)), circleWallRuntimeNative54FEF0())))
}

func circleWallNearestNative550280(second bool, origin *C.float2, lo, hi C.float, allowLo, allowHi C.int, point, result *C.float2) C.int {
	return C.int(bool2int(server.CircleWallNearest550280(second, *(*types.Pointf)(unsafe.Pointer(origin)), float32(lo), float32(hi), int32(allowLo), int32(allowHi), *(*types.Pointf)(unsafe.Pointer(point)), (*types.Pointf)(unsafe.Pointer(result)))))
}

//export sub_550280_go
func sub_550280_go(origin *C.float2, lo, hi C.float, allowLo, allowHi C.int, point, result *C.float2) C.int {
	return circleWallNearestNative550280(false, origin, lo, hi, allowLo, allowHi, point, result)
}

//export sub_5502F0_go
func sub_5502F0_go(origin *C.float2, lo, hi C.float, allowLo, allowHi C.int, point, result *C.float2) C.int {
	return circleWallNearestNative550280(true, origin, lo, hi, allowLo, allowHi, point, result)
}
