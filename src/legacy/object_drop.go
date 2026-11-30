package legacy

/*
#include "GAME3_3.h"
#include "GAME4_3.h"
#include "ankh_tradable_drop_4ee370.h"
#include "aud_event_drop_4ee2f0.h"
#include "crown_drop_4ed5e0.h"
#include "food_drop_4ede50.h"
#include "glyph_drop_4ed500.h"
#include "potion_drop_4edde0.h"
#include "trap_drop_4ed580.h"
#include "treasure_drop_4ed710.h"
*/
import "C"

var dropHandlerIDs = dropHandlerIdentities{
	defaultDrop:  C.nox_xxx_dropDefault_4ED290,
	armor:        C.nox_xxx_dropArmor_53EB70,
	weapon:       C.nox_xxx_dropWeapon_53AB10,
	treasure:     C.nox_xxx_dropTreasure_4ED710,
	glyph:        C.nox_GlyphDrop_4ED500,
	potion:       C.sub_4EDDE0,
	trap:         C.nox_xxx_dropTrap_4ED580,
	food:         C.nox_xxx_dropFood_4EDE50,
	crown:        C.nox_xxx_dropCrown_4ED5E0,
	audEvent:     C.nox_objectDropAudEvent_4EE2F0,
	ankhTradable: C.nox_xxx_dropAnkhTradable_4EE370,
}
