package legacy

/*
#include <stdint.h>
#include <stddef.h>
#include "GAME1.h"
#include "GAME1_1.h"

_Static_assert(sizeof(int) == 4, "wall-attach410390 C int width");
_Static_assert(sizeof(float) == 4, "wall-attach410390 C float width");
_Static_assert(sizeof(int2) == 8 && offsetof(int2, field_4) == 4, "wall-attach410390 local int2 layout");

*/
import "C"

import "unsafe"

//export sub_410390
func sub_410390(drawable *C.nox_drawable, x, y C.int) unsafe.Pointer {
	return attachDrawableToWall_410390(unsafe.Pointer(drawable), int32(x), int32(y))
}
