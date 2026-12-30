package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// PlayerProtectionChecksum XORs the complete little-endian words in data.
func PlayerProtectionChecksum(data []byte) uint32 {
	return playerProtectionChecksumWords(unsafe.Pointer(unsafe.SliceData(data)), uintptr(len(data)/4))
}

func playerProtectionChecksumWords(data unsafe.Pointer, count uintptr) uint32 {
	var checksum uint32
	for i := uintptr(0); i < count; i++ {
		word := (*[4]byte)(unsafe.Add(data, 4*i))
		checksum ^= binary.LittleEndian.Uint32(word[:])
	}
	return checksum
}

func playerProtectionChecksumRecord(token int32) *playerProtectionRecord {
	if token < minimumPlayerProtectionToken {
		return nil
	}
	return findPlayerProtectionRecord_56F590(uint32(token))
}

func inventoryItemStateChecksum_56FB60(item *server.Object) uint32 {
	if item == nil {
		return 0
	}
	checksum := objectTraceNetCode4E4C00(item)
	checksum ^= uint32(Nox_xxx_unitGetHP_4EE780(item))
	checksum ^= uint32(objectTraceType4E4C10(item))
	data := objectTraceInit4E4C30(item)
	size := objectInitDataSize(item)
	if data != nil {
		checksum ^= playerProtectionChecksumWords(data, uintptr(size>>2))
	}
	id := objectTraceID4E4C80(item)
	return checksum ^ playerProtectionChecksumWords(id, uintptr(alloc.Strlen(id)/4))
}

func updatePlayerProtectionItem(token int32, item *server.Object) int32 {
	if token < minimumPlayerProtectionToken {
		return token
	}
	record := playerProtectionChecksumRecord(token)
	if record == nil {
		return 0
	}
	playerProtectionState.checksum ^= record.value
	checksum := inventoryItemStateChecksum_56FB60(item)
	record.value ^= checksum
	playerProtectionState.checksum ^= record.value
	return int32(playerProtectionState.checksum)
}

func learnedLevelRecordContribution_56FCB0(index, level int32) uint32 {
	if level == 0 {
		return 0
	}
	// The original x86 shift retains the low five bits of the index.
	return uint32(1) << (uint32(index) & 31)
}

func awardPlayerSpellProtection(token, index, level int32) int32 {
	if token < minimumPlayerProtectionToken {
		return token
	}
	record := playerProtectionChecksumRecord(token)
	if record == nil {
		return 0
	}
	playerProtectionState.checksum ^= record.value
	key := playerProtectionState.key
	record.value = ((record.value ^ key) | learnedLevelRecordContribution_56FCB0(index, level)) ^ key
	playerProtectionState.checksum ^= record.value
	return int32(record.value)
}

func checkPlayerSpellProtection(token int32, levels unsafe.Pointer, count int32) bool {
	record := playerProtectionChecksumRecord(token)
	if record == nil {
		return false
	}
	var bits uint32
	for i := int32(1); i < count; i++ {
		word := (*[4]byte)(unsafe.Add(levels, uintptr(i)*4))
		bits |= learnedLevelRecordContribution_56FCB0(i, int32(binary.LittleEndian.Uint32(word[:])))
	}
	return bits^playerProtectionState.key == record.value
}

func Nox_xxx_playerAwardSpellProtectionCRC_56FCE0(token uint32, index, level int) {
	awardPlayerSpellProtection(int32(token), int32(index), int32(level))
}

func Nox_xxx_playerApplyProtectionCRC_56FD50(token uint32, levels unsafe.Pointer, count int) {
	checkPlayerSpellProtection(int32(token), levels, int32(count))
}

func checkPlayerValuesRecord_56FB00(data unsafe.Pointer, length uint32, token int32) int32 {
	record := playerProtectionChecksumRecord(token)
	if record == nil {
		return 0
	}
	var checksum uint32
	if data != nil {
		checksum = playerProtectionChecksumWords(data, uintptr(length>>2))
	}
	return int32(bool2int(checksum^playerProtectionState.key == record.value))
}
