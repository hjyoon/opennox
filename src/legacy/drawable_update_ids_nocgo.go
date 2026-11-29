//go:build !cgo

package legacy

import "unsafe"

var drawableUpdateTokens [28]byte

var drawableUpdateIDs = drawableUpdateIdentities{
	deathBall:        unsafe.Pointer(&drawableUpdateTokens[0]),
	deathBallSmall:   unsafe.Pointer(&drawableUpdateTokens[1]),
	deathBallCharge:  unsafe.Pointer(&drawableUpdateTokens[2]),
	magic:            unsafe.Pointer(&drawableUpdateTokens[3]),
	vortex:           unsafe.Pointer(&drawableUpdateTokens[4]),
	meteor:           unsafe.Pointer(&drawableUpdateTokens[5]),
	fist:             unsafe.Pointer(&drawableUpdateTokens[6]),
	colorLight:       unsafe.Pointer(&drawableUpdateTokens[7]),
	undeadKiller:     unsafe.Pointer(&drawableUpdateTokens[8]),
	monsterGenerator: unsafe.Pointer(&drawableUpdateTokens[9]),
	cloud:            unsafe.Pointer(&drawableUpdateTokens[10]),
	cloudRise:        unsafe.Pointer(&drawableUpdateTokens[11]),
	shortCloud:       unsafe.Pointer(&drawableUpdateTokens[12]),
	linearSprite:     unsafe.Pointer(&drawableUpdateTokens[13]),
	linearOrb:        unsafe.Pointer(&drawableUpdateTokens[14]),
	heal:             unsafe.Pointer(&drawableUpdateTokens[15]),
	charm:            unsafe.Pointer(&drawableUpdateTokens[16]),
	fireball:         unsafe.Pointer(&drawableUpdateTokens[17]),
	fireballStrong:   unsafe.Pointer(&drawableUpdateTokens[18]),
	fireballMedium:   unsafe.Pointer(&drawableUpdateTokens[19]),
	fireballWeak:     unsafe.Pointer(&drawableUpdateTokens[20]),
	fireballSmall:    unsafe.Pointer(&drawableUpdateTokens[21]),
	drainMana:        unsafe.Pointer(&drawableUpdateTokens[22]),
	manaBombCharge:   unsafe.Pointer(&drawableUpdateTokens[23]),
	teleportWake:     unsafe.Pointer(&drawableUpdateTokens[24]),
	sparkleTrail:     unsafe.Pointer(&drawableUpdateTokens[25]),
	magicMissile:     unsafe.Pointer(&drawableUpdateTokens[26]),
	manaBombOrb:      unsafe.Pointer(&drawableUpdateTokens[27]),
}
