//go:build !cgo

package legacy

import "unsafe"

var clientEquipmentDrawTokens [6]byte

var clientEquipmentDrawIDs = clientEquipmentDrawIdentities{
	weapon:          unsafe.Pointer(&clientEquipmentDrawTokens[0]),
	armor:           unsafe.Pointer(&clientEquipmentDrawTokens[1]),
	weaponAnimation: unsafe.Pointer(&clientEquipmentDrawTokens[2]),
	armorAnimation:  unsafe.Pointer(&clientEquipmentDrawTokens[3]),
	flag:            unsafe.Pointer(&clientEquipmentDrawTokens[4]),
	base:            unsafe.Pointer(&clientEquipmentDrawTokens[5]),
}
