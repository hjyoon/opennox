package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guirank.h"

typedef const wchar2_t rank_const_text_t;
*/
import "C"

//export sub_46F080
func sub_46F080(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawRankView_46F080(asWindow(win), asWindowData(draw)))
}
