package legacy

/*
#include "GAME3_2.h"
#include "noxstring_format_abi.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export sub_4D61F0
func sub_4D61F0(unit *nox_object_t) *nox_playerInfo {
	return (*nox_playerInfo)(server.QuestRecordSecretFound4D61F0(asObjectS(unit)))
}

//export sub_4D70B0
func sub_4D70B0() C.uintptr_t {
	return C.uintptr_t(restoreQuestServerAccess_4D70B0())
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
