package legacy

/*
#include <math.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "client__gui__window.h"
#include "client__gui__guiquit.h"
#include "client__video__draw_common.h"
#include "input.h"
#include "operators.h"
int nox_gui_menu_proc_ext(int);
void nox_video_setMenuOptions(nox_window*);
void nox_common_writecfgfile(char*);
*/
import "C"

import (
	"unsafe"

)

//export sub_4ABDA0
func sub_4ABDA0(id C.int, version, mapVersion C.short, count *C.uint32_t) *C.nox_drawable {
	return (*C.nox_drawable)(game3LegacySpriteLoad(int32(id), int16(version), int16(mapVersion), (*uint32)(unsafe.Pointer(count)), game3MapFactory()).C())
}

//export nox_xxx_spriteLoadFromMap_4AC020
func nox_xxx_spriteLoadFromMap_4AC020(id C.int, version C.short, count *C.uint32_t) *C.nox_drawable {
	return (*C.nox_drawable)(game3SpriteLoad(int32(id), int16(version), (*uint32)(unsafe.Pointer(count)), game3MapFactory()).C())
}

//export nox_client_mapSpecialRWObjectData_4AC610
func nox_client_mapSpecialRWObjectData_4AC610() C.int {
	return C.int(Nox_client_mapSpecialRWObjectData_4AC610())
}

//export nox_xxx_clientLoadSomeObject_4AC6E0
func nox_xxx_clientLoadSomeObject_4AC6E0(id C.ushort) C.int {
	return C.int(game3ClientLoadSome(uint16(id), game3MapFactory()))
}

//export sub_4AC7B0
func sub_4AC7B0(id C.int) C.int { return C.int(game3LoadObject(int32(id), 0, game3MapFactory())) }

//export nox_xxx_colorLightClientLoad_4AC980
func nox_xxx_colorLightClientLoad_4AC980(id C.int) C.int {
	return C.int(game3LoadObject(int32(id), 1, game3MapFactory()))
}

//export nox_xxx_cliLoadTeamBase_4ACE00
func nox_xxx_cliLoadTeamBase_4ACE00(id C.int) C.int {
	return C.int(game3LoadObject(int32(id), 2, game3MapFactory()))
}

//export sub_4ACEF0
func sub_4ACEF0(id C.int) C.int { return C.int(game3LoadObject(int32(id), 3, game3MapFactory())) }

//export sub_4AD040
func sub_4AD040(id C.int) C.int { return C.int(game3LoadObject(int32(id), 4, game3MapFactory())) }

//export sub_4AD570
func sub_4AD570(win *C.nox_window, draw *C.nox_window_data) C.int {
	if serverNetworkMode != 1 || serverGeneralWindow == nil {
		return 1
	}
	list := nox_xxx_wndGetChildByID_46B0C0(serverGeneralWindowC(), 10317)
	p := GetClient().GetMousePos()
	if list != nil && C.int(wndIsShown_nox_xxx_wndIsShown_46ACC0(list)) == 0 && !bool(nox_xxx_wndPointInWnd_46AAB0(list, C.int(p.X), C.int(p.Y))) {
		nox_xxx_wndClearCaptureMain_46ADE0(list)
		nox_window_set_hidden(list, 1)
	}
	return 1
}

//export nox_xxx_windowServerOptionsGeneralProc_4AD5D0
func nox_xxx_windowServerOptionsGeneralProc_4AD5D0(win *C.nox_window, event C.int, sender *C.nox_window, arg C.uintptr_t) C.int {
	if event == 16391 {
		if sender == nil {
			return 0
		}
		id := C.int(nox_xxx_wndGetID_46B0A0(sender))
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch id {
		case 10301:
			if C.nox_server_doPlayersAutoRespawn_40A5F0() != 0 {
				C.nox_xxx_ruleSetNoRespawn_40A5E0(0)
			} else {
				C.nox_xxx_ruleSetNoRespawn_40A5E0(1)
			}
		case 10302:
			legacyWords.nox_server_sendMotd_108752 ^= 1
		case 10304:
			if sub_4D0D70() != 0 {
				sub_4D0D90(0)
			} else {
				sub_4D0D90(1)
			}
		case 10305:
			C.sub_409EF0(2)
		case 10306:
			C.sub_409EF0(0x2000)
			if C.sub_409F40(0x2000) == 0 {
				C.sub_4D7EA0()
			}
		case 10316:
			p := nox_xxx_wndGetChildByID_46B0C0(serverGeneralWindowC(), 10317)
			if p != nil {
				nox_window_set_hidden(p, 0)
				nox_xxx_wndShowModalMB_46A8C0(p)
				nox_xxx_wndSetCaptureMain_46ADC0(p)
			}
		case 10319:
			C.sub_4BDFD0()
		}
		return 0
	}
	if event == 16393 {
		C.nox_xxx_rateUpdate_40A6D0(C.int(4 - int32(arg)))
		return 0
	}
	if event != 16400 || sender == nil || serverGeneralWindow == nil || C.int(nox_xxx_wndGetID_46B0A0(sender)) != 10317 {
		return 0
	}
	data := (*C.nox_scrollListBox_data)(sender.widget_data)
	selected := int32(nox_window_call_field_94_fnc(sender, 16404, 0, 0, internCStr("game3_map_options_services.go"), 0))
	if data == nil || selected < 0 || selected >= int32(data.field_11_0) {
		return 0
	}
	typ := nox_xxx_wndGetChildByID_46B0C0(serverGeneralWindowC(), 10316)
	rate := nox_xxx_wndGetChildByID_46B0C0(serverGeneralWindowC(), 10312)
	if typ == nil || rate == nil {
		return 0
	}
	text := nox_window_call_field_94_fnc(sender, 16406, uintptr(arg), 0, internCStr("game3_map_options_services.go"), 0)
	if text == 0 {
		return 0
	}
	nox_window_call_field_94_fnc(typ, 16385, text, ^uintptr(0), internCStr("game3_map_options_services.go"), 0)
	legacyWords.nox_server_connectionType_3596 = C.uint32_t(selected + 1)
	C.nox_xxx_rateUpdate_40A6D0(C.sub_40A710(C.int(selected + 1)))
	nox_window_call_field_94_fnc(rate, 16394, uintptr(4-C.nox_xxx_rateGet_40A6C0()), 0, internCStr("game3_map_options_services.go"), 0)
	nox_window_set_hidden(sender, 1)
	nox_xxx_wndClearCaptureMain_46ADE0(sender)
	return 0
}

//export sub_4AD820
func sub_4AD820() C.int {
	if serverGeneralWindow != nil {
		nox_xxx_windowDestroyMB_46C4E0(serverGeneralWindowC())
	}
	serverGeneralWindow = nil
	return C.sub_4BE610()
}

func init() {
	inGameOptionsProcC = C.nox_xxx_windowOptionsProc_4ADF30
	inGameBackdropDrawC = C.sub_4ADEF0
}

//export sub_4AD9B0
func sub_4AD9B0(skip C.int) C.int { return C.int(bool2int(closeInGameOptions(skip != 0))) }

//export sub_4ADA40
func sub_4ADA40() C.int { return C.int(showInGameOptions()) }

//export nox_game_initOptionsInGame_4ADAD0
func nox_game_initOptionsInGame_4ADAD0() C.int { return C.int(Nox_game_initOptionsInGame_4ADAD0()) }

//export sub_4ADEF0
func sub_4ADEF0(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawInGameOptionsBackdrop(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_windowOptionsProc_4ADF30
func nox_xxx_windowOptionsProc_4ADF30(win *C.nox_window, event C.int, sender *C.nox_window, arg C.uintptr_t) C.int {
	return C.int(handleInGameOptions(int(event), asWindow(sender), uintptr(arg)))
}

//export sub_4AE3B0
func sub_4AE3B0() C.int { return C.int(destroyInGameOptions()) }

//export sub_4AE3D0
func sub_4AE3D0() C.int {
	return C.int(bool2int(inGameOptionsVisible() || inGameInputBindingsVisible()))
}

//export sub_4AEE30
func sub_4AEE30() C.longlong { return C.longlong(initTrigTable4AEE30()) }
