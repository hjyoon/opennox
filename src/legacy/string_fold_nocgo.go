//go:build !cgo

package legacy

func foldLegacyStringByte(value byte) byte {
	if value >= 'A' && value <= 'Z' {
		return value + ('a' - 'A')
	}
	return value
}
