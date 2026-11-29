//go:build !cgo

package legacy

import "unsafe"

var game3ConfigTokens [12]byte

var game3ConfigIDs = [...]unsafe.Pointer{
	unsafe.Pointer(&game3ConfigTokens[0]),
	unsafe.Pointer(&game3ConfigTokens[1]),
	unsafe.Pointer(&game3ConfigTokens[2]),
	unsafe.Pointer(&game3ConfigTokens[3]),
	unsafe.Pointer(&game3ConfigTokens[4]),
	unsafe.Pointer(&game3ConfigTokens[5]),
	unsafe.Pointer(&game3ConfigTokens[6]),
	unsafe.Pointer(&game3ConfigTokens[7]),
	unsafe.Pointer(&game3ConfigTokens[8]),
	unsafe.Pointer(&game3ConfigTokens[9]),
	unsafe.Pointer(&game3ConfigTokens[10]),
	unsafe.Pointer(&game3ConfigTokens[11]),
}
