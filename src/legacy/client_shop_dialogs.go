package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const shopSource = `C:\NoxPost\src\client\Gui\GUIShop.c`

var shopScrollLimit uint32

var (
	shopBuyAction          = itemAmountAction{run: acceptShopBuyAmount_478850}
	shopCancelSellAction   = itemAmountAction{run: cancelShopSellAmount_479680}
	shopSellAction         = itemAmountAction{run: acceptShopSellAmount_479690}
	shopCancelRepairAction = itemAmountAction{run: cancelShopRepairAmount_479810}
	shopRepairAction       = itemAmountAction{run: acceptShopRepairAmount_479820}
)

func acceptShopBuyAmount_478850(_ *ntype.Point32, item, thing, amount, _ uint32) {
	switch amount {
	case 0:
	case 1:
		acceptShopBuy_478880(thing, uint16(item), 1)
	default:
		confirmBulkShopPurchase_4788F0(thing, int32(amount))
	}
}

func cancelShopSellAmount_479680(*ntype.Point32, uint32, uint32, uint32, uint32) {
	legacyWords.shopSellDialogActive_6E090C = 0
}

func acceptShopSellAmount_479690(_ *ntype.Point32, item, thing, amount, _ uint32) {
	legacyWords.shopSellDialogActive_6E090C = 0
	switch amount {
	case 0:
	case 1:
		confirmSingleShopSale_4796D0(uint16(item))
	default:
		confirmBulkShopSale_479700(uint16(thing), byte(amount))
	}
}

func confirmSingleShopSale_4796D0(item uint16) int32 {
	return sendShopItemPacket(24, item)
}

func confirmBulkShopSale_479700(thing uint16, amount byte) int32 {
	return sendShopItemPacket(25, thing, amount)
}

func cancelShopRepairAmount_479810(*ntype.Point32, uint32, uint32, uint32, uint32) {
	legacyWords.shopRepairDialogActive_6E0910 = 0
}

func acceptShopRepairAmount_479820(_ *ntype.Point32, item, _, _, _ uint32) {
	confirmShopItemRepair_479840(uint16(item))
	legacyWords.shopRepairDialogActive_6E0910 = 0
}

func confirmShopItemRepair_479840(item uint16) int32 {
	return sendShopItemPacket(26, item)
}

func clientShopText(key string) *uint16 { return loadLocalizedString(key, shopSource) }

func clientShopItemAttrs(item *client.Drawable) *itemAmountAttributes {
	if item.ObjClass&tradeUnstackable != 0 {
		return (*itemAmountAttributes)(unsafe.Pointer(inventoryDrawableItemData(item)))
	}
	return nil
}

func tryClientShopClose_478040() int32 {
	if clientUIWords.shopActive_6E0914 == 0 {
		return 0
	}
	tradeActionPacket(18)
	clearInventoryShopMode_467680()
	return 1
}

func sendShopItemPacket(command byte, item uint16, amount ...byte) int32 {
	var packet [5]byte
	packet[0], packet[1] = byte(netmsg.MSG_TRADE), command
	binary.LittleEndian.PutUint16(packet[2:4], item)
	n := 4 + copy(packet[4:], amount)
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, netlist.Kind0, packet[:n])))
}

func acceptShopBuy_478880(thing uint32, item uint16, count int32) {
	if checkInventoryItemCapacity_467B00(thing, count) != 0 {
		sendShopItemPacket(22, item)
	} else {
		shopBuyTooHeavy()
	}
}

func confirmBulkShopPurchase_4788F0(thing uint32, amount int32) {
	if checkInventoryItemCapacity_467B00(thing, amount) != 0 {
		sendShopItemPacket(23, uint16(thing), byte(amount))
	} else {
		shopBuyTooHeavy()
	}
}

func shopBuyTooHeavy() {
	Nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
	printLocalizedCenterMessage("pickup.c:CarryingTooMuch", shopSource)
}

func openShopBuyAmountDialog_478730(point ntype.Point32) {
	cell := shopStockCellAtPoint(&point)
	if cell.count == 0 {
		return
	}
	gold, quantity := clientUIWords.localPlayerGold_6D7C2C, cell.count
	if gold < quantity*cell.price {
		quantity = gold / cell.price
	}
	if quantity == 0 {
		showShopInsufficientGold_479520(int32(cell.price - gold))
		return
	}
	item := cell.drawable
	itemAmountSetPrice_4C05F0(1, int32(cell.price))
	openItemAmount(clientShopText("BuyLabel"), point.X, point.Y, cell.netCodes[cell.count-1], item.TypeIDVal,
		clientShopItemAttrs(item), quantity, 0, shopBuyAction, itemAmountAction{})
}

func openClientShop_478FD0(name *uint16, introKey string, typeID int32) int32 {
	root := shopWindow
	label := legacyWindowChildByID(root, 3810)
	HideEscapeMenu_445C20()
	clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918 = 1, ShopModeGreeting
	root.Show()
	root.SetEnabled(true)
	root.ShowModal()
	*memmap.PtrUint32(0x5D4594, shopSavedHUDOffset_6E0908) = uint32(Nox_client_getRenderGUI())
	Nox_client_setRenderGUI(0)
	openInventoryTray_467BB0()
	if name == nil {
		name = memmap.PtrUint16(0x5D4594, 1107044)
	}
	title := memmap.PtrUint16(0x5D4594, 1097300)
	copyLegacyWide(title, name)
	ownedServerWindowText(label, 16385, unsafe.Pointer(title), 0)
	if introKey != "" {
		variant := loadOriginalLocalizedVariant_40F1D0(introKey, shopSource)
		shopDialogText.buy, shopDialogText.file = alloc.InternCString16(variant.Str), DialogFileRef_40F2A9(variant)
	} else {
		shopDialogText.buy, shopDialogText.file = nil, nil
	}
	loadShopPortrait(typeID)
	if file := shopDialogText.file; file != nil {
		Dialogs.QueueDialogFileRef_44D900(file, 100)
	}
	clientItemStorageNative.shopScroll = 0
	return int32(ownedServerWindowEvent(shopSlider, 16394, uintptr(shopScrollLimit), 0))
}

func showShopInsufficientGold_479520(amount int32) {
	text := memmap.PtrUint16(0x5D4594, 1097352)
	args := [...]formatValue{{number: amount}}
	formatWithArgs(text, 0x3fffffff, clientShopText("NotEnoughGold"), formatArguments{values: args[:]})
	title := alloc.GoString16(clientShopText("ShopInformationTitle"))
	OpenModalDialog_449A10(shopWindow, title, alloc.GoString16(text), 33, nil, nil)
	Nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
}

func openShopSellAmountDialog_4795E0(code uint32, price int32) int32 {
	pos := GetClient().GetMousePos()
	active := legacyWords.shopSellDialogActive_6E090C
	if active == 1 {
		return 1
	}
	item := findClientInventoryDrawable_4676D0(code)
	if item == nil {
		return int32(active)
	}
	itemAmountSetPrice_4C05F0(1, price)
	quantity := uint32(countItemsInInventoryCodeStack_467700(code))
	openItemAmount(clientShopText("SellLabel"), int32(pos.X), int32(pos.Y), code, item.TypeIDVal,
		clientShopItemAttrs(item), quantity, 0, shopSellAction, shopCancelSellAction)
	legacyWords.shopSellDialogActive_6E090C = 1
	return 0
}

func openShopRepairAmountDialog_479740(code, price uint32) {
	pos := GetClient().GetMousePos()
	gold := clientUIWords.localPlayerGold_6D7C2C
	if legacyWords.shopRepairDialogActive_6E0910 == 1 {
		return
	}
	item := findClientInventoryDrawable_4676D0(code)
	if item == nil {
		return
	}
	itemAmountSetPrice_4C05F0(1, int32(price))
	if price > gold {
		showShopInsufficientGold_479520(int32(price - gold))
		clearInventoryShopMode_467680()
		return
	}
	openItemAmount(clientShopText("RepairLabel"), int32(pos.X), int32(pos.Y), code, item.TypeIDVal,
		clientShopItemAttrs(item), 1, 0, shopRepairAction, shopCancelRepairAction)
	legacyWords.shopRepairDialogActive_6E0910 = 1
}
