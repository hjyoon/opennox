package legacy

/*
#include "GAME5_2.h"

typedef const nox_object_t protection_const_object_t;
*/
import "C"

import "unsafe"

//export nox_xxx_protectionStringCRC_56FAC0
func nox_xxx_protectionStringCRC_56FAC0(data *C.int, length C.uint) C.int {
	return C.int(playerProtectionChecksumWords(unsafe.Pointer(data), uintptr(length>>2)))
}

//export nox_xxx_protectionStringCRCLen_56FAE0
func nox_xxx_protectionStringCRCLen_56FAE0(data *C.int, length C.uint) C.int {
	if data == nil {
		return 0
	}
	return nox_xxx_protectionStringCRC_56FAC0(data, length)
}

//export sub_56FB00
func sub_56FB00(data *C.int, length C.uint, token C.int) C.int {
	record := playerProtectionChecksumRecord(int32(token))
	if record == nil {
		return 0
	}
	checksum := uint32(nox_xxx_protectionStringCRCLen_56FAE0(data, length))
	return C.int(bool2int(checksum^playerProtectionState.key == record.value))
}

//export sub_56FB60
func sub_56FB60(item *C.nox_object_t) C.int {
	return C.int(playerProtectionItemChecksum(asObjectS((*nox_object_t)(item))))
}

//export nox_xxx_protect_56FBF0
func nox_xxx_protect_56FBF0(token C.int, item *C.nox_object_t) C.int {
	return C.int(updatePlayerProtectionItem(int32(token), asObjectS((*nox_object_t)(item))))
}

//export nox_xxx_protect_56FC50
func nox_xxx_protect_56FC50(token C.int, item *C.protection_const_object_t) C.int {
	return C.int(updatePlayerProtectionItem(int32(token), asObjectS((*nox_object_t)(unsafe.Pointer(item)))))
}

//export sub_56FCB0
func sub_56FCB0(index, level C.int) C.int {
	return C.int(playerProtectionIndexBit(int32(index), int32(level)))
}

//export nox_xxx_playerAwardSpellProtectionCRC_56FCE0
func nox_xxx_playerAwardSpellProtectionCRC_56FCE0(token, index, level C.int) C.int {
	return C.int(awardPlayerSpellProtection(int32(token), int32(index), int32(level)))
}

//export nox_xxx_playerApplyProtectionCRC_56FD50
func nox_xxx_playerApplyProtectionCRC_56FD50(token C.int, levels unsafe.Pointer, count C.int) C.int {
	return C.int(bool2int(checkPlayerSpellProtection(int32(token), levels, int32(count))))
}
