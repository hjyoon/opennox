package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

func mapgenApplyFloorFill(_ C.int, token C.int, origin *C.float, dimensions *C.int, kind uint32) C.int {
	fill := mapgenResolveDecorFill(C.uint32_t(token))
	if fill == nil {
		return 0
	}
	size := (*[2]C.int)(unsafe.Pointer(dimensions))
	area := mapgenFloorFillArea{
		origin: *(*mapgenWorldPoint)(unsafe.Pointer(origin)),
		width:  int32(size[0]),
		height: int32(size[1]),
	}
	return C.int(mapgenPlaceFloorFill(fill, area, kind, nil))
}

//export sub_524950
func sub_524950(layer, token C.int, origin *C.float, dimensions *C.int) C.int {
	return mapgenApplyFloorFill(layer, token, origin, dimensions, mapgenFloorRectangle)
}

//export sub_5249C0
func sub_5249C0(layer, token C.int, origin *C.float, dimensions *C.int) C.int {
	return mapgenApplyFloorFill(layer, token, origin, dimensions, mapgenFloorBeveled)
}

//export sub_524B50
func sub_524B50(layer, token C.int, origin *C.float, dimensions *C.int) {
	mapgenApplyFloorFill(layer, token, origin, dimensions, mapgenFloorIrregular)
}
