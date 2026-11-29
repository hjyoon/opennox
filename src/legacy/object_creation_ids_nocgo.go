//go:build !cgo

package legacy

import "unsafe"

var objectCreationTokens [23]byte

var objectCreationIDs = objectCreationIdentities{
	createMonster:          unsafe.Pointer(&objectCreationTokens[0]),
	createArmor:            unsafe.Pointer(&objectCreationTokens[1]),
	createWeapon:           unsafe.Pointer(&objectCreationTokens[2]),
	createObelisk:          unsafe.Pointer(&objectCreationTokens[3]),
	createAnim:             unsafe.Pointer(&objectCreationTokens[4]),
	createTrigger:          unsafe.Pointer(&objectCreationTokens[5]),
	createMonsterGenerator: unsafe.Pointer(&objectCreationTokens[6]),
	createRewardMarker:     unsafe.Pointer(&objectCreationTokens[7]),
	initMonster:            unsafe.Pointer(&objectCreationTokens[8]),
	initPlayer:             unsafe.Pointer(&objectCreationTokens[9]),
	initProjectile:         unsafe.Pointer(&objectCreationTokens[10]),
	initGrunt:              unsafe.Pointer(&objectCreationTokens[11]),
	initSkeleton:           unsafe.Pointer(&objectCreationTokens[12]),
	initSpark:              unsafe.Pointer(&objectCreationTokens[13]),
	initFrog:               unsafe.Pointer(&objectCreationTokens[14]),
	initChest:              unsafe.Pointer(&objectCreationTokens[15]),
	initBoulder:            unsafe.Pointer(&objectCreationTokens[16]),
	initTower:              unsafe.Pointer(&objectCreationTokens[17]),
	initBreak:              unsafe.Pointer(&objectCreationTokens[18]),
	initMonsterGenerator:   unsafe.Pointer(&objectCreationTokens[19]),
	initSkull:              unsafe.Pointer(&objectCreationTokens[20]),
	initDirection:          unsafe.Pointer(&objectCreationTokens[21]),
	initGold:               unsafe.Pointer(&objectCreationTokens[22]),
}
