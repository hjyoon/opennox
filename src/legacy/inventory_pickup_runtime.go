package legacy

import (
	"time"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var quickPotionDrawables, _ = alloc.New([3]client.Drawable{})

func refreshQuickPotionItems_472310() *client.Drawable {
	cure, mana := clientTubeState.curePotionType, clientTubeState.bluePotionType
	*memmap.PtrUint16(0x5D4594, quickCureItemTypeOffset_6DECC8+quickPotionCountAfterType) = quickPotionInventoryCount(cure)
	*memmap.PtrUint16(0x5D4594, quickManaItemTypeOffset_6DEAB0+quickPotionCountAfterType) = quickPotionInventoryCount(mana)

	healthCount := memmap.PtrUint16(0x5D4594, quickHealthItemTypeOffset_6DE898+quickPotionCountAfterType)
	var health uint32
	for _, id := range [...]uint32{memmap.Uint32(0x5D4594, redPotionTypeOffset_6DFFE0), clientTubeState.meatType, clientTubeState.redAppleType} {
		*healthCount = quickPotionInventoryCount(id)
		if *healthCount != 0 {
			health = id
			break
		}
	}
	*memmap.PtrUint32(0x5D4594, quickHealthItemTypeOffset_6DE898) = health
	*memmap.PtrUint32(0x5D4594, quickManaItemTypeOffset_6DEAB0) = mana
	*memmap.PtrUint32(0x5D4594, quickCureItemTypeOffset_6DECC8) = cure
	linkQuickPotionDrawable(0, health)
	linkQuickPotionDrawable(1, mana)
	linkQuickPotionDrawable(2, cure)
	if health == 0 {
		return nil
	}
	return &quickPotionDrawables[quickHealthPotionSlot]
}

func quickPotionInventoryCount(typeID uint32) uint16 {
	if cell := firstInventoryItem(typeID); cell != nil {
		return uint16(cell.count)
	}
	return 0
}

func linkQuickPotionDrawable(index int, typeID uint32) {
	drawable := &quickPotionDrawables[index]
	*drawable = client.Drawable{}
	if typeID == 0 {
		return
	}
	cli := GetClient().Cli()
	if thing := cli.Things.TypeByInd(int(int32(typeID))); thing != nil {
		cli.LinkDrawableThing_44D0C0(drawable, thing.Index())
		drawable.ObjFlags |= 0x40000000
	}
}

func clientInventoryIsSpecialThing(typeID uint32) bool {
	switch typeID {
	case legacyAddressableWords.inventoryGoldThingIndex_6D7C34, memmap.Uint32(0x5D4594, questGoldPileThingIndexOffset_6D4A14),
		memmap.Uint32(0x5D4594, questGoldChestThingIndexOffset_6D4A10), legacyAddressableWords.inventoryAutoMapThingIndex_6D7C30,
		legacyAddressableWords.inventoryIdentifyThingIndex_6D7C38:
		return true
	}
	return false
}

func stackPickedUpInventoryItem_461970(code, typeID uint32) (*inventoryCell, int, int) {
	thing := GetClient().Cli().Things.TypeByInd(int(int32(typeID)))
	if thing == nil || thing.ObjClass&0x4000000 != 0 {
		return nil, 0, 0
	}
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			cell := inventoryItemCell(row, column, typeID)
			if cell != nil && cell.count < inventoryStackMax {
				cell.codes[cell.count] = code
				cell.count++
				return cell, row, column
			}
		}
	}
	return nil, 0, 0
}

func insertNewInventoryPickup_4617C0(code, typeID uint32, attrs *itemAmountAttributes, position *ntype.Point32) bool {
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			if cell.count != 0 {
				continue
			}
			drawable := GetClient().NewDrawableForThing_45A240(int(int32(typeID)))
			cell.drawable = drawable
			if drawable == nil {
				printInventoryMessage("DrawablesExhausted")
				return false
			}
			drawable.ObjFlags |= 0x40000000
			cell.codes[0], cell.count = code, 1
			if drawable.ObjClass&0x13001000 != 0 {
				item := inventoryDrawableItemData(drawable)
				item.EffectivenessModifier, item.MaterialModifier = attrs.modifiers[0], attrs.modifiers[1]
				item.FirstEnchantment, item.SecondEnchantment = attrs.modifiers[2], attrs.modifiers[3]
				item.CurrentCharges, item.MaxCharges = int16(attrs.packedCharges), int16(attrs.packedCharges>>16)
			}
			if position != nil {
				position.X, position.Y = int32(column), int32(row)
			}
			// A swap can remember an empty shield hand in an empty alternate slot.
			if inventoryStateHasClass461930() != 0 && savedAlternateWeaponCell() == nil && inventoryAlternateHands.shield == 0 &&
				(drawable.ObjClass&0x1000 != 0 || drawable.ObjClass&0x1000000 != 0 && drawable.ObjSubClass&2 == 0) &&
				inventoryAlternateWeaponAllowed(drawable.TypeIDVal) {
				selectInventoryAlternateWeapon(cell, 0)
			}
			return true
		}
	}
	return false
}

func pickupInventoryItem(code, typeID uint32, attrs *itemAmountAttributes) bool {
	if clientInventoryIsSpecialThing(typeID) {
		return true
	}
	cell, row, column := stackPickedUpInventoryItem_461970(code, typeID)
	if cell != nil {
		if cell.drawable.ObjClass&0x10 != 0 {
			refreshQuickPotionItems_472310()
		}
	} else {
		var position ntype.Point32
		if !insertNewInventoryPickup_4617C0(code, typeID, attrs, &position) {
			printInventoryMessage("InventoryFull")
			return false
		}
		row, column = int(position.Y), int(position.X)
		drawable := saveInventoryCell(row, column).drawable
		if drawable.ObjClass&0x10 != 0 {
			refreshQuickPotionItems_472310()
		}
		if drawable.ObjClass&0x03001000 != 0 {
			legacyWords.inventorySavedGridScrollY_6D7C08 = 0
			if row >= 3 {
				legacyWords.inventorySavedGridScrollY_6D7C08 = legacyUint32(10 * (5*row - 10))
			}
		}
	}
	if thing := GetClient().Cli().Things.TypeByInd(int(int32(typeID))); thing != nil && thing.ObjClass&0x01001000 != 0 {
		setInventoryPickupCell_4673F0(int32(column), int32(row))
	}
	return true
}

func inventoryAlternateWeaponAllowed(typeID uint32) bool {
	projectile := GetServer().S().Modif.WeaponDefinitionByType_413250(int(typeID))
	player := LocalClientPlayer_853BB0()
	return projectile == nil || player != nil && projectile.AllowedClassMask&(byte(1)<<player.PlayerClass()) != 0
}

func selectPickedUpWeaponAndShield(code, typeID uint32) {
	pickup, ok := pendingAlternateWeaponPickups[code]
	delete(pendingAlternateWeaponPickups, code)
	if !ok || pickup.typeID != typeID || !time.Now().Before(pickup.expires) ||
		inventoryAlternateHands.pending != nil || weaponAwaitingDequip_6D7BF0 != nil {
		return
	}
	current := inventoryCurrentHandCodes()
	equippedShield := current[inventoryShieldHand]
	if current[inventoryWeaponHand] == 0 || equippedShield == 0 || !inventoryAlternateWeaponAllowed(typeID) {
		return
	}
	cell, index := findInventoryCode(code)
	if cell == nil || cell.drawable == nil {
		return
	}
	if savedAlternateWeaponCell() != cell || index != 0 {
		selectInventoryAlternateWeapon(cell, index)
	}
	if inventoryAlternateHands.shield == 0 {
		selectInventoryAlternateShield(equippedShield)
	}
}

func setInventoryPickupCell_4673F0(column, row int32) {
	*memmap.PtrInt32(0x5D4594, 1062580) = column
	*memmap.PtrInt32(0x5D4594, 1062584) = row
}
