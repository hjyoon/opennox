package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guirank.h"

typedef const wchar2_t rank_const_text_t;
*/
import "C"

import "unsafe"

var clientRankProc = struct {
	event, draw, list unsafe.Pointer
}{C.sub_46F060, C.sub_46F080, C.nox_xxx_Proc_46F070}

//export nox_rank_window_at
func nox_rank_window_at(offset C.int) *C.nox_window {
	return (*C.nox_window)(clientRankWindow(int(offset)).C())
}

//export nox_rank_class_name
func nox_rank_class_name(class C.uint) *C.rank_const_text_t {
	return (*C.rank_const_text_t)(unsafe.Pointer(clientRankClassName(uint32(class))))
}

//export sub_46F030
func sub_46F030() *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(loadRankClassNames_46F030()))
}

//export nox_xxx_guiDrawRank_46E870
func nox_xxx_guiDrawRank_46E870() *C.nox_window {
	return (*C.nox_window)(createRankWindow_46E870().C())
}

//export sub_46FC50
func sub_46FC50() C.char {
	return C.char(updateRankTimeRemaining_46FC50())
}

//export sub_46FD80
func sub_46FD80() C.int {
	return C.int(updateRankLessonLimit_46FD80())
}
