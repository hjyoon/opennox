package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_mapGenFixCoords_4D3D90
func nox_xxx_mapGenFixCoords_4D3D90(input, output *C.float2) C.int {
	return C.int(bool2int(mapgenFixWorldCoords_4D3D90(
		(*mapgenWorldPoint)(unsafe.Pointer(input)), (*mapgenWorldPoint)(unsafe.Pointer(output)))))
}

//export sub_4D3E30
func sub_4D3E30(input, output *C.float2) C.int {
	return C.int(bool2int(mapgenInvertWorldCoords_4D3E30(
		(*mapgenWorldPoint)(unsafe.Pointer(input)), (*mapgenWorldPoint)(unsafe.Pointer(output)))))
}
