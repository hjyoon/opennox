package legacy

/*
#include "GAME1_3.h"
#include "GAME2_1.h"
#include "client__gui__window.h"

int sub_48C9F0(nox_window* win, void* draw);
*/
import "C"

import "unsafe"

var chatStatusDrawID = unsafe.Pointer(C.nox_xxx_guiChatMode_4456E0)
var observerStatusDrawID = unsafe.Pointer(C.sub_48C9F0)

//export nox_xxx_guiChatIconLoad_445650
func nox_xxx_guiChatIconLoad_445650() C.int {
	return C.int(Nox_xxx_guiChatIconLoad_445650())
}

//export nox_xxx_guiChatMode_4456E0
func nox_xxx_guiChatMode_4456E0(win *nox_window, _ unsafe.Pointer) C.int {
	return C.int(drawChatStatusIcon(asWindow(win), nil))
}

//export nox_xxx_guiChatShowHide_445730
func nox_xxx_guiChatShowHide_445730(hidden C.int) C.int {
	return C.int(setStatusHidden(chatStatusIcon, hidden != 0))
}

//export sub_445770
func sub_445770() C.int { return C.int(destroyChatStatusIcon_445770()) }

//export sub_48C980
func sub_48C980() C.int { return C.int(LoadObserverStatusIcon_48C980()) }

//export sub_48C9F0
func sub_48C9F0(win *nox_window, _ unsafe.Pointer) C.int {
	return C.int(drawObserverStatusIcon(asWindow(win), nil))
}
