package legacy

/*
#include "GAME2_3.h"

*/
import "C"

import "unsafe"

//export sub_494FF0
func sub_494FF0() *C.char {
	return (*C.char)(unsafe.Pointer(findFreeAllyHealthSlot_494FF0()))
}

//export sub_495020
func sub_495020(netCode C.int) *C.char {
	return (*C.char)(unsafe.Pointer(lookupAllyHealth_495020(uint32(netCode))))
}

//export sub_495060
func sub_495060(netCode C.int, currentHP, maxHP C.short) C.int {
	return C.int(registerAllyHealth_495060(uint32(netCode), uint16(currentHP), uint16(maxHP)))
}

//export sub_4950C0
func sub_4950C0(netCode C.int) C.int {
	return C.int(unregisterAllyHealth_4950C0(uint32(netCode)))
}

//export sub_4950F0
func sub_4950F0(netCode C.int, poisonFlag C.char) C.int {
	return C.int(setAllyPoisonFlag_4950F0(uint32(netCode), byte(poisonFlag)))
}

//export sub_495120
func sub_495120(netCode C.int, currentHP, maxHP C.short) C.int {
	return C.int(setAllyHealth_495120(uint32(netCode), uint16(currentHP), uint16(maxHP)))
}

//export sub_495150
func sub_495150(netCode C.int, currentHP C.short) C.int {
	return C.int(setAllyCurrentHP_495150(uint32(netCode), uint16(currentHP)))
}

//export sub_495180
func sub_495180(netCode C.int, currentHP, maximumHP *C.uint16_t, poisonMarker *C.uint8_t) C.int {
	record := lookupAllyHealth_495020(uint32(netCode))
	if record == nil {
		return 0
	}
	*currentHP, *maximumHP, *poisonMarker = C.uint16_t(record.currentHP), C.uint16_t(record.maximumHP), C.uint8_t(record.poisonMarker)
	return 1
}

//export sub_4951C0
func sub_4951C0() *C.char { return (*C.char)(resetAllyHealthTable_4951C0()) }

//export nox_xxx_unitSpriteCheckAlly_4951F0
func nox_xxx_unitSpriteCheckAlly_4951F0(netCode C.int) C.int {
	return C.int(bool2int(IsAllyHealthTracked_4951F0(int(netCode))))
}

//export sub_494F00
func sub_494F00() C.int { return C.int(LoadClientSparkTypes_494F00()) }
