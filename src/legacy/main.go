package legacy

/*
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME3_2.h"
#include "GAME5.h"
#include "common__net_list.h"
#include "client__system__parsecmd.h"
#include "common__object__armrlook.h"
#include "common__object__weaplook.h"
#include "common__log.h"

*/
import "C"

//export nox_exit
func nox_exit(exitCode_cgo int32) { exitCode := int(exitCode_cgo); Nox_exit(exitCode) }

//export nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode
func nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(w_cgo, h_cgo, d_cgo *int32) {
	w, w_cgo_finish := cgoABIIntPtr(w_cgo)
	defer w_cgo_finish()
	h, h_cgo_finish := cgoABIIntPtr(h_cgo)
	defer h_cgo_finish()
	d, d_cgo_finish := cgoABIIntPtr(d_cgo)
	defer d_cgo_finish()
	Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(w, h, d)
}

//export sub_4AA9C0
func sub_4AA9C0() int32 { return int32(Sub_4AA9C0()) }

//export sub_4D0C80
func sub_4D0C80(line *C.char) int32 {
	if line == nil {
		return -1
	}
	return mapCycleModeIndex(GoString(line))
}

func Nox_xxx_guiChatShowHide_445730(v bool) {
	C.nox_xxx_guiChatShowHide_445730(C.int(bool2int(v)))
}
