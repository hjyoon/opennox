//go:build !cgo

package legacy

import "unsafe"

var floorDrawTokens [4]byte

var floorDrawIDs = floorDrawIdentities{
	texturedTile: unsafe.Pointer(&floorDrawTokens[0]),
	texturedEdge: unsafe.Pointer(&floorDrawTokens[1]),
	solidTile:    unsafe.Pointer(&floorDrawTokens[2]),
	noEdge:       unsafe.Pointer(&floorDrawTokens[3]),
}
