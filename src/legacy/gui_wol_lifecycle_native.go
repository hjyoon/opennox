package legacy

/*
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2_2.h"
#include "GAME3.h"
#include "GAME5_2.h"
#include "client__gui__window.h"
#include "client__shell__selchar.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_439D00
func sub_439D00(raw *C.int, event C.int, key C.uint, action C.int) C.int {
	win := (*nox_window)(unsafe.Pointer(raw))
	switch event {
	case 5:
		if nox_xxx_wndGetID_46B0A0(win) == 10020 && LobbyHostSelectionActive_69B55C() == 1 {
			chooseLobbyHostPosition_439D90(uint32(uint16(key)), uint32(key>>16))
			return 1
		}
	case 21:
		switch key {
		case 1:
			if action == 2 {
				sub_4373A0()
			}
			return 1
		case 57:
			mouse := nox_client_getMousePos_4309F0()
			nox_window_call_field_93(win, 5, uintptr(C.int(mouse.x|mouse.y<<16)), 0)
		}
	}
	return 0
}

//export sub_439D90
func sub_439D90(x, y C.uint) C.int {
	return C.int(chooseLobbyHostPosition_439D90(uint32(x), uint32(y)))
}

func chooseLobbyHostPosition_439D90(x, y uint32) int32 {
	if !lobbyMapPanelContainsPoint_438DD0(x, y) {
		return 0
	}
	region := uintptr(lobbyRegionBoundsOffset_59C5E8 + 8*LobbySelectedRegion_59C574())
	*memmap.PtrUint16(0x5D4594, lobbyHostMapXOffset_69B4D8) = uint16(x) + memmap.Uint16(0x587000, region) - 216
	*memmap.PtrUint16(0x5D4594, lobbyHostMapYOffset_69B4DA) = uint16(y) + memmap.Uint16(0x587000, region+2) - 27
	sub_43B460()
	if lobbyLaunchFlags_43BDB0()&2 != 0 {
		nox_xxx_setQuest_4D6F60(1)
	}
	hasSave := false
	if nox_xxx_isQuest_4D6F50() != 0 {
		hasSave = nox_client_countPlayerFiles04_4DC7D0() != 0
	} else {
		hasSave = nox_client_countPlayerFiles02_4DC630() != 0
	}
	if hasSave {
		SetCharacterSelectionExtraPop_4A7A70(1)
		ShowCharacterSelection_4A4DB0()
		return nox_client_setCursorType_477610(0)
	}
	SetCharacterSelectionExtraPop_4A7A70(0)
	showCharacterClass_4A4840()
	nox_client_setCursorType_477610(0)
	return 1
}

//export sub_43A920
func sub_43A920() C.int { ResetLobbyJoinState_43A920(); return 0 }

//export nox_client_guiXxx_43A9D0
func nox_client_guiXxx_43A9D0() C.int { CloseLobbyBrowser_43A9D0(); return 1 }
