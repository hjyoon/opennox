package legacy

/*
#include "defs.h"
#include "noxstring_format_abi.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func sendLineMessageText(update unsafe.Pointer, text *wchar2_t) C.intptr_t {
	return C.intptr_t(sendLineMessageNative(update, (*uint16)(unsafe.Pointer(text))))
}

//export nox_server_playerIndexFromUpdateData_4D9EB0
func nox_server_playerIndexFromUpdateData_4D9EB0(update unsafe.Pointer) C.uint8_t {
	return C.uint8_t(lineMessagePlayerIndexNative(update))
}

//export nox_net_line_message_vprintf_4D9EB0
func nox_net_line_message_vprintf_4D9EB0(obj *nox_object_t, format *C.nox_format_word, args *C.nox_format_args) C.intptr_t {
	return C.intptr_t(sendFormattedLineMessageNative(
		asObjectS(obj), (*uint16)(unsafe.Pointer(format)), legacyFormatArguments(args),
	))
}

func sendNumberedLineMessage(player *server.Object, format *wchar2_t, value uint32) {
	sendNumberedWideLineMessage(player, (*uint16)(unsafe.Pointer(format)), value)
}
