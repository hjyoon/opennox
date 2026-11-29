//go:build !cgo

package legacy

func foldLegacyStringByte(value byte) byte {
	if value >= 'A' && value <= 'Z' {
		return value + ('a' - 'A')
	}
	return value
}

func foldLegacyStringWide(value uint16) uint32 {
	if value <= 0x7f {
		return uint32(foldLegacyStringByte(byte(value)))
	}
	return uint32(value)
}
