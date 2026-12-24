package legacy

/*
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "cgo_const.h"
*/
import "C"

import "unsafe"

//export nox_xxx_tileGetDefByName_51D4D0
func nox_xxx_tileGetDefByName_51D4D0(name *C.char) C.int {
	return C.int(selectMapgenTileByName_51D4D0((*byte)(unsafe.Pointer(name))))
}

//export nox_xxx_tileCheckImage_51D540
func nox_xxx_tileCheckImage_51D540(index C.int) C.int {
	return C.int(selectMapgenTile_51D540(int32(index)))
}

//export nox_xxx_tileCheckImageVari_51D570
func nox_xxx_tileCheckImageVari_51D570(variation C.int) C.int {
	return C.int(selectMapgenTileVariant_51D570(int32(variation)))
}

//export nox_xxx_tile_51D5C0
func nox_xxx_tile_51D5C0(mode C.int) C.int {
	return C.int(setMapgenVariantMode_51D5C0(int32(mode)))
}

//export sub_543FB0
func sub_543FB0(name *C.nox_cgo_const_char) C.int {
	return C.int(findMapgenFloorEdge_543FB0((*byte)(unsafe.Pointer(name)), nil))
}

//export sub_544020
func sub_544020(name *C.char) C.int {
	return C.int(selectMapgenFloorEdgeByName_544020((*byte)(unsafe.Pointer(name)), nil))
}

//export nox_xxx_tileCheckByte3_544070
func nox_xxx_tileCheckByte3_544070(index C.int) C.int {
	return C.int(selectMapgenFloorEdge_544070(int32(index), nil))
}

//export nox_xxx_tileCheckByte4_5440A0
func nox_xxx_tileCheckByte4_5440A0(variation C.int) C.int {
	return C.int(selectMapgenFloorEdgeVariant_5440A0(int32(variation), nil))
}
