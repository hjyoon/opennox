package legacy

/*
#include "client__gui__guicon.h"
*/
import "C"

//export nox_cmd_ban
func nox_cmd_ban(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleBan, i, n, tokens)
}

//export nox_cmd_allow_user
func nox_cmd_allow_user(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleUnavailable, i, n, tokens)
}

//export nox_cmd_allow_ip
func nox_cmd_allow_ip(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleUnavailable, i, n, tokens)
}

//export nox_cmd_kick
func nox_cmd_kick(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleKick, i, n, tokens)
}
