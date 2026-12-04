package legacy

/*
#include "GAME2_1.h"
*/
import "C"

//export sub_46B630
func sub_46B630(root *C.nox_window, x, y C.int) *C.nox_window {
	return (*C.nox_window)(FindDeepestWindowAt_46B630(asWindow(root), int(x), int(y)).C())
}
