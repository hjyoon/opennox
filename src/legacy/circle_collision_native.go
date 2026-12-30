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
	return C.double(server.CircleBoxGeometry54A990(*(*types.Pointf)(unsafe.Pointer(center)), float32(radius), asObjectS(box), (*types.Pointf)(unsafe.Pointer(normal)), func() types.Pointf { return circleCollisionDirection550D00(true, nil) }))
}

//export sub_54AD50_go
func sub_54AD50_go(circle, box *nox_object_t, moveBox C.int) {
	collideCircleWithBox(asObjectS(circle), asObjectS(box), int32(moveBox), nil)
}

//export nox_xxx_collisionCheckCircleCircle_550D00_go
func nox_xxx_collisionCheckCircleCircle_550D00_go(moving, candidate *nox_object_t) {
	collideCircles(asObjectS(moving), asObjectS(candidate), nil)
}

//export sub_54FEF0_go
func sub_54FEF0_go(circle *nox_object_t) {
	collideCircleWithWall(asObjectS(circle), nil)
}

//export sub_54FFC0_go
func sub_54FFC0_go(grid *C.int2, circle *nox_object_t) C.int {
	return C.int(bool2int(server.CircleWallAt54FFC0(image.Pt(int(grid.field_0), int(grid.field_4)), asObjectS(circle), circleWallRuntimeNative54FEF0(nil))))
}

//export sub_550380_go
func sub_550380_go(_ C.int, circle *nox_object_t, contact *C.float2) C.int {
	return C.int(bool2int(server.CircleWallResponse550380(asObjectS(circle), *(*types.Pointf)(unsafe.Pointer(contact)), circleWallRuntimeNative54FEF0(nil))))
}

func circleWallNearestNative550280(negativeSlope bool, tileOrigin *C.float2, minOffset, maxOffset C.float, clampMin, clampMax C.int, circleCenter, outNearest *C.float2) C.int {
	return C.int(bool2int(server.NearestPointOnWallDiagonal_550280_5502F0(
		negativeSlope,
		*(*types.Pointf)(unsafe.Pointer(tileOrigin)),
		float32(minOffset), float32(maxOffset),
		int32(clampMin), int32(clampMax),
		*(*types.Pointf)(unsafe.Pointer(circleCenter)),
		(*types.Pointf)(unsafe.Pointer(outNearest)),
	)))
}

//export sub_550280_go
func sub_550280_go(tileOrigin *C.float2, minOffset, maxOffset C.float, clampMin, clampMax C.int, circleCenter, outNearest *C.float2) C.int {
	return circleWallNearestNative550280(false, tileOrigin, minOffset, maxOffset, clampMin, clampMax, circleCenter, outNearest)
}

//export sub_5502F0_go
func sub_5502F0_go(tileOrigin *C.float2, minOffset, maxOffset C.float, clampMin, clampMax C.int, circleCenter, outNearest *C.float2) C.int {
	return circleWallNearestNative550280(true, tileOrigin, minOffset, maxOffset, clampMin, clampMax, circleCenter, outNearest)
}
