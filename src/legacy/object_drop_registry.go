package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

type dropHandlerIdentities struct {
	defaultDrop  unsafe.Pointer
	armor        unsafe.Pointer
	weapon       unsafe.Pointer
	treasure     unsafe.Pointer
	glyph        unsafe.Pointer
	potion       unsafe.Pointer
	trap         unsafe.Pointer
	food         unsafe.Pointer
	crown        unsafe.Pointer
	audEvent     unsafe.Pointer
	ankhTradable unsafe.Pointer
}

func init() {
	server.RegisterObjectDrop("DefaultDrop", dropHandlerIDs.defaultDrop, func(owner, item *server.Object, point *types.Pointf) int32 {
		return defaultDropCall4ED290(owner, item, point)
	})
	server.RegisterObjectDrop("ArmorDrop", dropHandlerIDs.armor, func(owner, item *server.Object, point *types.Pointf) int32 {
		return armorDropCall53EB70(owner, item, point)
	})
	server.RegisterObjectDrop("WeaponDrop", dropHandlerIDs.weapon, func(owner, item *server.Object, point *types.Pointf) int32 {
		return weaponDropCall53AB10(owner, item, point)
	})
	server.RegisterObjectDrop("TreasureDrop", dropHandlerIDs.treasure, treasureDropCall4ED710)
	server.RegisterObjectDrop("GlyphDrop", dropHandlerIDs.glyph, glyphDropCall4ED500)
	server.RegisterObjectDrop("PotionDrop", dropHandlerIDs.potion, potionDropCall4EDDE0)
	server.RegisterObjectDrop("TrapDrop", dropHandlerIDs.trap, trapDropCall4ED580)
	server.RegisterObjectDrop("FoodDrop", dropHandlerIDs.food, foodDropCall4EDE50)
	server.RegisterObjectDrop("CrownDrop", dropHandlerIDs.crown, crownDropCall4ED5E0)
	server.RegisterObjectDrop("AudEventDrop", dropHandlerIDs.audEvent, audEventDropCall4EE2F0)
	server.RegisterObjectDrop("AnkhTradableDrop", dropHandlerIDs.ankhTradable, ankhTradableDropCall4EE370)
}

func Nox_xxx_dropDefault_4ED290(owner, item *server.Object, point *types.Pointf) int {
	return int(defaultDropCall4ED290(owner, item, point))
}
