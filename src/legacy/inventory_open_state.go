package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	inventoryAnimationStateOffset_6D4AA0 = 1049868 // GAME.EXE 0x463855 marks the tray fully open.
	inventoryJournalPanelOffset_6D4AA1   = 1049869 // GAME.EXE 0x463638 reads the journal panel selection.
	inventoryStatsPanelOffset_6D4AA2     = 1049870 // GAME.EXE 0x46366E reads the stats panel selection.
)

func Nox_xxx_clientIsObserver_4372E0() int {
	player := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.localClientPlayerWord_853BB0))
	// The original reads the whole active word, including three reserved bytes.
	return bool2int(player != nil && *(*uint32)(unsafe.Pointer(&player.Active)) == 1 && player.StatusFlags&3 != 0)
}

func Nox_xxx_playerAnimCheck_4372B0() int {
	player := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	return bool2int(player == nil || player.AnimationState == 1 || player.AnimationState == 2 || player.AnimationState == 51)
}

// SetInventoryWeaponHUDVisible_4674B0 updates the weapon HUD at PE32 006D7BD0.
func SetInventoryWeaponHUDVisible_4674B0(visible int) {
	inventoryWindowOwner.weaponHUD.SetHidden(int32(visible) == 0)
}

func OpenInventoryTray_467BB0() { openInventoryTray_467BB0() }

func openInventoryTray_467BB0() int32 {
	if result := EscapeMenuVisible_446360(); result != 0 {
		return int32(result)
	}
	if inGameOptionsVisible() || gameInputBindingsVisible_4C4280() {
		return 1
	}
	if result := memmap.Int32(0x5D4594, InGameHUDHiddenOffset_6E0174); result != 0 {
		return result
	}
	if Nox_xxx_playerAnimCheck_4372B0() != 0 || pauseFXStateNative57AF30.active {
		return 1
	}
	state := memmap.PtrUint8(0x5D4594, inventoryAnimationStateOffset_6D4AA0)
	if *state == 3 || *state == 0 {
		*state = 1
		Nox_xxx_clientPlaySoundSpecial_452D80(789, 100)
	}
	position := legacyWords.inventorySavedGridScrollY_6D7C08
	legacyWords.inventoryPanelScrollY_6D7C04 = position
	return int32(position)
}

func ResetInventoryScrollWhenClosed_467CA0() { resetInventoryScrollWhenClosed_467CA0() }

func resetInventoryScrollWhenClosed_467CA0() int32 {
	if inventoryTrayOpenOrOpening_467C80() {
		return 1
	}
	legacyWords.inventorySavedGridScrollY_6D7C08 = 0
	win := inventoryWindowOwner.slider
	if win == nil {
		return 0
	}
	slider := (*gui.SliderData)(win.WidgetData)
	return int32(gui.EventRespInt(win.DispatchWindowMessage(gui.AsWindowEvent(16394, uintptr(slider.Max), 0))))
}

func inventoryTrayOpenOrOpening_467C80() bool {
	state := Nox_client_inventoryAnimationState()
	return state == 1 || state == 2
}

func InventoryInteractionMode_4675B0() int { return int(int32(inventoryOwner.interactionMode_6D4A9C)) }

func CloseInventoryTray_467C10() int { return bool2int(closeInventoryTray()) }

func Nox_client_toggleInventory_467C60() { toggleInventoryTray() }

func toggleInventoryTray() int32 {
	if inventoryTrayOpenOrOpening_467C80() {
		return int32(bool2int(closeInventoryTray()))
	}
	return openInventoryTray_467BB0()
}

func closeInventoryTray() bool {
	if inventoryOwner.interactionMode_6D4A9C == inventoryShopMode {
		return true
	}
	if !inventoryTrayOpenOrOpening_467C80() {
		return false
	}
	*memmap.PtrUint8(0x5D4594, inventoryAnimationStateOffset_6D4AA0) = 3
	Nox_xxx_clientPlaySoundSpecial_452D80(790, 100)
	if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
		closeInventoryIdentify_462740()
	}
	cancelInventoryDrag_467CD0()
	return true
}

// closeInventoryIdentify_462740 restores the default title and releases capture.
// GAME.EXE PE32 file offset 0x062740.
func closeInventoryIdentify_462740() bool {
	identify := inventoryWindowOwner.identify
	if identify == nil || identify.GetFlags().IsHidden() {
		return false
	}
	identify.SetHidden(true)
	inventoryIdentifyItem_6D7E60, inventoryIdentifyLastItem_6D7E64 = nil, nil
	title := inventoryIdentifyTitleBuffer_6D7E68()
	alloc.StrCopyZero16P(title[:], loadLocalizedString("thing.db:IdentifyDescription", inventoryStringsFile))
	identify.ChildByID(9156).DispatchWindowMessage(gui.AsWindowEvent(16399, 0, 0))
	inventoryWindowOwner.panel.Capture(false)
	inventoryOwner.interactionMode_6D4A9C = inventoryBrowseMode
	GetClient().Nox_client_setCursorType(gui.CursorSelect)
	return true
}

func CancelInventoryDrag_467CD0() { cancelInventoryDrag_467CD0() }

func cancelInventoryDrag_467CD0() bool {
	dragged := clientInventoryDragged
	if dragged != nil {
		column := int32(legacyWords.inventoryClickColumn_6D4A58)
		row := int32(legacyWords.inventoryClickRow_6D4A5C)
		if legacyWords.inventoryDraggingEquippedItem_6D4A94 == 0 && !placeInventoryDrawable_4649B0(dragged, column, row) {
			// 00467D0E reloads the dragged drawable after a failed placement.
			restoreItem := clientInventoryDragged
			data := inventoryDrawableItemData(restoreItem)
			attrs := itemAmountAttributes{
				modifiers:     [4]unsafe.Pointer{data.EffectivenessModifier, data.MaterialModifier, data.FirstEnchantment, data.SecondEnchantment},
				packedCharges: uint32(uint16(data.CurrentCharges)) | uint32(uint16(data.MaxCharges))<<16,
			}
			pickupInventoryItem(restoreItem.NetCode32, restoreItem.TypeIDVal, &attrs)
			// 00467D2A reads the current item again before looking up its cell.
			code := clientInventoryDragged.NetCode32
			if cell, _ := findInventoryCode(code); cell != nil {
				markInventoryEquipped(cell, code)
			}
		}
		setInventoryDragged(nil)
		legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
		GetClient().Cli().ClearDraggedItem_4776A0()
	}
	capture := GetClient().Cli().GUI.Captured()
	if inventoryOwner.root.IsChild(capture) {
		capture.Capture(false)
	}
	return dragged != nil
}

// CancelInventoryAndSpellDrag_478000 cancels inventory first, then releases
// the remaining capture when the original spell drag source is nonzero.
var CancelInventoryAndSpellDrag_478000 = cancelInventoryAndSpellDrag_478000

func cancelInventoryAndSpellDrag_478000() int {
	cancelInventoryDrag_467CD0()
	cli := GetClient().Cli()
	if cli.DraggedSpellSource_477670() != 0 {
		cli.GUI.Captured().Capture(false)
		cli.ClearDraggedSpell_477660()
	}
	return 0
}
