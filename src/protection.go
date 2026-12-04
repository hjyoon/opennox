package opennox

import (
	"encoding/binary"
	"unicode/utf16"

	"github.com/opennox/opennox/v1/legacy"
)

func protectInt(value int) uint32 { // nox_xxx_protectionCreateInt_56F400
	if legacy.Nox_xxx_protectionCreateStructForInt_56F280(legacy.NextPlayerProtectionToken_83AB18(), value) != 0 {
		token := uint32(legacy.NextPlayerProtectionToken_83AB18())
		legacy.AdvancePlayerProtectionToken_83AB18()
		return token
	}
	return 0
}

func protectFloat32(value float32) uint32 { // nox_xxx_protectionCreateFloat_56F440
	if legacy.Nox_xxx_protectionCreateStructForFloat_56F480(legacy.NextPlayerProtectionToken_83AB18(), value) != 0 {
		token := uint32(legacy.NextPlayerProtectionToken_83AB18())
		legacy.AdvancePlayerProtectionToken_83AB18()
		return token
	}
	return 0
}

func protectUint16(value uint16) uint32 {
	return protectInt(int(value))
}

func protectUint32(value uint32) uint32 {
	return protectInt(int(value))
}

func protectBytes(data []byte) uint32 { // nox_xxx_protectionStringCRC_56FAC0 or nox_xxx_protectionStringCRCLen_56FAE0
	return legacy.PlayerProtectionChecksum(data)
}

func protectStr(str string) uint32 {
	return protectBytes([]byte(str))
}

func protectWStr(str string) uint32 {
	out := utf16.Encode([]rune(str))
	data := make([]byte, 2*len(out))
	for i, v := range out {
		binary.LittleEndian.PutUint16(data[2*i:], v)
	}
	return protectBytes(data)
}
