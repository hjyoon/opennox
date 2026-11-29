//go:build !cgo

package legacy

import "unsafe"

var monsterCallbackTokens [26]byte

var monsterCallbackIDs = monsterCallbackIdentities{
	strikeOgre:           unsafe.Pointer(&monsterCallbackTokens[0]),
	strikeScorpion:       unsafe.Pointer(&monsterCallbackTokens[1]),
	strikeVileZombie:     unsafe.Pointer(&monsterCallbackTokens[2]),
	strikeStoneGolem:     unsafe.Pointer(&monsterCallbackTokens[3]),
	strikeMechGolem:      unsafe.Pointer(&monsterCallbackTokens[4]),
	strikeWasp:           unsafe.Pointer(&monsterCallbackTokens[5]),
	strikeSpider:         unsafe.Pointer(&monsterCallbackTokens[6]),
	strikeSpittingSpider: unsafe.Pointer(&monsterCallbackTokens[7]),
	strikeGhost:          unsafe.Pointer(&monsterCallbackTokens[8]),
	strikeBomber:         unsafe.Pointer(&monsterCallbackTokens[9]),
	strikeDefault:        unsafe.Pointer(&monsterCallbackTokens[10]),
	deadEmberDemon:       unsafe.Pointer(&monsterCallbackTokens[11]),
	deadDemon:            unsafe.Pointer(&monsterCallbackTokens[12]),
	deadImp:              unsafe.Pointer(&monsterCallbackTokens[13]),
	deadMechGolem:        unsafe.Pointer(&monsterCallbackTokens[14]),
	deadGolem:            unsafe.Pointer(&monsterCallbackTokens[15]),
	deadBomber:           unsafe.Pointer(&monsterCallbackTokens[16]),
	deadSpider:           unsafe.Pointer(&monsterCallbackTokens[17]),
	deadSkeleton:         unsafe.Pointer(&monsterCallbackTokens[18]),
	deadSkeletonLord:     unsafe.Pointer(&monsterCallbackTokens[19]),
	deadTroll:            unsafe.Pointer(&monsterCallbackTokens[20]),
	dieArcher:            unsafe.Pointer(&monsterCallbackTokens[21]),
	dieOgre:              unsafe.Pointer(&monsterCallbackTokens[22]),
	dieSwordsman:         unsafe.Pointer(&monsterCallbackTokens[23]),
	dieUrchinShaman:      unsafe.Pointer(&monsterCallbackTokens[24]),
	dieOgreWarlord:       unsafe.Pointer(&monsterCallbackTokens[25]),
}
