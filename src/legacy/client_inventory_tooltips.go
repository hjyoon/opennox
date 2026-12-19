package legacy

import (
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func inventoryAskInfoWide(drawable *client.Drawable) *uint16 {
	return clientItemTooltipWide_4BF050(drawable, clientItemTooltipDepsFactory_4BF050())
}

func inventoryToggleTooltip() int32 {
	if Nox_client_inventoryAnimationState() == 2 {
		SetCursorTooltipUTF16_4776B0(inventoryLocalizedString("CloseInventoryTT"))
	} else {
		SetCursorTooltipUTF16_4776B0(inventoryLocalizedString("OpenInventoryTT"))
	}
	return 1
}

func inventoryAlternateTooltip() int32 {
	weapon, shield := inventoryAlternateWeaponDrawable(), InventoryAlternateShieldDrawable()
	switch {
	case weapon != nil && shield != nil:
		weaponName := alloc.GoString16(inventoryAskInfoWide(weapon))
		shieldName := alloc.GoString16(inventoryAskInfoWide(shield))
		SetCursorTooltip_4776B0(weaponName + " / " + shieldName)
	case weapon != nil:
		SetCursorTooltipUTF16_4776B0(inventoryAskInfoWide(weapon))
	case shield != nil:
		SetCursorTooltipUTF16_4776B0(inventoryAskInfoWide(shield))
	default:
		SetCursorTooltipUTF16_4776B0(inventoryLocalizedString("ToolTipWeapon2Area"))
	}
	return 1
}

func inventoryPanelTooltip(packed uint32) int32 {
	point := ntype.Point32{X: int32(uint16(packed)), Y: int32(packed >> 16)}
	SetCursorTooltipUTF16_4776B0(inventoryTooltipText(&point))
	return 1
}

func inventoryTooltipText(point *ntype.Point32) *uint16 {
	if inventoryPointInRect(point, 0x587000, inventoryDollBoundsOffset_5A8490) {
		if memmap.Uint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) == 1 {
			return nil
		}
		slot := inventoryStateEquippedZone465990(*point)
		if slot == -1 {
			return inventoryLocalizedString("DollRegionError")
		}
		if drawable := inventoryStateNativeHeads()[slot]; drawable != nil {
			return inventoryAskInfoWide(drawable)
		}
		return inventoryLocalizedString("ToolTipDrag")
	}
	if memmap.Uint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) != 0 {
		return nil
	}
	var row, column int32
	switch {
	case inventoryPointInRect(point, 0x587000, inventoryReservedColumnBoundsOffset_5A84B0):
		column = (point.Y - 13) / 50
		row = int32(inventoryRows - 1)
	case inventoryPointInRect(point, 0x587000, inventoryStorageBoundsOffset_5A84A0):
		column, row = clientInventoryStorageIndex(point)
	default:
		return nil
	}
	legacyWords.inventoryClickColumn_6D4A58 = legacyUint32(column)
	legacyWords.inventoryClickRow_6D4A5C = legacyUint32(row)
	if inventoryStateBounds464B40(column, row) != 0 {
		drawable := inventoryTooltipDrawable(saveInventoryCell(int(row), int(column)))
		if drawable != nil {
			return inventoryAskInfoWide(drawable)
		}
	}
	return nil
}

func inventoryStatusTooltip(packed uint32) int32 {
	x := int(uint16(packed))
	icon := 0
	for boundary := 40; boundary <= x; boundary += 35 {
		icon++
	}
	for spell := range 31 {
		if memmap.Uint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20)&(uint32(1)<<spell) == 0 {
			continue
		}
		if icon == 0 {
			SetCursorTooltipUTF16_4776B0(spellTitleWide(int(server.EnchantID(spell).Spell())))
			return 1
		}
		icon--
	}
	for effect := range 6 {
		mask := byte(1) << effect
		if ClientItemEnchantments_467430()&mask == 0 {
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
			text = inventoryLocalizedString("thing.db:AnkhGUI")
		case inventoryPointInRect(&point, 0x5D4594, inventorySharedKeyBoundsOffset_6D4A78) && serverKeySharingMode_716624 == 1:
			text = inventoryLocalizedString("GeneralPrint:TooltipKeyIcon")
		}
	}
	SetCursorTooltipUTF16_4776B0(text)
	return 1
}

func inventoryPanelButtonTooltip(id uint32) int32 {
	var text *uint16
	switch id {
	case 9105:
		text = inventoryLocalizedString("JournalModeTT")
	case 9106:
		text = inventoryLocalizedString("InventoryModeTT")
	case 9107:
		text = inventoryLocalizedString("StatsModeTT")
	case 9108:
		text = inventoryLocalizedString("PaperDollModeTT")
	case 9111:
		text = inventoryLocalizedString("CloseInventoryTT")
	default:
		return 0
	}
	SetCursorTooltipUTF16_4776B0(text)
	return 1
}
