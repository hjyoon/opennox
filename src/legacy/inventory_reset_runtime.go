package legacy

import (
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	inventoryImageJournalLit = 17
	inventoryImageStats      = 21
	inventoryImageStatsLit   = 22
)

var inventoryImageHandles [25]noxrender.ImageHandle
var inventoryExtraLives *ImageRef

func setInventoryQuestExtraLives_463420(lives uint32) {
	*memmap.PtrUint32(0x5D4594, 0x6D4B30-0x5D4594) = lives
}

func loadInventoryImages() *ImageRef {
	names := [len(inventoryImageHandles)]string{
		"InventoryBase", "InventoryIdentifyBase", "InventoryTray1", "InventoryTray2", "InventoryTray3",
		"InventoryTraySpecial", "InventoryTrayIdentifyLit", "InventoryTrayMapLit", "InventoryUpButton",
		"InventoryUpButtonLit", "InventoryDownButton", "InventoryDownButtonLit", "InventorySliderButton",
		"InventorySliderButtonLit", "InventoryEquipRing", "InventoryQuickItemRing", "InventoryCloseButtonLit",
		"InventoryJournalButtonLit", "InventoryInventoryButton", "InventoryInventoryButtonLit",
		"InventoryDollButtonLit", "InventoryStatsButton", "InventoryStatsButtonLit", "GUIFist", "SharedKeyMode",
	}
	for index, name := range names {
		inventoryImageHandles[index] = Nox_xxx_gLoadImg(name).C()
	}
	inventoryExtraLives = Nox_xxx_gLoadAnim("ExtraLives")
	return inventoryExtraLives
}

func ResetClientInventory_467980() { resetClientInventory_467980() }

func resetClientInventory_467980() int32 {
	clear(pendingAlternateWeaponPickups)
	for row := range inventoryRows {
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			if cell.drawable != nil {
				GetClient().FreeDrawable_45A4B0(cell.drawable)
				cell.drawable = nil
			}
			cell.count, cell.equipped, cell.alternate = 0, 0, 0
		}
	}
	setInventoryDragged(nil)
	legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
	closeInventoryIdentify_462740()
	inventoryOwner.interactionMode_6D4A9C = inventoryBrowseMode
	setInventoryAlternate(nil)
	clearInventoryAlternateShield()
	inventoryAlternateHands.pending = nil
	clientItemStorageNative.equippedItemCode = 0
	clear(inventoryStateNativeHeads()[:])
	weaponAwaitingDequip_6D7BF0 = nil
	legacyWords.pendingReturnWeaponCode_6D7BF4 = 0
	setClientItemEnchantmentFlags_467420(0)
	setInventoryPlayerEnchantments_467410(0)
	*memmap.PtrUint32(0x5D4594, InventoryExperienceOffset_6D7C24) = 0
	setInventoryArmorFactorBits_467450(0)
	setClientGoldAmount_467490(0)
	refreshQuickPotionItems_472310()
	return resetInventoryPane_467A1F()
}

func resetInventoryPane_467A1F() int32 {
	legacyWords.inventoryTrayOffsetY_5A83F8 = ^legacyUint32(224) // -225, the closed tray offset.
	*memmap.PtrUint8(0x5D4594, inventoryAnimationStateOffset_6D4AA0) = 0
	*memmap.PtrUint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) = 0
	legacyWords.inventorySavedGridScrollY_6D7C08 = 0
	legacyWords.inventorySavedJournalScrollY_6D7C0C = 0
	legacyWords.inventoryPanelScrollY_6D7C04 = 0
	changeInventoryScrollRange(inventoryGridScrollMax_46633E)
	setInventoryJournalButton_466384()
	return showInventoryDoll_4664CE()
}
