package legacy

/*
#include "client__gui__guibrief.h"
#include "noxstring.h"
*/
import "C"

import "unsafe"

//export sub_44E410
func sub_44E410() *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(loadBriefingResources_44E410(true)))
}

//export sub_44E8E0
func sub_44E8E0(_ *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuestBriefingScore_44E8E0(asWindowData(draw)))
}

//export sub_44F0F0
func sub_44F0F0(_ *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuestBriefingStage_44F0F0(asWindowData(draw)))
}
