package legacy

/*
#include <stdint.h>

*/
import "C"

//export sub_56F780
func sub_56F780(token C.int, value C.int) C.int32_t {
	return C.int32_t(setPlayerProtectedIntegerStat_56F780(uint32(token), uint32(value)))
}

//export nox_xxx_playerResetProtectionCRC_56F7D0
func nox_xxx_playerResetProtectionCRC_56F7D0(token C.int, value C.int) C.int32_t {
	return C.int32_t(setPlayerProtectedIntegerStat_56F780(uint32(token), uint32(value)))
}

//export sub_56F820
func sub_56F820(token C.int, value C.uchar) C.int32_t {
	return C.int32_t(setPlayerProtectedByteStat_56F820(uint32(token), uint8(value)))
}

//export nox_xxx_protectPlayerHPMana_56F870
func nox_xxx_protectPlayerHPMana_56F870(token C.int, value C.ushort) C.int32_t {
	return C.int32_t(setPlayerProtectedIntegerStat_56F780(uint32(token), uint32(value)))
}

//export sub_56F8C0
func sub_56F8C0(token C.int, value C.float) C.int32_t {
	return C.int32_t(setPlayerProtectedFloatStat_56F8C0(uint32(token), float32(value)))
}

//export sub_56F920
func sub_56F920(token C.int, delta C.int) C.int32_t {
	return C.int32_t(addPlayerProtectedStat(uint32(token), uint32(delta)))
}

//export sub_56F980
func sub_56F980(token C.int, delta C.uchar) C.int32_t {
	return C.int32_t(addPlayerProtectedByteStat_56F980(uint32(token), uint8(delta)))
}

//export nox_xxx_protectMana_56F9E0
func nox_xxx_protectMana_56F9E0(token C.int, delta C.short) C.int32_t {
	return C.int32_t(addPlayerProtectedStat(uint32(token), uint32(delta)))
}

//export sub_56FA40
func sub_56FA40(token C.int, delta C.float) C.int32_t {
	return C.int32_t(addPlayerProtectedExperience_56FA40(uint32(token), float32(delta)))
}
