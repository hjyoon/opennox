//go:build !cgo

package legacy

import "unsafe"

var clientDrawHookTokens [35]byte

var clientDrawHookIDs = clientDrawHookIdentities{
	pressurePlate:       unsafe.Pointer(&clientDrawHookTokens[0]),
	blueRainSpark:       unsafe.Pointer(&clientDrawHookTokens[1]),
	pixie:               unsafe.Pointer(&clientDrawHookTokens[2]),
	pixieDust:           unsafe.Pointer(&clientDrawHookTokens[3]),
	particleDrawNative:  unsafe.Pointer(&clientDrawHookTokens[4]),
	bubble:              unsafe.Pointer(&clientDrawHookTokens[5]),
	vortex:              unsafe.Pointer(&clientDrawHookTokens[6]),
	blackPowder:         unsafe.Pointer(&clientDrawHookTokens[7]),
	spiderSpit:          unsafe.Pointer(&clientDrawHookTokens[8]),
	boulder:             unsafe.Pointer(&clientDrawHookTokens[9]),
	glowOrb:             unsafe.Pointer(&clientDrawHookTokens[10]),
	glowOrbMove:         unsafe.Pointer(&clientDrawHookTokens[11]),
	magic:               unsafe.Pointer(&clientDrawHookTokens[12]),
	magicMissle:         unsafe.Pointer(&clientDrawHookTokens[13]),
	magicTailLink:       unsafe.Pointer(&clientDrawHookTokens[14]),
	magicMissleTailLink: unsafe.Pointer(&clientDrawHookTokens[15]),
	magicSparkle:        unsafe.Pointer(&clientDrawHookTokens[16]),
	playerWaypoint:      unsafe.Pointer(&clientDrawHookTokens[17]),
	sphericalShield:     unsafe.Pointer(&clientDrawHookTokens[18]),
	summonEffect:        unsafe.Pointer(&clientDrawHookTokens[19]),
	undeadKiller:        unsafe.Pointer(&clientDrawHookTokens[20]),
	arrow:               unsafe.Pointer(&clientDrawHookTokens[21]),
	weakArrow:           unsafe.Pointer(&clientDrawHookTokens[22]),
	arrowTailLink:       unsafe.Pointer(&clientDrawHookTokens[23]),
	weakArrowTailLink:   unsafe.Pointer(&clientDrawHookTokens[24]),
	blueRain:            unsafe.Pointer(&clientDrawHookTokens[25]),
	levelup:             unsafe.Pointer(&clientDrawHookTokens[26]),
	oblivionUp:          unsafe.Pointer(&clientDrawHookTokens[27]),
	rainOrb:             unsafe.Pointer(&clientDrawHookTokens[28]),
	animateState:        unsafe.Pointer(&clientDrawHookTokens[29]),
	monster:             unsafe.Pointer(&clientDrawHookTokens[30]),
	npc:                 unsafe.Pointer(&clientDrawHookTokens[31]),
	player:              unsafe.Pointer(&clientDrawHookTokens[32]),
	releasedSoul:        unsafe.Pointer(&clientDrawHookTokens[33]),
	vectorAnimate:       unsafe.Pointer(&clientDrawHookTokens[34]),
}
