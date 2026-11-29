package legacy

/*
#include "client__gui__guicon.h"
*/
import "C"

import (
	"strings"
)

func consoleLegacyString(key string, line int32) *wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil,
		internCStr(`C:\NoxPost\src\Client\System\parsecmd.c`), line)
}

//export nox_cmd_set_cycle
func nox_cmd_set_cycle(i, n C.int, tokens **C.wchar2_t) C.int {
	if n != 3 {
		return 0
	}
	switch strings.ToLower(GoWString(consoleLegacyToken(tokens, i, n))) {
	case "on":
		sub_4D0D90(1)
		consolePrintRed(consoleLegacyString("MapCycleOn", 2614))
	case "off":
		sub_4D0D90(0)
		consolePrintRed(consoleLegacyString("MapCycleOff", 2621))
	default:
		return 0
	}
	Sub_4AD840()
	return 1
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
