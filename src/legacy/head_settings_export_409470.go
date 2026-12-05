package legacy

/*
#include "defs.h"
#include <stdio.h>
*/
import "C"
import "unsafe"

//export nox_xxx_parseString_409470
func nox_xxx_parseString_409470(file *C.FILE, token *C.uint8_t) C.int {
	return C.int(readLegacyTextToken_409470(unsafe.Pointer(file), unsafe.Pointer(token)))
}

//export nox_server_currentMapGetFilename_409B30
func nox_server_currentMapGetFilename_409B30() *C.char {
	return (*C.char)(currentMapFilenamePtr_409B30())
}

//export nox_xxx_mapGetMapName_409B40
func nox_xxx_mapGetMapName_409B40() *C.char { return (*C.char)(currentMapNamePtr_409B40()) }

//export nox_xxx_gameSetMapPath_409D70
func nox_xxx_gameSetMapPath_409D70(filename *C.char) *C.char {
	return (*C.char)(setCurrentMapFilename_409D70(unsafe.Pointer(filename)))
}

//export nox_xxx_getServerSubFlags_409E60
func nox_xxx_getServerSubFlags_409E60() C.int { return C.int(serverRuleFlags_409E60()) }

//export nox_xxx_servSetPlrLimit_409F80
func nox_xxx_servSetPlrLimit_409F80(limit C.int) C.int {
	return C.int(setServerPlayerLimit_409F80(int32(limit)))
}

//export nox_xxx_servGetPlrLimit_409FA0
func nox_xxx_servGetPlrLimit_409FA0() C.int { return C.int(serverPlayerLimit_409FA0()) }

//export nox_xxx_servGamedataGet_40A020
func nox_xxx_servGamedataGet_40A020(mode C.short) C.short {
	return C.short(gameModeScoreLimit_40A020(int16(mode)))
}

//export nox_xxx_set3512_40A340
func nox_xxx_set3512_40A340(frame C.int) { setLastGameSettingsFrame_40A340(int32(frame)) }

//export nox_xxx_get3512_40A350
func nox_xxx_get3512_40A350() C.int { return C.int(lastGameSettingsFrame_40A350()) }

//export nox_xxx_gameSetServername_40A440
func nox_xxx_gameSetServername_40A440(name *C.char) *C.char {
	return (*C.char)(setServerName_40A440(unsafe.Pointer(name)))
}

//export nox_xxx_serverOptionsGetServername_40A4C0
func nox_xxx_serverOptionsGetServername_40A4C0() *C.char { return (*C.char)(serverNamePtr_40A4C0()) }

//export nox_xxx_ruleSetNoRespawn_40A5E0
func nox_xxx_ruleSetNoRespawn_40A5E0(noRespawn C.int) C.int {
	return C.int(setServerNoRespawnRule_40A5E0(int32(noRespawn)))
}

//export nox_server_doPlayersAutoRespawn_40A5F0
func nox_server_doPlayersAutoRespawn_40A5F0() C.int { return C.int(serverNoRespawnRule_40A5F0()) }

//export nox_xxx_sysopSetPass_40A610
func nox_xxx_sysopSetPass_40A610(password *C.wchar2_t) *C.wchar2_t {
	return (*C.wchar2_t)(setSysopPassword_40A610(unsafe.Pointer(password)))
}

//export nox_xxx_sysopGetPass_40A630
func nox_xxx_sysopGetPass_40A630() *C.wchar2_t { return (*C.wchar2_t)(sysopPasswordPtr_40A630()) }

//export nox_server_gameSettingsUpdated_40A670
func nox_server_gameSettingsUpdated_40A670() { setServerSettingsDirty_5D5360(1) }

//export nox_server_gameDoSwitchMap_40A680
func nox_server_gameDoSwitchMap_40A680() C.int { return C.int(serverSettingsDirty_40A680()) }

//export nox_server_gameUnsetMapLoad_40A690
func nox_server_gameUnsetMapLoad_40A690() { setServerSettingsDirty_5D5360(0) }

//export nox_xxx_rateGet_40A6C0
func nox_xxx_rateGet_40A6C0() C.int { return C.int(serverUpdateRate_40A6C0()) }

//export nox_xxx_rateUpdate_40A6D0
func nox_xxx_rateUpdate_40A6D0(rate C.int) C.int {
	return C.int(setServerUpdateRate_40A6D0(int32(rate)))
}
