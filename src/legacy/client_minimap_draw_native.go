package legacy

/*
#include "GAME2_1.h"
*/
import "C"

//export nox_xxx_cliDrawMinimap_472600
func nox_xxx_cliDrawMinimap_472600(_ *C.nox_drawable, layer C.int) C.int {
	return C.int(drawClientMinimap(int32(layer)))
}
