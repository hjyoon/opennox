package legacy

/*
#include "client__gui__guicon.h"
*/
import "C"

func consoleLegacyString(key string, line int32) *wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil,
		internCStr(`C:\NoxPost\src\Client\System\parsecmd.c`), line)
}

//export nox_cmd_set_cycle
func nox_cmd_set_cycle(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleSetCycle, i, n, tokens)
}

//export nox_cmd_set_weapons
func nox_cmd_set_weapons(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleSetWeapons, i, n, tokens)
}

//export nox_cmd_set_staffs
func nox_cmd_set_staffs(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleSetStaffs, i, n, tokens)
}

//export nox_cmd_set_players
func nox_cmd_set_players(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleSetPlayers, i, n, tokens)
}

//export nox_cmd_set_spellpts
func nox_cmd_set_spellpts(i, n C.int, tokens **C.wchar2_t) C.int {
	return callNativeConsoleCommand(ConsoleUnavailable, i, n, tokens)
}
