package opennox

import (
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// readScriptInventoryHead_5138B0 returns the script ID of the item at
// Object +0x1F8. GAME.EXE PE32 file offset 0x1138B0.
func readScriptInventoryHead_5138B0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	headItem := script.PopObject().FirstItem()
	script.PushI32(int32(headItem.ScriptID()))
	return 0
}

// readScriptNextInventoryItem_5138E0 returns the script ID of the item
// linked at Object +0x1F0. GAME.EXE PE32 file offset 0x1138E0.
func readScriptNextInventoryItem_5138E0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	nextItem := script.PopObject().NextItem()
	script.PushI32(int32(nextItem.ScriptID()))
	return 0
}

// scriptInventoryContainsItem_513910 resolves the holder before the item.
// GAME.EXE PE32 file offset 0x113910.
func scriptInventoryContainsItem_513910(vm noxscript.VM) int {
	script := vm.(*noxScript)
	itemHandle := int(script.PopI32())
	holder := script.PopObject()
	item := script.ScriptToObject(itemHandle)
	script.PushBool(holder != nil && item != nil && holder.HasItem(item))
	return 0
}

// readScriptItemHolder_513960 reads the holder at Object +0x1EC.
// GAME.EXE PE32 file offset 0x113960.
func readScriptItemHolder_513960(vm noxscript.VM) int {
	script := vm.(*noxScript)
	var holderID int32
	if item := script.PopObject(); item != nil {
		holderID = int32(item.InvHolder.ScriptID())
	}
	script.PushI32(holderID)
	return 0
}

type scriptPickupTypeIndices struct {
	goldTypeIndex_81B140           uint32 // GAME.EXE 005139B8 stores the Gold type.
	questGoldPileTypeIndex_81B144  uint32 // GAME.EXE 005139C7 stores the QuestGoldPile type.
	questGoldChestTypeIndex_81B148 uint32 // GAME.EXE 005139D4 stores the QuestGoldChest type.
}

// pickUpScriptInventoryItem_5139A0 primes the type indices before popping
// the operands. It resolves the holder first and pushes the whole result
// from 004F36F0. GAME.EXE PE32 file offset 0x1139A0.
func pickUpScriptInventoryItem_5139A0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	world := script.s
	pickupTypes := &script.pickupTypes
	if pickupTypes.goldTypeIndex_81B140 == 0 {
		pickupTypes.goldTypeIndex_81B140 = uint32(world.Types.IndByID("Gold"))
		pickupTypes.questGoldPileTypeIndex_81B144 = uint32(world.Types.IndByID("QuestGoldPile"))
		pickupTypes.questGoldChestTypeIndex_81B148 = uint32(world.Types.IndByID("QuestGoldChest"))
	}
	itemHandle := int(script.PopI32())
	holder := script.PopObject()
	item := script.ScriptToObject(itemHandle)
	if holder == nil || item == nil {
		script.PushI32(0)
		return 0
	}

	if noxflags.HasGame(noxflags.GameModeCoop) && holder.Class().Has(object.ClassPlayer) {
		legacy.ResetCoopPickupForNewFrame_513A27(world.Frame())
		// 00513A6F reads the holder's type at Object +0x04.
		holderType := uint32(holder.TypeInd)
		if holderType != pickupTypes.goldTypeIndex_81B140 &&
			holderType != pickupTypes.questGoldPileTypeIndex_81B144 &&
			holderType != pickupTypes.questGoldChestTypeIndex_81B148 {
			legacy.EnforcePlayerCarryLimit_513B00(holder, item)
		}
	}
	result := placeInventoryItemRaw_4F36F0(world, holder, item, 1, 1)
	// Pickup callbacks can change the class, mode or item's type.
	if result == 1 && holder.Class().Has(object.ClassPlayer) && noxflags.HasGame(noxflags.GameModeCoop) &&
		uint32(item.TypeInd) != pickupTypes.goldTypeIndex_81B140 {
		legacy.IncrementCoopPickupCount_81B134()
	}
	script.PushI32(result)
	return 0
}

// dropScriptInventoryItem_513C10 resolves the holder before the item and
// pushes the full result of 004ED930. GAME.EXE PE32 file offset 0x113C10.
func dropScriptInventoryItem_513C10(vm noxscript.VM) int {
	script := vm.(*noxScript)
	itemHandle := int(script.PopI32())
	holder := script.PopObject()
	item := script.ScriptToObject(itemHandle)
	var result int32
	if holder != nil && item != nil {
		result = int32(legacy.Nox_xxx_invForceDropItem_4ED930(holder, item))
	}
	script.PushI32(result)
	return 0
}
