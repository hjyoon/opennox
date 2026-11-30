package legacy

/*
#include "client__gui__gamewin__gamewin.h"
*/
import "C"

//export nox_xxx_clientPickup_46C140
func nox_xxx_clientPickup_46C140(drawable *C.nox_drawable) {
	Nox_xxx_clientPickup_46C140(asDrawable(drawable))
}
