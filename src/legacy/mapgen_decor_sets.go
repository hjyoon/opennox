package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_xxx_genDecorReadDecorSet_51FFA0
func nox_xxx_genDecorReadDecorSet_51FFA0(token C.int, file *C.FILE) C.int {
	return legacyMapgenThemeReader(unsafe.Pointer(file)).readDecorSet(mapgenResolveDecorDefinition(C.uint32_t(token)))
}
