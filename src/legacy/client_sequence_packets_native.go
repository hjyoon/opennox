package legacy

/*
#include "GAME2_3.h"
typedef const uint8_t nox_seq_const_byte;
*/
import "C"

import "unsafe"

//export sub_48D4F0
func sub_48D4F0(expected, sequence C.ushort) C.int {
	return C.int(bool2int(clientSequenceAlreadyPassed_48D4F0(uint16(expected), uint16(sequence))))
}

//export sub_48D560
func sub_48D560(sequence C.ushort) C.int {
	match, _ := activeClientSequenceQueue().find(uint16(sequence))
	return C.int(bool2int(match != nil && match.Value.(clientSequencePacket).sequence == uint16(sequence)))
}

//export sub_48D5A0
func sub_48D5A0(data *C.nox_seq_const_byte) C.int {
	if data == nil {
		return 0
	}
	p := (*byte)(unsafe.Pointer(data))
	size := 4 + int(*(*byte)(unsafe.Add(unsafe.Pointer(data), 3)))
	return C.int(activeClientSequenceQueue().addEnvelope(unsafe.Slice(p, size)))
}

//export sub_48D660
func sub_48D660() C.int {
	return C.int(dispatchClientSequencePackets_48D660())
}

//export sub_48D740
func sub_48D740() C.int {
	InitClientSequenceQueue_48D740()
	return 0
}

//export sub_48D760
func sub_48D760() {
	ReleaseClientSequenceQueue_48D760()
}

//export sub_48D7B0
func sub_48D7B0() *C.int {
	// GAME.EXE 0048D7B0 walks to the end of the queue and returns nil.
	return nil
}
