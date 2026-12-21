package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guirank.h"

typedef const wchar2_t rank_const_text_t;
*/
import "C"

import "unsafe"

//export sub_46DC60
func sub_46DC60(win *C.nox_window, color C.uchar, text *C.rank_const_text_t) C.int {
	return C.int(addRankLabel_46DC60(asWindow(win), byte(color), (*uint16)(unsafe.Pointer(text))))
}

//export sub_46F8F0
func sub_46F8F0(page, emptyRows C.int) C.int {
	return C.int(addRankColumnHeadings_46F8F0(int32(page), int32(emptyRows)))
}

//export sub_46FB50
func sub_46FB50(objective C.int, color *C.uint8_t) *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(rankObjectiveLabel_46FB50(int32(objective), (*byte)(unsafe.Pointer(color)))))
}

//export sub_46FFD0
func sub_46FFD0() C.uchar {
	return C.uchar(displayQuestRank_46FFD0())
}
