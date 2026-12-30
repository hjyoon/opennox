package blobdata

import "math/bits"

// ApproxSqrt32_48C730 uses the original 0048C730 table to approximate a square root.
func ApproxSqrt32_48C730(value uint32) uint32 {
	// Normalize by powers of four so each pair of input bits corresponds to
	// one shift of the resulting root.
	power := (bits.Len32(value|1) - 1) / 2
	var index uint32
	if power < 3 {
		index = value << (6 - 2*power)
	} else {
		index = value >> (2*power - 6)
	}
	const sqrtTableOffset_5AD134 = 0x5AD134 - 0x587000
	root := uint32(data587000[sqrtTableOffset_5AD134+index])
	if power < 7 {
		return root >> (7 - power)
	}
	return root << (power - 7)
}

// ApproxDistance32_48C6B0 uses the low DWORD of the squared displacement.
// GAME.EXE 0048C690 and 0048C6B0 both pass that word to 0048C730.
func ApproxDistance32_48C6B0(deltaX, deltaY int32) uint32 {
	squared := uint32(deltaX)*uint32(deltaX) + uint32(deltaY)*uint32(deltaY)
	return ApproxSqrt32_48C730(squared)
}

func ApproxPointDistance32_48C690(x1, y1, x2, y2 int32) uint32 {
	return ApproxDistance32_48C6B0(x2-x1, y2-y1)
}
