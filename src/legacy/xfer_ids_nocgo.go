//go:build !cgo

package legacy

import "unsafe"

var objectXferTokens [28]byte

var objectXferIDs = objectXferIdentities{
	Default:           unsafe.Pointer(&objectXferTokens[0]),
	SpellPagePedestal: unsafe.Pointer(&objectXferTokens[1]),
	SpellReward:       unsafe.Pointer(&objectXferTokens[2]),
	AbilityReward:     unsafe.Pointer(&objectXferTokens[3]),
	FieldGuide:        unsafe.Pointer(&objectXferTokens[4]),
	Readable:          unsafe.Pointer(&objectXferTokens[5]),
	Exit:              unsafe.Pointer(&objectXferTokens[6]),
	Door:              unsafe.Pointer(&objectXferTokens[7]),
	Trigger:           unsafe.Pointer(&objectXferTokens[8]),
	Monster:           unsafe.Pointer(&objectXferTokens[9]),
	Hole:              unsafe.Pointer(&objectXferTokens[10]),
	Transporter:       unsafe.Pointer(&objectXferTokens[11]),
	Elevator:          unsafe.Pointer(&objectXferTokens[12]),
	ElevatorShaft:     unsafe.Pointer(&objectXferTokens[13]),
	Mover:             unsafe.Pointer(&objectXferTokens[14]),
	Glyph:             unsafe.Pointer(&objectXferTokens[15]),
	InvisibleLight:    unsafe.Pointer(&objectXferTokens[16]),
	Sentry:            unsafe.Pointer(&objectXferTokens[17]),
	Weapon:            unsafe.Pointer(&objectXferTokens[18]),
	Armor:             unsafe.Pointer(&objectXferTokens[19]),
	Team:              unsafe.Pointer(&objectXferTokens[20]),
	Gold:              unsafe.Pointer(&objectXferTokens[21]),
	Ammo:              unsafe.Pointer(&objectXferTokens[22]),
	NPC:               unsafe.Pointer(&objectXferTokens[23]),
	Obelisk:           unsafe.Pointer(&objectXferTokens[24]),
	ToxicCloud:        unsafe.Pointer(&objectXferTokens[25]),
	MonsterGenerator:  unsafe.Pointer(&objectXferTokens[26]),
	RewardMarker:      unsafe.Pointer(&objectXferTokens[27]),
}
