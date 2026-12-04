//go:build !cgo

package legacy

import "unsafe"

// Duration records retain these identities for dispatch through the Go spell services.
var durationCallbackTokens [53]byte

func SpellShieldCreatePointer_52F5A0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[0])
}
func SpellTeleportToTargetUpdatePointer_530B70() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[1])
}
func SpellTeleportPopCreatePointer_530820() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[2])
}
func SpellCharmCreatePointer_5011F0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[3])
}
func SpellCharmDestroyPointer_501690() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[4])
}
func SpellCharmUpdatePointer_5013E0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[5])
}
func SpellFirewalkUpdatePointer_52ED40() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[6])
}
func SpellManaBombUpdatePointer_5310C0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[7])
}
func SpellManaBombCreatePointer_530F90() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[8])
}
func SpellChainLightningUpdatePointer_52F8A0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[9])
}
func SpellChainLightningCreatePointer_52F820() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[10])
}
func SpellPlasmaUpdatePointer_531600() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[11])
}
func SpellPlasmaCreatePointer_531580() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[12])
}
func SpellBlinkUpdatePointer_530380() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[13])
}
func SpellBlinkCreatePointer_530310() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[14])
}
func SpellMoonglowCreatePointer_531A00() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[15])
}
func SpellDrainManaUpdatePointer_52E210() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[16])
}
func SpellLightningCreatePointer_52E820() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[17])
}
func SpellLightningUpdatePointer_52E850() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[18])
}
func SpellTagCreatePointer_530160() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[19])
}
func SpellTurnUndeadCreatePointer_531310() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[20])
}
func SpellTurnUndeadDestroyPointer_531420() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[21])
}
func SpellTurnUndeadUpdatePointer_531410() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[22])
}
func SpellWallCreatePointer_4FFA90() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[23])
}
func SpellWallDestroyPointer_500080() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[24])
}
func SpellWallUpdatePointer_500070() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[25])
}
func SpellSummonDestroyPointer_5011C0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[26])
}
func SpellSummonUpdatePointer_5010D0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[27])
}
func SpellSummonCreatePointer_500DA0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[28])
}

// SpellLightningDestroyPointer_52ED30 identifies the no-op destroy callback.
func SpellLightningDestroyPointer_52ED30() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[29])
}
func SpellForceOfNatureCreatePointer_52EF30() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[30])
}
func SpellForceOfNatureUpdatePointer_52EFD0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[31])
}
func SpellForceOfNatureDestroyPointer_52F1D0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[32])
}
func SpellGreaterHealCreatePointer_52F220() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[33])
}
func SpellGreaterHealUpdatePointer_52F2E0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[34])
}
func SpellChannelLifeUpdatePointer_52F460() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[35])
}
func SpellShieldUpdatePointer_52F650() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[36])
}
func SpellShieldDestroyPointer_52F670() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[37])
}
func SpellChainLightningDestroyPointer_530100() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[38])
}
func SpellTagUpdatePointer_530250() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[39])
}
func SpellTagDestroyPointer_530270() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[40])
}
func SpellTeleportToMarkCreatePointer_5305D0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[41])
}
func SpellTeleportToMarkUpdatePointer_530650() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[42])
}
func SpellTeleportPopUpdatePointer_530880() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[43])
}
func SpellTeleportToTargetCreatePointer_530A30() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[44])
}
func SpellSwapCreatePointer_530CA0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[45])
}
func SpellSwapUpdatePointer_530D30() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[46])
}
func SpellManaBombDestroyPointer_531290() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[47])
}
func SpellOvalShieldCreatePointer_531490() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[48])
}
func SpellOvalShieldUpdatePointer_5314F0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[49])
}
func SpellOvalShieldDestroyPointer_531560() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[50])
}
func SpellPlasmaDestroyPointer_5319E0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[51])
}
func SpellMoonglowDestroyPointer_531AF0() unsafe.Pointer {
	return unsafe.Pointer(&durationCallbackTokens[52])
}
