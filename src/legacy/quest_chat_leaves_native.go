package legacy

/*
#include "GAME3_2.h"
#include "noxstring_format_abi.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export sub_4D61F0
func sub_4D61F0(unit *nox_object_t) *nox_playerInfo {
	playerUnit := asObjectS(unit)
	if playerUnit == nil || playerUnit.Flags().Has(object.FlagDestroyed) {
		return nil
	}
	player := (*server.PlayerUpdateData)(playerUnit.UpdateData).Player
	player.RecordSecretFound()
	return (*nox_playerInfo)(player.C())
}

func Sub_4D70B0() {
	sub_4D70B0()
}

//export sub_4D70B0
func sub_4D70B0() C.uintptr_t {
	if state := memmap.Uint32(0x5D4594, 1556152); state != 0 {
		return C.uintptr_t(state)
	}
	return C.uintptr_t(uintptr(sub4169F0Native()))
}

//export nox_print_to_all_go_4D9FD0
func nox_print_to_all_go_4D9FD0(tag C.char, format *C.nox_format_word, args *C.nox_format_args) C.int {
	return broadcastFormattedText(tag, format, legacyFormatArguments(args))
}

func broadcastFormattedText(tag C.char, format *wchar2_t, args formatArguments) C.int {
	broadcastFormattedPlayerText(byte(tag), (*uint16)(unsafe.Pointer(format)), args)
	return 0
}

//export nox_broadcast_player_text_4D9FD0
func nox_broadcast_player_text_4D9FD0(tag C.char, text *wchar2_t) C.int {
	broadcastPlayerText(byte(tag), (*uint16)(unsafe.Pointer(text)))
	return 0
}
