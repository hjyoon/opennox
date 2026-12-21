package legacy

/*
#include "GAME5_2.h"
*/
import "C"

//export nox_xxx_client_57B400
func nox_xxx_client_57B400(drawable *C.nox_drawable) C.int {
	return C.int(bool2int(cursorGlyphInteractionAllowed_57B400(asDrawable(drawable))))
}

//export sub_57B450
func sub_57B450(drawable *C.nox_drawable) C.int {
	return C.int(bool2int(CanShowPickupCursor_57B450(asDrawable(drawable))))
}
