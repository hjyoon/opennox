package legacy

/*
#include "client__gui__guibook.h"
*/
import "C"

//export nox_xxx_bookDrawList_45BD40
func nox_xxx_bookDrawList_45BD40(win *C.nox_window) C.int {
	return C.int(drawBookList_45BD40(asWindow(win), nil))
}
