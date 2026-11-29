package legacy

import "math"

func Nox_xxx_protectionCreateStructForInt_56F280(token, value int) int {
	return int(createPlayerProtectionRecord(uint32(token), uint32(value)))
}

func Nox_xxx_protectionCreateStructForFloat_56F480(token int, value float32) int {
	return int(createPlayerProtectionRecord(uint32(token), math.Float32bits(value)))
}

func Nox_xxx_protectData_56F5C0() {
	remaskPlayerProtectionRecords()
}

func Sub_56F3B0() {
	clearPlayerProtectionRecords()
}
