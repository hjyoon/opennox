package legacy

/*
#include "GAME4_3.h"
*/
import "C"

var objectUseIDs = objectUseIdentities{
	Consume:        C.nox_xxx_useConsume_53EE10,
	ConsumeConfuse: C.nox_xxx_useCiderConfuse_53EF00,
	Cast:           C.nox_xxx_useCast_53ED90,
	Enchant:        C.nox_xxx_useEnchant_53ED60,
	Mushroom:       C.nox_xxx_useMushroom_53ECE0,
	Potion:         C.nox_xxx_usePotion_53EF70,
	FireWand:       C.nox_xxx_useFireWand_53F670,
	Read:           C.nox_xxx_useRead_53F7C0,
	WarpRead:       C.sub_53F830,
	Wand:           C.nox_xxx_useLesserFireballStaff_53F290,
	WandCast:       C.nox_xxx_useWandCastSpell_53F4F0,
	SpellReward:    C.nox_xxx_useSpellReward_53F9E0,
	AbilityReward:  C.nox_xxx_useAbilityReward_53FAE0,
	FieldGuide:     C.sub_53F930,
}
