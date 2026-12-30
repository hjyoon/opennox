package legacy

/*
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "client__gui__window.h"
#include "client_ui_words.h"
*/
import "C"

import "unsafe"

func init() {
	clientChatWindowProcC = C.sub_46A820
	clientChatEntryProcC = C.sub_46A7E0
	clientChatEntryDrawC_46A5D0 = C.sub_46A5D0
	registerWindowDraw(clientChatEntryDrawC_46A5D0, sub_46A5D0)
}

//export nox_client_chat_active_storage
func nox_client_chat_active_storage() *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(clientChatActive_6D8538))
}

//export nox_client_chatStart_46A430
func nox_client_chatStart_46A430(team C.int) { Nox_client_chatStart_46A430(int(team)) }

//export nox_xxx_cmdSayDo_46A4B0
func nox_xxx_cmdSayDo_46A4B0(text *C.wchar2_t, team C.int) C.size_t {
	return C.size_t(sendClientChat_46A4B0((*uint16)(unsafe.Pointer(text)), team != 0))
}

//export sub_46A5D0
func sub_46A5D0(win *C.nox_window, draw *C.nox_window_data) C.int {
	if !layoutClientChatEntry_46A5D0(asWindow(win)) {
		return 0
	}
	return nox_xxx_wndEditDrawNoImage_488160(win, draw)
}

//export sub_46A6A0
func sub_46A6A0() C.int { return C.int(bool2int(closeClientChat_46A6A0())) }

//export sub_46A730
func sub_46A730() *C.nox_window { return (*C.nox_window)(CreateClientChatWindow_46A730()) }

//export sub_46A7E0
func sub_46A7E0(win *C.nox_window, event C.int, key, pressed C.uintptr_t) C.int {
	if event != 21 || key != 1 {
		return nox_xxx_wndEditProc_487D70(win, event, key, pressed)
	}
	if pressed == 2 {
		nox_xxx_consoleEsc_49B7A0()
	}
	return 1
}

//export sub_46A820
func sub_46A820(win *C.nox_window, event, eventData, eventValue C.int) C.int {
	handleClientChatEvent_46A820(int(event))
	return 0
}

//export sub_46A860
func sub_46A860() C.int { return C.int(destroyClientChatWindow_46A860()) }

//export nox_xxx_wndRetNULL_46A8A0
func nox_xxx_wndRetNULL_46A8A0() C.int { return 0 }

//export nox_xxx_wndRetNULL_0_46A8B0
func nox_xxx_wndRetNULL_0_46A8B0() C.int { return 0 }
