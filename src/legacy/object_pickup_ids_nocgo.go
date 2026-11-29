//go:build !cgo

package legacy

import "unsafe"

var objectPickupTokens [16]byte

var objectPickupIDs = objectPickupIdentities{
	Default:      unsafe.Pointer(&objectPickupTokens[0]),
	Food:         unsafe.Pointer(&objectPickupTokens[1]),
	Use:          unsafe.Pointer(&objectPickupTokens[2]),
	Trap:         unsafe.Pointer(&objectPickupTokens[3]),
	Treasure:     unsafe.Pointer(&objectPickupTokens[4]),
	Armor:        unsafe.Pointer(&objectPickupTokens[5]),
	Weapon:       unsafe.Pointer(&objectPickupTokens[6]),
	Oblivion:     unsafe.Pointer(&objectPickupTokens[7]),
	Potion:       unsafe.Pointer(&objectPickupTokens[8]),
	Gold:         unsafe.Pointer(&objectPickupTokens[9]),
	Ammo:         unsafe.Pointer(&objectPickupTokens[10]),
	SpellBook:    unsafe.Pointer(&objectPickupTokens[11]),
	AbilityBook:  unsafe.Pointer(&objectPickupTokens[12]),
	Crown:        unsafe.Pointer(&objectPickupTokens[13]),
	AudEvent:     unsafe.Pointer(&objectPickupTokens[14]),
	AnkhTradable: unsafe.Pointer(&objectPickupTokens[15]),
}
