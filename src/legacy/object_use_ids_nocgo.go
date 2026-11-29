//go:build !cgo

package legacy

import "unsafe"

var objectUseTokens [14]byte

var objectUseIDs = objectUseIdentities{
	Consume:        unsafe.Pointer(&objectUseTokens[0]),
	ConsumeConfuse: unsafe.Pointer(&objectUseTokens[1]),
	Cast:           unsafe.Pointer(&objectUseTokens[2]),
	Enchant:        unsafe.Pointer(&objectUseTokens[3]),
	Mushroom:       unsafe.Pointer(&objectUseTokens[4]),
	Potion:         unsafe.Pointer(&objectUseTokens[5]),
	FireWand:       unsafe.Pointer(&objectUseTokens[6]),
	Read:           unsafe.Pointer(&objectUseTokens[7]),
	WarpRead:       unsafe.Pointer(&objectUseTokens[8]),
	Wand:           unsafe.Pointer(&objectUseTokens[9]),
	WandCast:       unsafe.Pointer(&objectUseTokens[10]),
	SpellReward:    unsafe.Pointer(&objectUseTokens[11]),
	AbilityReward:  unsafe.Pointer(&objectUseTokens[12]),
	FieldGuide:     unsafe.Pointer(&objectUseTokens[13]),
}
