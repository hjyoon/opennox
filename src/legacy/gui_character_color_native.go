package legacy

/*
#include "GAME3.h"
#include "client__shell__selcolor.h"
*/
import "C"

import "unsafe"

var colorSelectionIDs = colorSelectionIdentities{
	event:        C.sub_4A7330,
	paletteEvent: C.sub_4A7270,
	swatchDraw:   C.sub_4A6D20,
	modelDraw:    C.sub_4A6DC0,
	startOut:     C.sub_4A6890,
	doneOut:      C.sub_4A6C90,
}

//export nox_client_selColorSetEquipmentPalette
func nox_client_selColorSetEquipmentPalette(index C.uchar) C.int {
	return C.int(bool2int(Nox_client_selColorSetEquipmentPalette(int(index))))
}

//export nox_game_showSelColor_4A5D00
func nox_game_showSelColor_4A5D00() C.int { return C.int(showCharacterColor()) }

//export sub_4A68C0
func sub_4A68C0() *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Pointer(storeCharacterColorProfile_4A68C0()))
}

//export sub_4A75C0
func sub_4A75C0() C.int { return C.int(bool2int(saveCharacterColorSelection_4A75C0())) }
