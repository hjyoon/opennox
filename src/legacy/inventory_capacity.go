package legacy

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func checkInventoryItemCapacity_467B00(thingType uint32, incoming int32) int32 {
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

// CoopPickupFrameOffset_81B130 records the frame that owns the per-frame
// counters cleared together by GAME.EXE 00511E85.
const CoopPickupFrameOffset_81B130 = uintptr(2386844)

// ResetCoopPickupForNewFrame_513A27 starts a new per-frame pickup count and
// warning. GAME.EXE PE32 file offset 0x113A27.
func ResetCoopPickupForNewFrame_513A27(frame uint32) {
	pickupFrame := memmap.PtrUint32(0x5D4594, CoopPickupFrameOffset_81B130)
	if *pickupFrame != frame {
		*pickupFrame = frame
		SetCoopPickupCount_81B134(0)
		SetCoopCarryLimitWarned_81B138(0)
	}
}

const coopCarryLimitGlyphTypeOffset_81B13C = uintptr(2386856)

func EnforcePlayerCarryLimit_513B00(owner, item *server.Object) {
	s := GetServer().S()
	glyph := memmap.PtrUint32(0x5D4594, coopCarryLimitGlyphTypeOffset_81B13C)
	if *glyph == 0 {
		*glyph = uint32(s.Types.IndByID("Glyph"))
	}
	s.PlayerCanCarryItem513B00(owner, item, *glyph, server.PlayerCanCarryItemRuntime513B00{
		InventoryCapacity: func(typeID uint16, amount int32) int32 {
			return checkInventoryItemCapacity_467B00(uint32(typeID), amount)
		},
		PickupCount: func() int32 { return int32(legacyWords.coopPickupCount_81B134) },
		ItemCost:    s.ShopItemCostNoMerchant50E3D0,
		RandomPoint: func(radius float32, center, output *types.Pointf) {
			s.RandomReachablePointAroundInto4ED970(radius, center, output)
		},
		Drop:          objectDropDispatchCall4ED790,
		AlreadyWarned: func() bool { return legacyWords.coopCarryLimitWarned_81B138 != 0 },
		Warn: func(owner *server.Object) {
			s.NetPriMsgToPlayer(owner, "pickup.c:CarryingTooMuch", 0)
			legacyWords.coopCarryLimitWarned_81B138 = 1
		},
	})
}
