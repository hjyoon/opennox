package legacy

/*
#include "client__gui__window.h"
#include "GAME1_2.h"
#include "GAME3.h"
#include "GAME3_1.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/strman"
)

var (
	OptionsApplyVideoModeCEntry = C.nox_video_applyOptions
)

//export nox_video_applyOptions
func nox_video_applyOptions() { Nox_video_applyOptions() }

//export nox_video_setMenuOptions
func nox_video_setMenuOptions(cwin *nox_window) { Nox_video_setMenuOptions(asWindow(cwin)) }

//export nox_gui_menu_proc_ext
func nox_gui_menu_proc_ext(id_cgo int32) int32 {
	id := int(id_cgo)
	return int32(Nox_gui_menu_proc_ext(id))
}

//export sub_4A19F0
func sub_4A19F0(name *C.char) { SetBackButtonLabel_4A19F0(strman.ID(GoString(name))) }

//export sub_4AAA10
func sub_4AAA10() int32 { return int32(FinishOptionsMenuSlideOut_4AAA10()) }

//export sub_4C3A90
func sub_4C3A90(window *nox_window, eventID C.int, senderWord, eventDataWord C.uintptr_t) C.int {
	windowWord := int(uintptr(unsafe.Pointer(window)))
	event := int(eventID)
	// Only button clicks carry a sender window. Other events carry scalars,
	// such as WindowNewChild's ID, which must never become Go pointers.
	var sender unsafe.Pointer
	if event == 16391 {
		sender = unsafe.Pointer(uintptr(senderWord))
	}
	eventData := int(uintptr(eventDataWord))
	return C.int(HandleGameInputOptionsEvent_4C3A90(windowWord, event, sender, eventData))
}

//export sub_4CBE70
func sub_4CBE70(window *nox_window, eventID C.int, senderWord, eventDataWord C.uintptr_t) C.int {
	windowWord := int(uintptr(unsafe.Pointer(window)))
	event := int(eventID)
	var sender unsafe.Pointer
	if event == 16391 {
		sender = unsafe.Pointer(uintptr(senderWord))
	}
	eventData := int(uintptr(eventDataWord))
	return C.int(HandleMenuInputOptionsEvent_4CBE70(windowWord, event, sender, eventData))
}

//export sub_4A1A40
func sub_4A1A40(a1_cgo int32) {
	enabled := int(a1_cgo)
	SetOptionsButtonEnabled_4A1A40(enabled)
}

func OptionsInGameProc4ADF30() unsafe.Pointer { return C.nox_xxx_windowOptionsProc_4ADF30 }
