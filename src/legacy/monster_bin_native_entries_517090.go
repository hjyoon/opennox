package legacy

/*
#include "GAME4_1.h"

typedef const char* nox_monster_bin_name_t;
*/
import "C"

import (
	"unsafe"
)

//export nox_xxx_readStr_517090
func nox_xxx_readStr_517090(input *C.FILE, dst *C.uint8_t) C.int {
	if input == nil || dst == nil {
		return 0
	}
	file := fileByHandle(input)
	if file == nil || file.Bin == nil {
		return 0
	}
	tokens := monsterBinFileTokens{file: file}
	if _, err := tokens.readToken(unsafe.Slice((*byte)(unsafe.Pointer(dst)), monsterBinTokenCapacity)); err != nil {
		return 0
	}
	return 1
}

//export sub_517140
func sub_517140(input *C.FILE) C.int {
	if input == nil {
		return -1
	}
	file := fileByHandle(input)
	if file == nil || file.Bin == nil {
		return -1
	}
	if err := (monsterBinFileTokens{file: file}).skipLine(); err != nil {
		return -1
	}
	return 0
}

//export nox_xxx_servParseMonsterDef_517170
func nox_xxx_servParseMonsterDef_517170(input *C.FILE, name C.nox_monster_bin_name_t) C.int {
	if input == nil || name == nil {
		return 0
	}
	file := fileByHandle(input)
	if file == nil || file.Bin == nil {
		return 0
	}
	tokens := monsterBinFileTokens{file: file}
	if err := loadedMonsterDefinitions_81B180.readDefinition(tokens, GoString((*C.char)(unsafe.Pointer(name))), currentMonsterBinMode()); err != nil {
		return 0
	}
	return 1
}
