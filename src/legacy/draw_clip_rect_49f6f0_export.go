package legacy

/*
#include "defs.h"
*/
import "C"

func currentDrawClipRect(x, y, w, h C.int) C.int {
	return C.int(applyCurrentRenderClip_49F6F0(int32(x), int32(y), int32(w), int32(h)))
}

//export nox_client_copyRect_49F6F0
func nox_client_copyRect_49F6F0(x, y, w, h C.int) C.int {
	return currentDrawClipRect(x, y, w, h)
}
