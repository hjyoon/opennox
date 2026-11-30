package legacy

import (
	"slices"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	shopRows     = 10
	shopCols     = 6
	shopStackMax = 32
)

type shopStockCell struct {
	drawable *client.Drawable
	count    uint32
	netCodes [shopStackMax]uint32
	price    uint32
}

// The inventory and every cell keep their address across shop resets.
var shopInventoryRuntime, _ = alloc.New([shopRows * shopCols]shopStockCell{})
var shopWindow, shopSlider *gui.Window

var shopDialogText, _ = alloc.New(struct {
	sell, repair, buy *uint16
	file              *byte
}{})

func Nox_gui_shopState() (active bool, mode, itemCount uint32) {
	for _, cell := range shopInventoryRuntime {
		itemCount += cell.count
	}
	return shopWindow != nil && clientUIWords.shop_active != 0, uint32(clientUIWords.shop_mode), itemCount
}

// Nox_client_shopItemLocation locates an active stack entry in screen coordinates.
func Nox_client_shopItemLocation(netCode uint32) (found bool, x, y int, thingType, count, price uint32) {
	if netCode == 0 || clientUIWords.shop_active == 0 {
		return
	}
	for row := range shopRows {
		for col := range shopCols {
			cell := &shopInventoryRuntime[row+shopRows*col]
			if cell.drawable == nil || cell.count == 0 || cell.count > shopStackMax ||
				!slices.Contains(cell.netCodes[:cell.count], netCode) {
				continue
			}
			x := memmap.Int32(0x5D4594, 1098380) + int32(50*col+25)
			y := memmap.Int32(0x5D4594, 1098384) + int32(50*row+25) - int32(clientItemStorageNative.shopScroll)
			return true, int(x), int(y), cell.drawable.TypeIDVal, cell.count, cell.price
		}
	}
	return
}

func resetShopStock() {
	for row := range shopRows {
		for col := range shopCols {
			cell := &shopInventoryRuntime[row+shopRows*col]
			if cell.drawable != nil {
				GetClient().Nox_xxx_spriteDelete_45A4B0(cell.drawable)
			}
			*cell = shopStockCell{}
		}
	}
	clientItemStorageNative.shopScroll = 0
}

func Sub_478F80() {
	resetShopStock()
	Dialogs.Sub_44D8F0()
	destroyClientWindow(shopWindow)
	shopWindow, shopSlider = nil, nil
	clientUIWords.shop_active, clientUIWords.shop_mode = 0, 1
	shopDialogText.sell, shopDialogText.repair, shopDialogText.buy = nil, nil, nil
	shopDialogText.file = nil
	legacyWords.dword_5d4594_1098616 = 0
}
