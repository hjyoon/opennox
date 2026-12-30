package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

const inventoryStringSource_5A9108 = `C:\NoxPost\src\Client\Gui\guiinv.c`

func inventoryHoverLabel_40F1D0(key string) *uint16 {
	return loadOriginalLocalizedString_40F1D0(key, inventoryStringSource_5A9108)
}

func inventoryToggleTooltip_466160() int32 {
	key := "OpenInventoryTT"
	if Nox_client_inventoryAnimationState() == 2 {
		key = "CloseInventoryTT"
	}
	SetCursorTooltipUTF16_4776B0(inventoryHoverLabel_40F1D0(key))
	return 1
}

func inventoryAlternateTooltip_4661D0() int32 {
	if shield := InventoryAlternateShieldDrawable(); shield != nil {
		if weapon := inventoryAlternateWeaponDrawable(); weapon != nil {
			weaponName := ClientItemTooltip_4BF050(weapon)
			shieldName := ClientItemTooltip_4BF050(shield)
			SetCursorTooltip_4776B0(weaponName + " / " + shieldName)
		} else {
			SetCursorTooltipUTF16_4776B0(ClientItemTooltipUTF16_4BF050(shield))
		}
	} else if cell := savedAlternateWeaponCell(); cell != nil {
		// The original reads the selected cell's drawable without checking its count.
		SetCursorTooltipUTF16_4776B0(ClientItemTooltipUTF16_4BF050(cell.drawable))
	} else {
		SetCursorTooltipUTF16_4776B0(inventoryHoverLabel_40F1D0("ToolTipWeapon2Area"))
	}
	return 1
}

func inventoryPanelTooltip_466620(packed uint32) int32 {
	point := ntype.Point32{X: int32(uint16(packed)), Y: int32(packed >> 16)}
	SetCursorTooltipUTF16_4776B0(inventoryTooltipText_466660(&point))
	return 1
}

func inventoryTooltipText_466660(point *ntype.Point32) *uint16 {
	if inventoryPointInRect(point, 0x587000, inventoryDollBoundsOffset_5A8490) {
		if memmap.Uint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) == 1 {
			return nil
		}
		slot := inventoryStateEquippedZone465990(*point)
		if slot == -1 {
			return inventoryHoverLabel_40F1D0("DollRegionError")
		}
		if drawable := inventoryStateNativeHeads()[slot]; drawable != nil {
			return ClientItemTooltipUTF16_4BF050(drawable)
		}
		return inventoryHoverLabel_40F1D0("ToolTipDrag")
	}
	if memmap.Uint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) != 0 {
		return nil
	}
	var row, column int32
	switch {
	case inventoryPointInRect(point, 0x587000, inventoryReservedColumnBoundsOffset_5A84B0):
		column = (point.Y - 13) / 50
		row = int32(inventoryRows - 1)
		legacyWords.inventoryClickColumn_6D4A58 = legacyUint32(column)
	case inventoryPointInRect(point, 0x587000, inventoryStorageBoundsOffset_5A84A0):
		column = (point.X - 314) / 50
		scroll := int32(legacyWords.inventoryPanelScrollY_6D7C04)
		// GAME.EXE 0046675D publishes the column before reading Y at 00466763.
		legacyWords.inventoryClickColumn_6D4A58 = legacyUint32(column)
		row = (point.Y + scroll - 13) / 50
	default:
		return nil
	}
	legacyWords.inventoryClickRow_6D4A5C = legacyUint32(row)
	if inventoryStateBounds464B40(column, row) != 0 {
		selectedColumn, selectedRow := legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C
		drawable := inventoryTooltipDrawable(saveInventoryCell(int(int32(selectedRow)), int(int32(selectedColumn))))
		if drawable != nil {
			return ClientItemTooltipUTF16_4BF050(drawable)
		}
	}
	return nil
}

func inventoryStatusTooltip_4667E0(packed uint32) int32 {
	x := int(uint16(packed))
	icon := 0
	for boundary := 40; boundary <= x; boundary += 35 {
		icon++
	}
	playerEffects := memmap.Uint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20)
	// GAME.EXE 0046681E skips bit 31. Hover includes bit 30 even though the tray renderer skips it.
	for spell := range 31 {
		if playerEffects&(uint32(1)<<spell) == 0 {
			continue
		}
		if icon == 0 {
			SetCursorTooltipUTF16_4776B0(spellTitleWide(int(server.EnchantID(spell).Spell())))
			return 1
		}
		icon--
	}
	itemEffects := ClientItemEnchantments_467430()
	for effect := range 6 {
		mask := byte(1) << effect
		if itemEffects&mask == 0 {
			continue
		}
		if icon == 0 {
			SetCursorTooltipUTF16_4776B0((*uint16)(itemEnchantmentTooltipCall413480(mask)))
			return 1
		}
		icon--
	}
	var text *uint16
	if noxflags.HasGame(noxflags.GameModeQuest) {
		point := ntype.Point32{X: int32(x), Y: int32(packed >> 16)}
		switch {
		case inventoryPointInRect(&point, 0x5D4594, inventoryExtraLivesBoundsOffset_6D4A68):
			text = inventoryHoverLabel_40F1D0("thing.db:AnkhGUI")
		case inventoryPointInRect(&point, 0x5D4594, inventorySharedKeyBoundsOffset_6D4A78) && serverKeySharingMode_4BFD30() == 1:
			text = inventoryHoverLabel_40F1D0("GeneralPrint:TooltipKeyIcon")
		}
	}
	SetCursorTooltipUTF16_4776B0(text)
	return 1
}

func inventoryPanelButtonTooltip_466E20(id uint32) int32 {
	var key string
	switch id {
	case 9105:
		key = "JournalModeTT"
	case 9106:
		key = "InventoryModeTT"
	case 9107:
		key = "StatsModeTT"
	case 9108:
		key = "PaperDollModeTT"
	case 9111:
		key = "CloseInventoryTT"
	default:
		return 0
	}
	SetCursorTooltipUTF16_4776B0(inventoryHoverLabel_40F1D0(key))
	return 1
}
