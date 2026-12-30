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
func sub_4ABDA0(typeIndex C.int, baseVersion, objectVersion C.short, payloadBytesRead *C.uint32_t) *C.nox_drawable {
	stream := clientMapObjectStream{clientMapObjectServicesFactory(), (*uint32)(unsafe.Pointer(payloadBytesRead))}
	return (*C.nox_drawable)(readLegacyMapDrawable_4ABDA0(int32(typeIndex), int16(baseVersion), int16(objectVersion), stream).C())
}

//export nox_xxx_spriteLoadFromMap_4AC020
func nox_xxx_spriteLoadFromMap_4AC020(typeIndex C.int, objectVersion C.short, payloadBytesRead *C.uint32_t) *C.nox_drawable {
	stream := clientMapObjectStream{clientMapObjectServicesFactory(), (*uint32)(unsafe.Pointer(payloadBytesRead))}
	return (*C.nox_drawable)(readMapDrawable_4AC020(int32(typeIndex), int16(objectVersion), stream).C())
}

//export nox_client_mapSpecialRWObjectData_4AC610
func nox_client_mapSpecialRWObjectData_4AC610() C.int {
	return C.int(Nox_client_mapSpecialRWObjectData_4AC610())
}

//export nox_xxx_clientLoadSomeObject_4AC6E0
func nox_xxx_clientLoadSomeObject_4AC6E0(typeIndex C.ushort) C.int {
	return C.int(readClientMapObject_4AC6E0(uint16(typeIndex), clientMapObjectServicesFactory()))
}

//export sub_4AC7B0
func sub_4AC7B0(typeIndex C.int) C.int {
	return C.int(readClientMapObjectPayload(int32(typeIndex), clientMapImmobileObject, clientMapObjectServicesFactory()))
}

//export nox_xxx_colorLightClientLoad_4AC980
func nox_xxx_colorLightClientLoad_4AC980(typeIndex C.int) C.int {
	return C.int(readClientMapObjectPayload(int32(typeIndex), clientMapColorLight, clientMapObjectServicesFactory()))
}

//export nox_xxx_cliLoadTeamBase_4ACE00
func nox_xxx_cliLoadTeamBase_4ACE00(typeIndex C.int) C.int {
	return C.int(readClientMapObjectPayload(int32(typeIndex), clientMapTeamBase, clientMapObjectServicesFactory()))
}

//export sub_4ACEF0
func sub_4ACEF0(typeIndex C.int) C.int {
	return C.int(readClientMapObjectPayload(int32(typeIndex), clientMapPressurePlate, clientMapObjectServicesFactory()))
}

//export sub_4AD040
func sub_4AD040(typeIndex C.int) C.int {
	return C.int(readClientMapObjectPayload(int32(typeIndex), clientMapObelisk, clientMapObjectServicesFactory()))
}

//export sub_4AD570
func sub_4AD570(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawServerGeneral_4AD570(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_windowServerOptionsGeneralProc_4AD5D0
func nox_xxx_windowServerOptionsGeneralProc_4AD5D0(win *C.nox_window, event C.int, sender *C.nox_window, arg C.uintptr_t) C.int {
	return C.int(handleServerGeneral(int(event), unsafe.Pointer(sender), uintptr(arg)))
}

//export sub_4AD820
func sub_4AD820() C.int {
	closeServerGeneral_4AD820()
	return 0
}

func init() {
	inGameOptionsProcC = C.nox_xxx_windowOptionsProc_4ADF30
}

//export sub_4AD9B0
func sub_4AD9B0(skip C.int) C.int { return C.int(bool2int(closeInGameOptions_4AD9B0(skip != 0))) }

//export sub_4ADA40
func sub_4ADA40() C.int { return C.int(showInGameOptions_4ADA40()) }

//export nox_game_initOptionsInGame_4ADAD0
func nox_game_initOptionsInGame_4ADAD0() C.int { return C.int(Nox_game_initOptionsInGame_4ADAD0()) }

//export sub_4ADEF0
func sub_4ADEF0(win *C.nox_window, _ *C.nox_window_data) C.int {
	w := asWindow(win)
	pos, size := w.GlobalPos(), w.Size()
	GetClient().R2().DrawRectFilledAlpha(pos.X, pos.Y, size.X, size.Y)
	return 1
}

//export nox_xxx_windowOptionsProc_4ADF30
func nox_xxx_windowOptionsProc_4ADF30(win *C.nox_window, event C.int, sender *C.nox_window, arg C.uintptr_t) C.int {
	return C.int(dispatchInGameOptionsEvent_4ADF30(int(event), asWindow(sender), uintptr(arg)))
}

//export sub_4AE3B0
func sub_4AE3B0() C.int { return C.int(destroyInGameOptions_4AE3B0()) }

//export sub_4AE3D0
func sub_4AE3D0() C.int {
	return C.int(bool2int(inGameOptionsVisible() || gameInputBindingsVisible_4C4280()))
}

//export sub_4AEE30
func sub_4AEE30() C.longlong { return C.longlong(initTrigTable4AEE30()) }
