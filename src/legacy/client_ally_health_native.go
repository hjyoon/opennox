package legacy

/*
#include "GAME2_3.h"

*/
import "C"

import "unsafe"

//export sub_494FF0
func sub_494FF0() *C.char {
	return (*C.char)(unsafe.Pointer(clientAllyHealthFree()))
}

//export sub_495020
func sub_495020(code C.int) *C.char {
	return (*C.char)(unsafe.Pointer(clientAllyHealthFind(uint32(code))))
}

//export sub_495060
func sub_495060(code C.int, current, maximum C.short) C.int {
	for _, record := range clientAllyHealthRecords() {
		if record.active == 1 && record.code == uint32(code) {
			return 1
		}
	}
	record := clientAllyHealthFree()
	if record == nil {
		return 0
	}
	record.code, record.alternate, record.active = uint32(code), 0, 1
	record.current, record.maximum = uint16(current), uint16(maximum)
	return 1
}

//export sub_4950C0
func sub_4950C0(code C.int) C.int {
	record := clientAllyHealthFind(uint32(code))
	if record == nil {
		return 0
	}
	record.active = 0
	return 1
}

//export sub_4950F0
func sub_4950F0(code C.int, alternate C.char) C.int {
	record := clientAllyHealthFind(uint32(code))
	if record == nil {
		return 0
	}
	record.alternate = byte(alternate)
	return 1
}

//export sub_495120
func sub_495120(code C.int, current, maximum C.short) C.int {
	record := clientAllyHealthFind(uint32(code))
	if record == nil {
		return 0
	}
	record.current, record.maximum = uint16(current), uint16(maximum)
	return 1
}

//export sub_495150
func sub_495150(code C.int, current C.short) C.int {
	record := clientAllyHealthFind(uint32(code))
	if record == nil {
		return 0
	}
	record.current = uint16(current)
	return 1
}

//export sub_495180
func sub_495180(code C.int, current, maximum *C.uint16_t, alternate *C.uint8_t) C.int {
	record := clientAllyHealthFind(uint32(code))
	if record == nil {
		return 0
	}
	*current, *maximum, *alternate = C.uint16_t(record.current), C.uint16_t(record.maximum), C.uint8_t(record.alternate)
	return 1
}

//export sub_4951C0
func sub_4951C0() *C.char { return (*C.char)(resetClientAllyHealth()) }

//export nox_xxx_unitSpriteCheckAlly_4951F0
func nox_xxx_unitSpriteCheckAlly_4951F0(code C.int) C.int {
	return C.int(bool2int(Nox_xxx_unitSpriteCheckAlly_4951F0(int(code))))
}

//export sub_494F00
func sub_494F00() C.int { return C.int(Sub_494F00()) }
