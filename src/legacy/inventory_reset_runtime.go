package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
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
	*memmap.PtrUint8(0x5D4594, inventoryItemEnchantmentsOffset_6D7C1C) = 0
	*memmap.PtrUint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20) = 0
	*memmap.PtrUint32(0x5D4594, InventoryExperienceOffset_6D7C24) = 0
	*memmap.PtrUint32(0x5D4594, inventoryArmorFactorOffset_6D7C28) = 0
	clientUIWords.localPlayerGold_6D7C2C = 0
	refreshQuickPotionItems()
	legacyWords.inventoryTrayOffsetY_5A83F8 = ^legacyUint32(224) // -225, the closed tray offset.
	*memmap.PtrUint8(0x5D4594, inventoryAnimationStateOffset_6D4AA0) = 0
	*memmap.PtrUint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) = 0
	legacyWords.inventorySavedGridScrollY_6D7C08 = 0
	legacyWords.inventorySavedJournalScrollY_6D7C0C = 0
	legacyWords.inventoryPanelScrollY_6D7C04 = 0
	scroll := inventoryWindowOwner.slider
	if scroll != nil && scroll.WidgetData != nil {
		slider := (*gui.SliderData)(scroll.WidgetData)
		scroll.DispatchWindowMessage(gui.AsWindowEvent(16395, 0, 850))
		scroll.DispatchWindowMessage(gui.AsWindowEvent(16394, uintptr(slider.Max-uint32(legacyWords.inventoryPanelScrollY_6D7C04)), 0))
	}
	journal := inventoryWindowOwner.journal
	windowFieldImage(journal, nil, 1)
	windowFieldImage(journal, unsafe.Pointer(inventoryImageHandles[inventoryImageJournalLit]), 3)
	journal.SetID(9105)
	*memmap.PtrUint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) = 0
	stats := inventoryWindowOwner.stats
	windowFieldImage(stats, unsafe.Pointer(inventoryImageHandles[inventoryImageStats]), 1)
	windowFieldImage(stats, unsafe.Pointer(inventoryImageHandles[inventoryImageStatsLit]), 3)
	stats.SetID(9107)
	weapon := inventoryWindowOwner.weapon
	if weapon == nil {
		return -2
	}
	weapon.Show()
	return 0
}
