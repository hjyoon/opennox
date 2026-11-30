package legacy

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func inventoryCapacity(thingType uint32, incoming int32) int32 {
	var available int32
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			count := int32(cell.count)
			if count == 0 {
				available++
				continue
			}
			item := cell.drawable
			if item == nil || item.TypeIDVal != thingType || item.ObjClass&0x4000000 != 0 {
				continue
			}
			limit := int32(31)
			if item.ObjClass&0x10 != 0 {
				limit = 3
				if noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
					limit = 9
				}
			}
			if incoming+count <= limit {
				available++
			}
		}
	}
	return available
}

func Nox_xxx_playerCanCarryItem_513B00(a1 *server.Object, a2 *server.Object) {
	s := GetServer().S()
	glyph := memmap.PtrUint32(0x5D4594, 2386856)
	if *glyph == 0 {
		*glyph = uint32(s.Types.IndByID("Glyph"))
	}
	s.PlayerCanCarryItem513B00(a1, a2, *glyph, server.PlayerCanCarryItemRuntime513B00{
		InventoryCapacity: func(typeID uint16, amount int32) int32 {
			return inventoryCapacity(uint32(typeID), amount)
		},
		PickupCount: func() int32 { return int32(legacyWords.dword_5d4594_2386848) },
		ItemCost:    s.ShopItemCostNoMerchant50E3D0,
		RandomPoint: func(radius float32, center, output *types.Pointf) {
			s.RandomReachablePointAroundInto4ED970(radius, center, output)
		},
		Drop:          objectDropDispatchCall4ED790,
		AlreadyWarned: func() bool { return legacyWords.dword_5d4594_2386852 != 0 },
		Warn: func(owner *server.Object) {
			s.NetPriMsgToPlayer(owner, "pickup.c:CarryingTooMuch", 0)
			legacyWords.dword_5d4594_2386852 = 1
		},
	})
}
