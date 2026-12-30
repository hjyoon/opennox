package legacy

import (
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	shopRows     = 10
	shopCols     = 6
	shopStackMax = 32

	shopStockBoundsOffset_6E0820 = 1098380
	shopSavedHUDOffset_6E0908    = 1098612
)

// GAME.EXE writes these interaction modes to 006E0918.
const (
	ShopModeClosed   = 0
	ShopModeGreeting = 1
	ShopModeStock    = 2
	ShopModeSell     = 3
	ShopModeRepair   = 4
)

type shopStockCell struct {
	drawable *client.Drawable     // PE32 +0x00.
	count    uint32               // PE32 +0x04.
	netCodes [shopStackMax]uint32 // PE32 +0x08. Network codes of the stacked items.
	price    uint32               // PE32 +0x88. Unit price.
}

// GAME.EXE 00478F15 starts at 006E0920. Each column contains ten 0x8C-byte
// cells in PE32. The native cells retain their addresses across shop resets.
var shopInventoryRuntime, _ = alloc.New([shopRows * shopCols]shopStockCell{})
var (
	shopWindow *gui.Window // PE32 006E08E4. Shop.wnd root at 00478163.
	shopSlider *gui.Window // PE32 006E08E8. Stock scrollbar at 0047837C.
)

var shopDialogText, _ = alloc.New(struct {
	sell, repair, buy *uint16
	file              *byte
}{})

func Nox_gui_shopState() (active bool, mode, itemCount uint32) {
	for _, cell := range shopInventoryRuntime {
		itemCount += cell.count
	}
	return shopWindow != nil && clientUIWords.shopActive_6E0914 != 0, uint32(clientUIWords.shopMode_6E0918), itemCount
}

// Nox_client_shopItemLocation locates an active stack entry in screen coordinates.
func Nox_client_shopItemLocation(netCode uint32) (found bool, x, y int, thingType, count, price uint32) {
	if netCode == 0 || clientUIWords.shopActive_6E0914 == 0 {
		return
	}
	for row := range shopRows {
		for col := range shopCols {
			cell := &shopInventoryRuntime[row+shopRows*col]
			if cell.drawable == nil || cell.count == 0 || cell.count > shopStackMax ||
				!slices.Contains(cell.netCodes[:cell.count], netCode) {
				continue
			}
			x := memmap.Int32(0x5D4594, shopStockBoundsOffset_6E0820) + int32(50*col+25)
			y := memmap.Int32(0x5D4594, shopStockBoundsOffset_6E0820+4) + int32(50*row+25) - int32(clientItemStorageNative.shopScroll)
			return true, int(x), int(y), cell.drawable.TypeIDVal, cell.count, cell.price
		}
	}
	return
}

func resetShopStock_478F10() {
	for row := range shopRows {
		for col := range shopCols {
			cell := &shopInventoryRuntime[row+shopRows*col]
			if cell.drawable != nil {
				GetClient().FreeDrawable_45A4B0(cell.drawable)
			}
			*cell = shopStockCell{}
		}
	}
	clientItemStorageNative.shopScroll = 0
}

func DestroyShopWindow_478F80() {
	resetShopStock_478F10()
	Dialogs.ClearDialogRequest_44D8F0()
	destroyClientWindow(shopWindow)
	shopWindow, shopSlider = nil, nil
	clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918 = 0, ShopModeGreeting
	shopDialogText.sell, shopDialogText.repair, shopDialogText.buy = nil, nil, nil
	shopDialogText.file = nil
	legacyWords.shopSellDialogActive_6E090C = 0
}

var shopPortraits = [...]struct {
	typeOffset uintptr
	merchant   string
	image      string
}{
	{1098396, "Shopkeeper", "ShopKeeperPic"},
	{1098560, "ShopkeeperWarriorsRealm", "ShopKeeperWarriorPic"},
	{1098556, "ShopkeeperConjurerRealm", "ShopKeeperConjurerPic"},
	{1098564, "ShopkeeperWizardRealm", "ShopKeeperWizardPic"},
	{1098572, "ShopkeeperLandOfTheDead", "ShopKeeperLandOfTheDeadPic"},
	{1098568, "ShopkeeperMagicShop", "ShopKeeperMagicShopPic"},
	{1098484, "ShopkeeperPurple", "ShopKeeperPurplePic"},
	{1097292, "ShopkeeperYellow", "ShopKeeperBrownPic"},
}

func shopStockAt(row, col int) *shopStockCell {
	return &shopInventoryRuntime[row+shopRows*col]
}

func findActiveShopItemDrawable_478080(code uint32) *client.Drawable {
	if clientUIWords.shopActive_6E0914 == 0 {
		return nil
	}
	if cell := findShopStockCellByNetCode_4780A0(code); cell != nil {
		return cell.drawable
	}
	return nil
}

func pointInShopStockGrid_479880(point *ntype.Point32) bool {
	return inventoryPointInRect(point, 0x5D4594, shopStockBoundsOffset_6E0820)
}

func shopStockCellAtPoint(point *ntype.Point32) *shopStockCell {
	column := (uint32(point.X) - memmap.Uint32(0x5D4594, shopStockBoundsOffset_6E0820)) / shopStockCellSize
	row := (uint32(point.Y) - memmap.Uint32(0x5D4594, shopStockBoundsOffset_6E0820+4) + clientItemStorageNative.shopScroll) / shopStockCellSize
	return shopStockAt(int(min(row, shopRows-1)), int(min(column, shopCols-1)))
}

func findShopItemDrawableAtPoint_4798A0(point *ntype.Point32) (item *client.Drawable, inside bool) {
	if !pointInShopStockGrid_479880(point) {
		return nil, false
	}
	cell := shopStockCellAtPoint(point)
	if cell.count == 0 {
		return nil, true
	}
	cell.drawable.NetCode32 = cell.netCodes[0]
	return cell.drawable, true
}

func findShopStockCellByNetCode_4780A0(code uint32) *shopStockCell {
	// GAME.EXE searches by row even though the cells are stored by column.
	for row := range shopRows {
		for col := range shopCols {
			cell := shopStockAt(row, col)
			if cell.count == 0 {
				continue
			}
			for _, stored := range &cell.netCodes {
				if stored == code {
					return cell
				}
			}
		}
	}
	return nil
}

func loadShopPortrait(typeID int32) *noxrender.Image {
	portrait := legacyWindowChildByID(shopWindow, 3805)
	if *memmap.PtrUint32(0x5D4594, 1107040) == 0 {
		for _, entry := range shopPortraits {
			*memmap.PtrUint32(0x5D4594, entry.typeOffset) = uint32(GetClient().Cli().Things.IndByID(entry.merchant))
		}
		*memmap.PtrUint32(0x5D4594, 1107040) = 1
	}
	name := shopPortraits[0].image
	for _, entry := range shopPortraits {
		if *memmap.PtrUint32(0x5D4594, entry.typeOffset) == uint32(typeID) {
			name = entry.image
			break
		}
	}
	img := Nox_xxx_gLoadImg(name)
	if portrait != nil {
		portrait.DrawData().SetBackgroundImage(img)
	}
	return img
}

func CloseShopWindow_479280() {
	if clientUIWords.shopActive_6E0914 == 0 {
		return
	}
	clearInventoryShopMode_467680()
	clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918 = 0, ShopModeClosed
	resetShopStock_478F10()
	Dialogs.ClearDialogRequest_44D8F0()
	shopWindow.Hide()
	shopWindow.SetEnabled(false)
	CloseInventoryTray_467C10()
	GetClient().Nox_client_setCursorType(0)
	if Nox_client_getRenderGUI() == 0 && *memmap.PtrUint32(0x5D4594, shopSavedHUDOffset_6E0908) == 1 {
		Nox_client_setRenderGUI(1)
	}
}

func addShopStock_479300(typeID, code, price uint32, durability uint16, modifiers *[4]byte) uint32 {
	cell := findCompatibleShopStockCell_4793C0(typeID)
	if cell == nil {
		return 0
	}
	if cell.drawable == nil {
		dr := GetClient().NewDrawableForThing_45A240(int(int32(typeID)))
		if dr == nil {
			return 0
		}
		dr.ObjFlags |= 0x40000000
		dr.ItemMaxDurability, dr.ItemDurability = durability, durability
		if dr.ObjClass&0x13001000 != 0 && modifiers != nil {
			var attrs [4]unsafe.Pointer
			for i, id := range modifiers {
				if id != 0xff {
					attrs[i] = GetServer().S().Modif.ModifierEffectByIndex_413330(int(id)).C()
				}
			}
			item := inventoryDrawableItemData(dr)
			item.EffectivenessModifier, item.MaterialModifier, item.FirstEnchantment, item.SecondEnchantment = attrs[0], attrs[1], attrs[2], attrs[3]
		}
		cell.drawable, cell.count = dr, 0
	}
	cell.netCodes[cell.count] = code
	cell.count++
	cell.price = price
	return cell.count
}

func findCompatibleShopStockCell_4793C0(typeID uint32) *shopStockCell {
	for row := range shopRows {
		for col := range shopCols {
			cell := shopStockAt(row, col)
			if cell.count > 0 && cell.count < shopStackMax && cell.drawable != nil && cell.drawable.TypeIDVal == typeID &&
				cell.drawable.ObjClass&0x4000000 == 0 {
				return cell
			}
		}
	}
	return findEmptyShopStockCell_479430()
}

func findEmptyShopStockCell_479430() *shopStockCell {
	for row := range shopRows {
		for col := range shopCols {
			cell := shopStockAt(row, col)
			if cell.count == 0 {
				return cell
			}
		}
	}
	return nil
}

func removeShopStock_479480(code uint32) uint32 {
	cell := findShopStockCellByNetCode_4780A0(code)
	if cell == nil {
		return 0
	}
	removeShopStockCode_4794D0(cell, code)
	cell.count--
	if cell.count == 0 {
		GetClient().FreeDrawable_45A4B0(cell.drawable)
		cell.drawable, cell.price = nil, 0
	}
	return cell.count
}

func removeShopStockCode_4794D0(cell *shopStockCell, code uint32) int32 {
	for i, stored := range &cell.netCodes {
		if stored == code {
			copy(cell.netCodes[i:], cell.netCodes[i+1:])
			cell.netCodes[shopStackMax-1] = 0
			return int32(i)
		}
	}
	return shopStackMax
}

func setShopMode_4795A0(mode int32) {
	if clientUIWords.shopMode_6E0918 == ShopModeRepair && mode != ShopModeRepair {
		clearInventoryShopMode_467680()
	}
	clientUIWords.shopMode_6E0918 = uint32(mode)
}
