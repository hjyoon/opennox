package legacy

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func defaultDropRuntime4ED290(outer Server) server.DefaultDropRuntime4ED290 {
	s := outer.S()
	buffRuntime := flagPickupBuffPurgeRuntime4EA7A0(s)
	return server.DefaultDropRuntime4ED290{
		ItemIsDroppable: s.ItemIsDroppable53EBF0,
		ItemDropMask:    s.ItemDropMask53EC80,
		DetachInventory: func(owner, item *server.Object) {
			DetachInventoryItemInWorld_4ED0C0(s, owner, item)
		},
		CreateAt: func(obj, owner *server.Object, point types.Pointf) {
			outer.CreateObjectAt(obj, owner, point)
		},
		DelayedDelete:     outer.DelayedDelete,
		TeamFlagStatus:    teamFlagStatusPublisher_4E82C0(s),
		UseWorldTypeCache: !usesSharedMapState(s),
		GameFlag: func(flag uint32) uint32 {
			if GameFlagsInWorld_40A5B0(s).Has(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		SetDecayTime: func(obj *server.Object, frames uint32) {
			s.DecaySetTime511660(obj, frames)
		},
		BuffOff: func(obj *server.Object, enchant uint32) {
			buffRuntime.BuffOff(obj, server.EnchantID(enchant))
		},
	}
}

var defaultDropCall4ED290 = func(
	owner, item *server.Object,
	point *types.Pointf,
) int32 {
	return defaultDropInServer4ED290(objectDropHost(owner, item), owner, item, point)
}

func defaultDropInServer4ED290(outer Server, owner, item *server.Object, point *types.Pointf) int32 {
	return outer.S().DefaultDrop4ED290(owner, item, point, defaultDropRuntime4ED290(outer))
}

func flagPickupBuffPurgeRuntime4EA7A0(_ *server.Server) server.FlagPickupBuffPurgeRuntime4EA7A0 {
	return server.FlagPickupBuffPurgeRuntime4EA7A0{
		BuffOff: func(obj *server.Object, enchant server.EnchantID) int32 {
			return spellBuffOffLegacy4FF5B0(obj, int32(enchant))
		},
	}
}
