package legacy

/*
#include "GAME3_2.h"
*/
import "C"

import (
	"strings"
	"unsafe"
)

//export nox_xxx_loadMapCycle_4D0A30
func nox_xxx_loadMapCycle_4D0A30() *FILE { Nox_xxx_loadMapCycle_4D0A30(); return nil }

//export sub_4D0C70
func sub_4D0C70(index C.int) C.int { return C.int(mapCycleModeMask(int32(index))) }

//export sub_4D0CC0
func sub_4D0CC0(line *C.char) {
	if line == nil {
		return
	}
	value := GoString(line)
	if index := strings.IndexByte(value, '\r'); index >= 0 {
		*(*byte)(unsafe.Add(unsafe.Pointer(line), index)) = 0
		value = value[:index]
	}
	if index := strings.IndexByte(value, '\n'); index >= 0 {
		*(*byte)(unsafe.Add(unsafe.Pointer(line), index)) = 0
	}
}

//export sub_4D0D50
func sub_4D0D50(mask C.int) C.int { return C.int(mapCycleModeByMask(int32(mask))) }

//export sub_4D0D90
func sub_4D0D90(value C.int) C.int { return C.int(setMapCycleEnabled(int32(value))) }

//export sub_4D0DA0
func sub_4D0DA0() { ClearMapCycle_4D0DA0() }

//export sub_4D0DC0
func sub_4D0DC0(mask, value C.int) C.int { return C.int(setMapCycleIndex(int32(mask), int32(value))) }

//export sub_4D0DE0
func sub_4D0DE0(mask C.int) C.int { return C.int(mapCycleIndex(int32(mask))) }

//export nox_xxx_mapSelectFirst_4D0E00
func nox_xxx_mapSelectFirst_4D0E00() C.int { return C.int(selectQuestMapList()) }

//export sub_4D0F30
func sub_4D0F30() { ResetQuestMapHistory_4D0F30() }
