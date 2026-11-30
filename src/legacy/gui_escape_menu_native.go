package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "client__gui__guiquit.h"
#include "client__gui__window.h"

*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func escapeMenuText(key string, line int32) *C.wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(escapeMenuStringsFile), line)
}

//export nox_xxx_quitMenuCanAutoSave_445830
func nox_xxx_quitMenuCanAutoSave_445830() C.int {
	return C.int(bool2int(quitMenuCanAutoSave445830()))
}

//export nox_xxx_menuGameOnButton_445840
func nox_xxx_menuGameOnButton_445840(root *C.nox_window, event C.int, control *C.nox_window, unusedArg C.uintptr_t) C.int {
	if event != 16391 {
		return 0
	}
	id := nox_xxx_wndGetID_46B0A0(control)
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case 9001:
		sub_445C40()
		sub_413A00(1)
		if !noxflags.HasGame(noxflags.GameModeCoop) || nox_xxx_playerAnimCheck_4372B0() != 0 {
			sub_445B40()
		} else {
			message := escapeMenuText("GUIQuit.c:ReallyLoadMessage", 199)
			title := escapeMenuText("SelChar.c:LoadLabel", 198)
			nox_xxx_dialogMsgBoxCreate_449A10(nil, title, message, 56,
				unsafe.Pointer(C.sub_445B40), unsafe.Pointer(C.sub_445BA0))
		}
	case 9002:
		if nox_xxx_quitMenuCanAutoSave_445830() != 0 {
			sub_445C40()
			if noxflags.HasGame(noxflags.GameModeCoop) {
				nox_setSaveFileName_4DB130(internCStr("AUTOSAVE"))
				sub_4DB170(1, nil, 0)
			}
		} else {
			g2ServerEnabled(nox_xxx_wndGetChildByID_46B0C0(root, id), false)
		}
	case 9003:
		sub_445C40()
		if noxflags.HasGame(noxflags.GameModeCoop) {
			nox_savegame_sub_46D580()
		} else {
			nox_xxx_netSavePlayer_41CE00()
		}
		if sub_43C6E0() == 0 {
			sub_43CF70()
		}
	case 9004:
		menu := quitMenuWindowC()
		nox_xxx_wndClearCaptureMain_46ADE0(menu)
		message := escapeMenuText("GUIQuit.c:ReallyQuitMessage", 185)
		title := escapeMenuText("GUIQuit.c:ReallyQuitTitle", 184)
		nox_xxx_dialogMsgBoxCreate_449A10(menu, title, message, 56,
			unsafe.Pointer(C.nox_xxx_quitDialogYes_445B20), unsafe.Pointer(C.nox_xxx_quitDialogNo_445B30))
	case 9005:
		sub_445C40()
		sub_4ADA40()
	case 9006:
		sub_445C40()
	case 9007:
		if noxflags.HasGame(noxflags.GameHost) {
			player := nox_common_playerInfoGetByID_417040(int32(ClientPlayerNetCode()))
			nox_xxx_serverHandleClientConsole_443E90(player, 0, nil)
		} else {
			nox_xxx_netServerCmd_440950_empty()
		}
		sub_445C40()
	case 9008:
		sub_445C40()
		nox_xxx_guiServerOptsLoad_457500()
	case 9009:
		sub_445C40()
		if noxflags.HasGame(noxflags.GameModeQuest) {
			sub_48CB10(4)
		} else {
			sub_48CB10(0)
		}
	}
	if control != nil {
		control.draw_data.field_0 &^= 2
	}
	return 0
}

//export sub_445C40
func sub_445C40() { Sub_445C40() }
