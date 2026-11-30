package legacy

/*
#include "client__gui__guibook.h"
*/
import "C"

func bookText(key string, line int32) *C.wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(bookStringsFile), line)
}

//export nox_xxx_bookShowMB_45AD70
func nox_xxx_bookShowMB_45AD70(force C.int) { Nox_xxx_bookShowMB_45AD70(int(force)) }

//export nox_xxx_book_45CF00
func nox_xxx_book_45CF00(data *C.uint32_t) C.int { return C.int(bookTabTooltip(uint32(*data))) }
