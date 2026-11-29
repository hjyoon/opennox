//go:build !cgo

package legacy

import "unsafe"

var objectDamageTokens [13]byte

var objectDamageIDs = objectDamageIdentities{
	Default:          unsafe.Pointer(&objectDamageTokens[0]),
	Skeleton:         unsafe.Pointer(&objectDamageTokens[1]),
	Player:           unsafe.Pointer(&objectDamageTokens[2]),
	Stone:            unsafe.Pointer(&objectDamageTokens[3]),
	MechGolem:        unsafe.Pointer(&objectDamageTokens[4]),
	Flammable:        unsafe.Pointer(&objectDamageTokens[5]),
	BlackPowder:      unsafe.Pointer(&objectDamageTokens[6]),
	Armor:            unsafe.Pointer(&objectDamageTokens[7]),
	Weapon:           unsafe.Pointer(&objectDamageTokens[8]),
	Ball:             unsafe.Pointer(&objectDamageTokens[9]),
	MonsterGenerator: unsafe.Pointer(&objectDamageTokens[10]),
	DefaultSound:     unsafe.Pointer(&objectDamageTokens[11]),
	PlayerSound:      unsafe.Pointer(&objectDamageTokens[12]),
}
