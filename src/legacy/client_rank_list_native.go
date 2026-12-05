package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guirank.h"

typedef const wchar2_t rank_const_text_t;
*/
import "C"

import "unsafe"

//export sub_46DB80
func sub_46DB80() C.int {
	return C.int(clientRankClearRows())
}

//export sub_46DC00
func sub_46DC00(win *C.nox_window, color C.uchar, text *C.rank_const_text_t) C.int {
	return C.int(clientRankAddRow(asWindow(win), byte(color), (*uint16)(unsafe.Pointer(text))))
}

//export sub_46DCC0
func sub_46DCC0() *C.char {
	return (*C.char)(unsafe.Pointer(refreshClientRankRows_46DCC0()))
}

//export sub_46E080
func sub_46E080(player *C.nox_playerInfo) C.int {
	return C.int(clientRankObjective(asPlayerS(player)))
}

//export sub_46E130
func sub_46E130(id C.int) C.int {
	return C.int(clientRankHasTeam(int32(id)))
}

//export sub_46E170
func sub_46E170(name *C.wchar2_t) *C.ushort {
	return (*C.ushort)(unsafe.Pointer(clientRankClipName((*uint16)(unsafe.Pointer(name)))))
}

//export sub_46E1E0
func sub_46E1E0(code C.int) C.int {
	return C.int(clientRankHasPlayer(int32(code)))
}

//export sub_46E4E0
func sub_46E4E0() *C.char {
	return (*C.char)(unsafe.Pointer(clientRankUpdateLessons()))
}
