package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

const (
	inventoryPassThroughUpperOffset_5A84C0 = 0x5A84C0 - 0x587000 // Returned by GAME.EXE 004676B0.
	inventoryPassThroughLowerOffset_5A84D0 = 0x5A84D0 - 0x587000 // Returned by GAME.EXE 004676C0.
	inventoryDragOriginOffset_6D7C40       = 0x6D7C40 - 0x5D4594 // X at 00464FD5, Y at 00464FDB.
)

func clientInventoryStorageIndex(point *ntype.Point32) (column, row int32) {
	return (point.X - 314) / 50, int32((uint32(point.Y) + uint32(legacyWords.inventoryPanelScrollY_6D7C04) - 13) / 50)
}

// InventoryPassThroughContains checks the two closed rectangles used by
// GAME.EXE 00464F42 for inventory input and 0046BF5C for the world cursor.
func InventoryPassThroughContains(point *ntype.Point32) bool {
	return inventoryPointInRect(point, 0x587000, inventoryPassThroughUpperOffset_5A84C0) ||
		inventoryPointInRect(point, 0x587000, inventoryPassThroughLowerOffset_5A84D0)
}

func handleInventoryPointer_464BD0(event int, packed uintptr) int32 {
	screen := ntype.Point32{X: int32(uint16(packed)), Y: int32(packed >> 16)}
	local := inventoryLocalPoint(screen)
	if BookRewardActive_45D9B0() != 0 || Nox_client_inventoryAnimationState() != 2 {
		return 1
	}
	switch event {
	case 5:
		if Nox_xxx_playerAnimCheck_4372B0() != 0 {
			return 1
		}
		return clientInventoryPress(&local)
	case 7:
		if Nox_xxx_playerAnimCheck_4372B0() != 0 || inventoryOwner.interactionMode_6D4A9C == inventoryShopMode {
			return 1
		}
		if memmap.Uint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) == 0 &&
			inventoryPointInRect(&local, 0x587000, inventoryReservedColumnBoundsOffset_5A84B0) && (local.Y-13)/50 == 1 {
			if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
				closeInventoryIdentify_462740()
			} else {
				openInventoryIdentify_465CA0()
			}
			return 1
		}
		fallthrough
	case 6:
		if Nox_xxx_playerAnimCheck_4372B0() != 0 || inventoryOwner.interactionMode_6D4A9C == inventoryShopMode {
			return 1
		}
		clientInventoryRelease(&screen, &local)
		return 1
	case 8:
		return 1
	case 9:
		if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
			closeInventoryIdentify_462740()
			return 1
		}
		return 0
	case 19, 20:
		if Nox_xxx_playerAnimCheck_4372B0() != 0 {
			return 1
		}
		if InventoryPassThroughContains(&local) {
			return int32(bool2int(inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode))
		}
		button := inventoryWindowOwner.scrollUp
		if event == 20 {
			button = inventoryWindowOwner.scrollDown
		}
		inventoryWindowOwner.panel.DispatchWindowMessage(gui.AsWindowPointerEvent(16391, unsafe.Pointer(button), 0))
		return 1
	default:
		return int32(bool2int(inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode))
	}
}

func clientInventoryPress(local *ntype.Point32) int32 {
	switch inventoryOwner.interactionMode_6D4A9C {
	case inventoryIdentifyMode:
		if inventoryPointInRect(local, 0x587000, inventoryStorageBoundsOffset_5A84A0) {
			column, row := clientInventoryStorageIndex(local)
			if inventoryStateBounds464B40(column, row) != 0 {
				inventoryIdentifyItem_6D7E60 = inventoryTooltipDrawable(saveInventoryCell(int(row), int(column)))
			}
		} else if clientUIWords.shopActive_6E0914 != 0 && clientUIWords.shopMode_6E0918 == ShopModeStock && inventoryPointInRect(local, 0x5D4594, shopStockBoundsOffset_6E0820) {
			inventoryIdentifyItem_6D7E60 = shopInventoryTooltipDrawable(local)
		}
	case inventoryShopMode:
		if inventoryPointInRect(local, 0x587000, inventoryStorageBoundsOffset_5A84A0) {
			column, row := clientInventoryStorageIndex(local)
			if inventoryStateBounds464B40(column, row) != 0 {
				cell := saveInventoryCell(int(row), int(column))
				if drawable := inventoryTooltipDrawable(cell); drawable != nil {
					sendShopItemPacket(30, uint16(drawable.NetCode32))
				}
			}
		}
	default:
		if memmap.Uint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) == 1 && inventoryPointInRect(local, 0x587000, inventoryDollBoundsOffset_5A8490) {
			return 1
		}
		if InventoryPassThroughContains(local) {
			return 0
		}
		if memmap.Uint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) != 0 {
			return 1
		}
		inventoryWindowOwner.panel.Capture(true)
		if clientUIWords.shopMode_6E0918 == ShopModeSell {
			requestInventoryShopSell(local)
		} else {
			beginInventoryPointerDrag_4658A0(local)
		}
		if dragged := clientInventoryDragged; dragged != nil {
			GetClient().Cli().SetDraggedItem_477690(dragged)
			MarkLegacyInputSlotFrame_4160D0(0)
			*memmap.PtrT[ntype.Point32](0x5D4594, inventoryDragOriginOffset_6D7C40) = *local
			Nox_xxx_clientPlaySoundSpecial_452D80(791, 100)
		}
	}
	return 1
}

func clientInventoryRelease(screen, local *ntype.Point32) {
	if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
		if GetClient().Cli().CursorPrev == 7 {
			closeInventoryIdentify_462740()
			return
		}
	} else {
		inventoryWindowOwner.panel.Capture(false)
	}
	if inventoryOwner.interactionMode_6D4A9C == inventoryWorldTargetMode {
		clientInventoryCheckWorldTarget(screen)
		return
	}
	dragged := clientInventoryDragged
	if dragged == nil {
		return
	}
	defer clientInventoryFinishDrag(dragged)

	fromColumn := int32(legacyWords.inventoryClickColumn_6D4A58)
	fromRow := int32(legacyWords.inventoryClickRow_6D4A5C)
	if !inventoryPanelContains(screen) || InventoryPassThroughContains(local) {
		clientInventoryDropOutside(dragged, screen, fromColumn, fromRow)
		return
	}
	dragOrigin := memmap.PtrT[ntype.Point32](0x5D4594, inventoryDragOriginOffset_6D7C40)
	dx, dy := dragOrigin.X-local.X, dragOrigin.Y-local.Y
	inStorage := inventoryPointInRect(local, 0x587000, inventoryStorageBoundsOffset_5A84A0)
	if !LegacyInputSlotElapsed_4160F0(0, uint32(gameFPS()/3)) && dx*dx+dy*dy < 100 {
		if inStorage {
			clientInventoryUseFromCell(dragged, fromColumn, fromRow)
			placeInventoryDrawable_4649B0(dragged, fromColumn, fromRow)
		}
		return
	}
	if inventoryPointInRect(local, 0x587000, inventoryDollBoundsOffset_5A8490) && memmap.Uint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) == 0 {
		if legacyWords.inventoryDraggingEquippedItem_6D4A94 == 0 {
			sendInventoryItem(netmsg.MSG_TRY_EQUIP, dragged)
			placeInventoryDrawable_4649B0(dragged, fromColumn, fromRow)
		}
		return
	}
	if !inStorage || clientInventoryIsSpecialThing(dragged.TypeIDVal) {
		placeInventoryDrawable_4649B0(dragged, fromColumn, fromRow)
		return
	}
	column, row := clientInventoryStorageIndex(local)
	legacyWords.inventoryDropColumn_6D4A60, legacyWords.inventoryDropRow_6D4A64 = legacyUint32(column), legacyUint32(row)
	if inventoryStateBounds464B40(column, row) == 0 {
		return
	}
	destination := saveInventoryCell(int(row), int(column))
	if legacyWords.inventoryDraggingEquippedItem_6D4A94 != 0 {
		*memmap.PtrUint32(0x5D4594, 1049860) = 1
		if item := destination.drawable; destination.count != 0 && item != nil && clientInventoryEquipmentMatches(item, dragged) {
			item.NetCode32 = destination.codes[0]
			sendInventoryItem(netmsg.MSG_TRY_EQUIP, item)
		} else {
			sendInventoryItem(netmsg.MSG_TRY_DEQUIP, dragged)
		}
		return
	}
	source := saveInventoryCell(int(fromRow), int(fromColumn))
	if source.count != 0 || !placeInventoryDrawable_4649B0(dragged, column, row) {
		placeInventoryDrawable_4649B0(dragged, fromColumn, fromRow)
		return
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(792, 100)
	if source.alternate != 0 {
		destination.alternate, source.alternate = source.alternate, 0
		storeAlternateInventoryCell_6D7BE4(destination)
	}
	compactClientInventory_461B50()
}

func clientInventoryEquipmentMatches(a, b *client.Drawable) bool {
	return a.ObjClass&0x2000000 != 0 && b.ObjClass&0x2000000 != 0 && a.ObjSubClass == b.ObjSubClass ||
		a.ObjClass&0x1001000 != 0 && b.ObjClass&0x1001000 != 0
}

func clientInventoryUseFromCell(dragged *client.Drawable, column, row int32) {
	if tradeActive_716D98 != 0 {
		return
	}
	if dragged.ObjClass&0x3001000 == 0 {
		sendInventoryItem(netmsg.MSG_TRY_USE, dragged)
		return
	}
	cell := saveInventoryCell(int(row), int(column))
	switch {
	case cell.alternate != 0:
		setInventoryAlternate(nil)
		cell.alternate = 0
	case cell.equipped != 0:
		sendInventoryItem(netmsg.MSG_TRY_DEQUIP, dragged)
	default:
		keyEquipInventoryItem(column, row)
	}
}

func clientInventoryCheckWorldTarget(screen *ntype.Point32) {
	defer func() { inventoryOwner.interactionMode_6D4A9C = inventoryBrowseMode }()
	world := ViewportScreenToWorld_473970(inventoryImagePoint(screen))
	target := GetClient().Nox_drawable_find(world, 20)
	if target == nil {
		printInventoryMessage("NoObject")
		return
	}
	center := ViewportScreenToWorld_473970(image.Pt(int(clientDisplayStorageNative.width)/2, int(clientDisplayStorageNative.height)/2))
	dx := int32(center.X) - int32(target.WorldPosition.X)
	dy := int32(center.Y) - int32(target.WorldPosition.Y)
	if dx*dx+dy*dy > 5625 {
		printInventoryMessage("ObjectTooFar")
	}
}

func clientInventoryDropOutside(dragged *client.Drawable, screen *ntype.Point32, column, row int32) {
	world := ViewportScreenToWorld_473970(inventoryImagePoint(screen))
	if legacyWords.inventoryDraggingEquippedItem_6D4A94 == 1 {
		if tradeActive_716D98 == 0 {
			dropDraggedInventoryItem(world)
		}
		return
	}
	count := saveInventoryCell(int(row), int(column)).count
	if count != 0 {
		inventoryWindowOwner.panel.Capture(false)
		var attrs *itemAmountAttributes
		if dragged.ObjClass&0x13001000 != 0 {
			attrs = (*itemAmountAttributes)(unsafe.Pointer(inventoryDrawableItemData(dragged)))
		}
		itemAmountSetPrice_4C05F0(0, 0)
		openItemAmount(inventoryLocalizedString("DropLabel"), screen.X, screen.Y,
			dragged.NetCode32, dragged.TypeIDVal, attrs, uint32(count)+1, 0, inventoryDropAction, itemAmountAction{})
	} else if tradeActive_716D98 == 0 {
		dropDraggedInventoryItem(world)
	}
	if legacyWords.inventoryDraggingEquippedItem_6D4A94 == 0 {
		placeInventoryDrawable_4649B0(dragged, column, row)
	}
}
func handleInventoryAlternatePointer_464770(event int, packed uintptr) int32 {
	if inventoryOwner.interactionMode_6D4A9C == inventoryShopMode {
		return 1
	}
	switch input.MouseStateCode(event) {
	case input.NOX_MOUSE_LEFT_DOWN, input.NOX_MOUSE_LEFT_PRESSED:
		return 1
	case input.NOX_MOUSE_LEFT_DRAG_END:
		if dragged := clientInventoryDragged; dragged != nil {
			inside := inventoryPanelContains(&ntype.Point32{X: int32(uint16(packed)), Y: int32(uint32(packed) >> 16)})
			clearCapture := !inside || clientInventoryReleaseOnAlternate(dragged)
			clientInventoryFinishDrag(dragged)
			if !clearCapture {
				return 1
			}
		}
		inventoryWindowOwner.panel.Capture(false)
		return 1
	case input.NOX_MOUSE_LEFT_UP:
		if savedAlternateWeaponCell() != nil || inventoryAlternateHands.shieldSelected {
			SwapAlternateEquipment_4672C0()
		}
		return 1
	case input.NOX_MOUSE_RIGHT_DOWN:
		win := inventoryWindowOwner.weapon
		if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode || win == nil {
			return 0
		}
		if inventoryAlternateHands.pending != nil {
			return 1
		}
		weapon := inventoryAlternateWeaponDrawable()
		shield := InventoryAlternateShieldDrawable()
		if weapon == nil || shield != nil && int(uint16(packed)) >= win.GlobalPos().X+win.Size().X/2 {
			clearInventoryAlternateShield()
		} else {
			setInventoryAlternate(nil)
			if shield == nil {
				clearInventoryAlternateShield()
			}
		}
		inventoryAlternateHands.emptyWeapon = false
		return 1
	}
	return 0
}

func clientInventoryReleaseOnAlternate(dragged *client.Drawable) bool {
	weapon := dragged.Class().HasAny(equipmentWeaponClasses)
	shield := inventoryShieldDrawable(dragged)
	if legacyWords.inventoryDraggingEquippedItem_6D4A94 != 0 {
		switch {
		case shield:
			selectInventoryAlternateShield(dragged.NetCode32)
		case weapon && inventoryAlternateHands.pending == nil:
			if dragged == inventoryCurrentWeapon_4615C0() {
				if cell, index := findInventoryCode(dragged.NetCode32); cell != nil {
					selectInventoryAlternateWeapon(cell, index)
				}
			} else if savedAlternateWeaponCell() != nil {
				SwapAlternateEquipment_4672C0()
			} else {
				weaponAwaitingDequip_6D7BF0 = dragged
				sendInventoryItem(netmsg.MSG_TRY_DEQUIP, dragged)
			}
		}
		return true
	}
	column := int32(legacyWords.inventoryClickColumn_6D4A58)
	row := int32(legacyWords.inventoryClickRow_6D4A5C)
	if inventoryStateBounds464B40(column, row) == 0 {
		return true
	}
	if (!weapon && !shield) || inventoryAlternateHands.pending != nil {
		placeInventoryDrawable_4649B0(dragged, column, row)
		return true
	}
	if shield {
		if placeInventoryDrawable_4649B0(dragged, column, row) {
			selectInventoryAlternateShield(dragged.NetCode32)
		}
		return true
	}
	cell := saveInventoryCell(int(row), int(column))
	if clientInventoryAmmo(dragged.TypeIDVal) == 2 {
		if cell.equipped != 0 {
			placeInventoryDrawable_4649B0(dragged, column, row)
			return true
		}
		ammo4 := findEquippedDrawableByType_461600(uint32(GetServer().S().Weapons.WeaponTypeIndexForEquipBit_415840(4)))
		ammo8 := findEquippedDrawableByType_461600(uint32(GetServer().S().Weapons.WeaponTypeIndexForEquipBit_415840(8)))
		if ammo4 == nil && ammo8 == nil {
			placeInventoryDrawable_4649B0(dragged, column, row)
			return false
		}
	}
	if placeInventoryDrawable_4649B0(dragged, column, row) {
		selectInventoryAlternateWeapon(cell, uint32(cell.count)-1)
	}
	return true
}

func clientInventoryFinishDrag(dragged *client.Drawable) {
	GetClient().Cli().ClearDraggedItem_4776A0()
	if legacyWords.inventoryDraggingEquippedItem_6D4A94 == 0 {
		GetClient().FreeDrawable_45A4B0(dragged)
	}
	setInventoryDragged(nil)
	legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
}

func handleInventoryFramePointer_464BB0(event int) int32 {
	return int32(bool2int(event != 8 && event != 12 && event != 16))
}

func inventoryPointInRect(point *ntype.Point32, base, offset uintptr) bool {
	return guiGeometryPointInRect4281F0(point, memmap.PtrT[[4]int32](base, offset)) != 0
}

func inventoryImagePoint(point *ntype.Point32) image.Point {
	return image.Pt(int(point.X), int(point.Y))
}

func inventoryLocalPoint(point ntype.Point32) ntype.Point32 {
	pos := inventoryWindowOwner.panel.GlobalPos()
	return ntype.Point32{X: point.X - int32(pos.X), Y: point.Y - int32(pos.Y)}
}

func inventoryPanelContains(point *ntype.Point32) bool {
	win := inventoryWindowOwner.panel
	pos, size := win.GlobalPos(), win.Size()
	x, y := int32(pos.X), int32(pos.Y)
	return point.X >= x && point.X <= x+int32(size.X) &&
		point.Y >= y && point.Y <= y+int32(size.Y)
}

func inventoryTooltipDrawable(cell *inventoryCell) *client.Drawable {
	if cell == nil || cell.count == 0 || cell.drawable == nil {
		return nil
	}
	cell.drawable.NetCode32 = cell.codes[0]
	return cell.drawable
}

func shopInventoryTooltipDrawable(point *ntype.Point32) *client.Drawable {
	column := (uint32(point.X) - memmap.Uint32(0x5D4594, shopStockBoundsOffset_6E0820)) / 50
	row := (uint32(point.Y) - memmap.Uint32(0x5D4594, shopStockBoundsOffset_6E0820+4) + clientItemStorageNative.shopScroll) / 50
	cell := shopStockAt(int(min(row, shopRows-1)), int(min(column, shopCols-1)))
	if cell.count == 0 {
		return nil
	}
	cell.drawable.NetCode32 = cell.netCodes[0]
	return cell.drawable
}

func requestInventoryShopSell(point *ntype.Point32) int32 {
	if !inventoryPointInRect(point, 0x587000, inventoryStorageBoundsOffset_5A84A0) {
		return 0
	}
	column := (uint32(point.X) - 314) / 50
	row := (uint32(point.Y) + uint32(legacyWords.inventoryPanelScrollY_6D7C04) - 13) / 50
	if column >= inventoryColumns || row >= inventoryRows {
		return 0
	}
	cell := saveInventoryCell(int(row), int(column))
	if cell.count == 0 {
		return 0
	}
	const words = (unsafe.Offsetof(inventoryCell{}.count) - unsafe.Offsetof(inventoryCell{}.codes)) / 4
	var code uint32
	if int(cell.count) <= int(words) {
		code = unsafe.Slice(&cell.codes[0], words)[cell.count-1]
	}
	return int32(sendShopItemPacket(28, uint16(code)))
}

func beginInventoryPointerDrag_4658A0(point *ntype.Point32) {
	if Nox_client_inventoryAnimationState() != 2 {
		return
	}
	switch {
	case inventoryPointInRect(point, 0x587000, inventoryDollBoundsOffset_5A8490):
		var dragged *client.Drawable
		if slot := inventoryStateEquippedZone465990(*point); slot >= 0 {
			dragged = inventoryStateNativeHeads()[slot]
		}
		setInventoryDragged(dragged)
		legacyWords.inventoryDraggingEquippedItem_6D4A94 = legacyUint32(bool2int(dragged != nil))
	case inventoryPointInRect(point, 0x587000, inventoryReservedColumnBoundsOffset_5A84B0):
		legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
		if (point.Y-13)/50 == 2 {
			ToggleMinimap_473610()
		}
	default:
		legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
		if inventoryPointInRect(point, 0x587000, inventoryStorageBoundsOffset_5A84A0) {
			column, row := (point.X-314)/50, (point.Y+int32(legacyWords.inventoryPanelScrollY_6D7C04)-13)/50
			setInventoryClickCell(column, row)
			if inventoryStateBounds464B40(column, row) != 0 {
				updateInventoryDragSprite()
			}
		}
	}
}

func setInventoryClickCell(column, row int32) {
	legacyWords.inventoryClickColumn_6D4A58 = legacyUint32(column)
	legacyWords.inventoryClickRow_6D4A5C = legacyUint32(row)
}

func updateInventoryDragSprite() {
	cell := saveInventoryCell(int(legacyWords.inventoryClickRow_6D4A5C), int(legacyWords.inventoryClickColumn_6D4A58))
	if cell.count == 0 {
		return
	}
	dragged := cloneInventoryDrawable(cell.drawable)
	setInventoryDragged(dragged)
	if dragged == nil {
		printInventoryMessage("DrawablesExhausted")
		return
	}
	dragged.NetCode32 = cell.codes[0]
	removeInventoryStackEntry_461E60(cell, 0)
}

func dropDraggedInventoryItem(position image.Point) int32 {
	dragged := clientInventoryDragged
	if dragged == nil {
		return 0
	}
	packet := [7]byte{byte(netmsg.MSG_TRY_DROP)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(objectFieldDrawableCode578B00(dragged)))
	binary.LittleEndian.PutUint16(packet[3:], uint16(position.X))
	binary.LittleEndian.PutUint16(packet[5:], uint16(position.Y))
	return queueInventoryPacket(packet[:])
}

func keyEquipInventoryItem(column, row int32) bool {
	setInventoryClickCell(column, row)
	updateInventoryDragSprite()
	dragged := clientInventoryDragged
	if dragged == nil {
		return false
	}
	sendInventoryItem(netmsg.MSG_TRY_EQUIP, dragged)
	return placeInventoryDrawable_4649B0(dragged, column, row)
}

func openInventoryIdentify_465CA0() int32 {
	inventoryWindowOwner.identify.Show()
	inventoryOwner.interactionMode_6D4A9C = inventoryIdentifyMode
	GetClient().Nox_client_setCursorType(6)
	if !inventoryWindowOwner.panel.Capture(true) {
		return -4
	}
	return 0
}

var inventoryDropAction = itemAmountAction{run: acceptInventoryDrop_465CD0}

func acceptInventoryDrop_465CD0(position *ntype.Point32, code, _, amount, _ uint32) {
	if amount == 0 {
		return
	}
	projected := ViewportScreenToWorld_473970(inventoryImagePoint(position))
	cell, _ := findInventoryCode(code)
	if cell == nil || cell.drawable == nil {
		return
	}
	for _, itemCode := range cell.codes[:min(amount, uint32(len(cell.codes)))] {
		dragged := cell.drawable
		setInventoryDragged(dragged)
		dragged.NetCode32 = itemCode
		if tradeActive_716D98 == 0 {
			dropDraggedInventoryItem(projected)
		}
		setInventoryDragged(nil)
	}
}
