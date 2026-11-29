package legacy

/*
#include "GAME4_3.h"
*/
import "C"

//export nox_xxx_updatePhantomPlayer_53B860
func nox_xxx_updatePhantomPlayer_53B860(source *nox_object_t) {
	phantomPlayerUpdateCall53B860(asObjectS(source))
}
