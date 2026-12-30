package legacy

/*
#include "cgo_const.h"
#include <stdlib.h>
#include <string.h>
#include <wctype.h>
#include "compat.h"
#include "GAME3.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_4A7A80
func sub_4A7A80(s *C.nox_cgo_const_char) C.int {
	return C.int(parseGameConfigMap_4A7A80((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7AC0
func sub_4A7AC0(s *C.nox_cgo_const_char) C.int {
	return C.int(parseGameConfigWOLLogin_4A7AC0((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7B00
func sub_4A7B00(s *C.nox_cgo_const_char) C.int {
	return C.int(parseGameConfigWOLPassword_4A7B00((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7B40
func sub_4A7B40(s *C.char) C.int {
	return C.int(parseGameConfigMode_4A7B40((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7BA0
func sub_4A7BA0(s *C.char) C.int {
	return C.int(parseGameConfigTeamCount_4A7BA0((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7BC0
func sub_4A7BC0(s *C.nox_cgo_const_char) C.int {
	return C.int(parseGameConfigTeam1Name_4A7BC0((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7C00
func sub_4A7C00(s *C.nox_cgo_const_char) C.int {
	return C.int(parseGameConfigTeam2Name_4A7C00((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7C40
func sub_4A7C40(s *C.char) C.int {
	return C.int(parseGameConfigLadder_4A7C40((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7C60
func sub_4A7C60(s *C.char) C.int {
	return C.int(parseGameConfigStartCoordinates_4A7C60((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7CE0
func sub_4A7CE0(s *C.char) C.int {
	return C.int(parseGameConfigServerIndex_4A7CE0((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7D00
func sub_4A7D00(s *C.nox_cgo_const_char) C.int {
	return C.int(parseGameConfigChatServer_4A7D00((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7D50
func sub_4A7D50(s *C.char) C.int {
	return C.int(parseNoxWorldLobbyQuadrant_4A7D50((*byte)(unsafe.Pointer(s))))
}

//export sub_4A7A60
func sub_4A7A60(v C.int) C.int { SetColorSelectionUseDefaults_4A7A60(int(v)); return v }

//export sub_4A7A70
func sub_4A7A70(value C.int) C.int {
	SetCharacterSelectionExtraPop_4A7A70(int(value))
	return value
}

//export sub_4A7EF0
func sub_4A7EF0() *C.char { return (*C.char)(unsafe.Pointer(wolDirectLaunchMapPoint_4A7EF0())) }

//export sub_4A6B50
func sub_4A6B50(name *C.wchar2_t) C.int {
	units := (*uint16)(unsafe.Pointer(name))
	terminatedName := unsafe.Slice(units, alloc.StrLen(units)+1)
	return C.int(bool2int(normalizeCharacterColorProfileName_4A6B50(terminatedName)))
}
