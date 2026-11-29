//go:build !cgo

package legacy

import "unsafe"

var objectDeathTokens [14]byte

var objectDeathIDs = objectDeathIdentities{
	Player:           unsafe.Pointer(&objectDeathTokens[0]),
	Potion:           unsafe.Pointer(&objectDeathTokens[1]),
	ImpEgg:           unsafe.Pointer(&objectDeathTokens[2]),
	Glyph:            unsafe.Pointer(&objectDeathTokens[3]),
	Barrel:           unsafe.Pointer(&objectDeathTokens[4]),
	CreateObject:     unsafe.Pointer(&objectDeathTokens[5]),
	SpawnObject:      unsafe.Pointer(&objectDeathTokens[6]),
	Polyp:            unsafe.Pointer(&objectDeathTokens[7]),
	Marker:           unsafe.Pointer(&objectDeathTokens[8]),
	Weapon:           unsafe.Pointer(&objectDeathTokens[9]),
	Armor:            unsafe.Pointer(&objectDeathTokens[10]),
	Boulder:          unsafe.Pointer(&objectDeathTokens[11]),
	GameBall:         unsafe.Pointer(&objectDeathTokens[12]),
	MonsterGenerator: unsafe.Pointer(&objectDeathTokens[13]),
}
