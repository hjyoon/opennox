package legacy

import (
	"image"
	"strconv"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var shopBorderImage *noxrender.Image
var shopDrawViewport, _ = alloc.New(noxrender.Viewport{})
var shopWindowEventC, shopWindowInputC, shopWindowDrawC, shopWindowOfferC unsafe.Pointer

var shopImages struct {
	base, trade, identify, repair *noxrender.Image
	rows                          [2]*noxrender.Image
}

func initShopViewport(width, height int32) {
	size := image.Pt(int(width), int(height))
	*shopDrawViewport = noxrender.Viewport{Screen: image.Rectangle{Max: size}, Size: size}
}

func InitializeShopWindow_478110() int {
	display := clientDisplayStorageNative
	initShopViewport(display.width, display.height)
	initialize := clientShopWindowEvent
	if shopWindowEventC != nil {
		initialize = gui.WrapFuncC(shopWindowEventC)
	}
	root := Nox_new_window_from_file("Shop.wnd", initialize)
	shopWindow, shopSlider = root, nil
	if root == nil {
		return 0
	}
	if shopWindowEventC != nil {
		root.SetMessageProcC(shopWindowEventC)
		root.SetInputProcC(shopWindowInputC)
		root.SetDrawC(shopWindowDrawC)
		root.SetTooltipFunc(nil)
	} else {
		root.SetAllFuncs(clientShopWindowInput, drawClientShop, nil)
	}
	inventory, slider := root.ChildByID(3806), root.ChildByID(3807)
	if inventory == nil || slider == nil || slider.LastChildPtr == nil || slider.WidgetData == nil {
		destroyClientWindow(root)
		shopWindow = nil
		return 0
	}
	root.AddCleanup(func() {
		if shopWindow == root {
			shopWindow, shopSlider = nil, nil
		}
	})
	if shopWindowOfferC != nil {
		inventory.SetTooltipFunc(shopWindowOfferC)
	} else {
		inventory.SetTooltip(shopTooltip)
	}
	for i := range shopInventoryRuntime {
		shopInventoryRuntime[i].drawable = nil
	}
	resetShopStock_478F10()
	root.SetPos(image.Pt(int(display.width), int(display.height)).Sub(root.Size()))
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasEnd)
	root.OnCanvasResize(func(_, size image.Point) { initShopViewport(int32(size.X), int32(size.Y)) })
	root.Hide()
	root.SetEnabled(false)

	shopImages.base = Nox_xxx_gLoadImg("ShopBase")
	shopImages.trade = Nox_xxx_gLoadImg("ShopTradeMode")
	shopImages.identify = Nox_xxx_gLoadImg("ShopIdentifyMode")
	shopImages.repair = Nox_xxx_gLoadImg("ShopRepairMode")
	Nox_xxx_gLoadImg("ShopExitMode")
	shopImages.rows = [2]*noxrender.Image{Nox_xxx_gLoadImg("ShopInventoryBar1"), Nox_xxx_gLoadImg("ShopInventoryBar2")}
	thumb := Nox_xxx_gLoadImg("ShopInventorySlider")
	thumbPressed := Nox_xxx_gLoadImg("ShopInventorySliderSelected")
	for _, name := range [...]string{"ShopInventoryUp", "ShopInventoryUpSelected", "ShopInventorydown", "ShopInventorydownSelected"} {
		Nox_xxx_gLoadImg(name)
	}
	shopBorderImage = Nox_xxx_gLoadImg("ShopTextBorder")
	for _, entry := range shopPortraits[:6] {
		Nox_xxx_gLoadImg(entry.image)
	}
	shopSlider = slider
	origin := inventory.GlobalPos()
	end := origin.Add(inventory.Size())
	bounds := memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)
	*bounds = [4]int32{int32(origin.X), int32(origin.Y), int32(end.X), int32(end.Y)}
	slider.LastChildPtr.SizeVal = image.Pt(16, 12)
	slider.LastChildPtr.DrawData().SetImagePoint(image.Pt(0, -15))
	gui.SetChildButtonImages_4B5700(slider, nil, nil, thumb.C(), thumbPressed.C(), thumbPressed.C())
	shopScrollLimit = (*[2]uint32)(slider.WidgetData)[1]
	return 1
}

func clientShopWindowEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	sender, value := ev.EventArgsC()
	return gui.RawEventResp(handleShopEvent(ev.EventCode(), sender, value))
}

func clientShopWindowInput(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleShopPointer(ev.EventCode(), packed))
}

func showInventoryRepair() int32 {
	closeInventoryIdentify()
	inventoryOwner.interactionMode_6D4A9C = inventoryShopMode
	GetClient().Nox_client_setCursorType(8)
	if inventoryTrayOpen() {
		return 1
	}
	return openInventoryTray_467BB0()
}

func handleShopEvent(event int, sender, value uintptr) int {
	storage := clientItemStorageNative
	if event == 16393 {
		storage.shopScroll = shopScrollLimit - uint32(value)
	}
	if event != 16391 || BookRewardActive_45D9B0() != 0 {
		return 0
	}
	id := AsWindowP(alloc.PointerFromNativeWord(sender)).ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case 3801:
		tryClientShopClose()
	case 3802:
		if clientUIWords.shopActive_6E0914 != 0 {
			if clientUIWords.shopMode_6E0918 == ShopModeRepair {
				clearInventoryShopMode_467680()
			}
			GetClient().Nox_client_setCursorType(12)
			clientUIWords.shopMode_6E0918 = ShopModeSell
			if !inventoryTrayOpen() {
				openInventoryTray_467BB0()
			}
		}
	case 3803:
		if clientUIWords.shopActive_6E0914 != 0 {
			showInventoryRepair()
			clientUIWords.shopMode_6E0918 = ShopModeRepair
		}
	case 3804:
		if clientUIWords.shopActive_6E0914 != 0 {
			if clientUIWords.shopMode_6E0918 == ShopModeRepair {
				clearInventoryShopMode_467680()
			}
			GetClient().Nox_client_setCursorType(11)
			clientUIWords.shopMode_6E0918 = ShopModeStock
		}
	case 3808:
		offset := storage.shopScroll - 50
		if int32(offset) < 0 {
			offset = 0
		}
		setShopScrollOffset(offset - offset%50)
	case 3809:
		offset := storage.shopScroll + 50
		if int32(offset) <= int32(shopScrollLimit) {
			setShopScrollOffset(offset - offset%50)
		} else {
			setShopScrollOffset(shopScrollLimit)
		}
	}
	return 0
}

func setShopScrollOffset(offset uint32) {
	clientItemStorageNative.shopScroll = offset
	ownedServerWindowEvent(shopSlider, 16394, uintptr(shopScrollLimit-offset), 0)
}

func handleShopPointer(event int, packed uintptr) int {
	if BookRewardActive_45D9B0() != 0 {
		return 1
	}
	switch event {
	case 5:
		point := tradePackedPoint(packed)
		if clientUIWords.shopMode_6E0918 == ShopModeStock && guiGeometryPointInRect4281F0(&point, memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)) != 0 {
			openShopBuy(point)
		}
	case 19, 20:
		if clientUIWords.shopMode_6E0918 == ShopModeStock {
			button := legacyWindowChildByID(shopWindow, 3808+int32(event)-19)
			ownedServerWindowText(shopWindow, 16391, button.C(), 0)
		}
	default:
		return 0
	}
	return 1
}

func drawClientShop(_ *gui.Window, _ *gui.WindowData) int {
	display := clientDisplayStorageNative
	x, y := display.width-640, display.height-480
	render := GetClient().R2()
	at := image.Pt(int(x), int(y))
	render.DrawImageAt(shopImages.base, at)
	switch clientUIWords.shopMode_6E0918 {
	case ShopModeStock:
		render.DrawImageAt(shopImages.trade, at)
		drawShopStock()
	case ShopModeSell:
		render.DrawImageAt(shopImages.identify, at)
		drawShopInstructions(x, y, &shopDialogText.sell, "SellInstructions", false)
	case ShopModeGreeting:
		render.DrawImageAt(shopImages.repair, at)
		drawShopInstructions(x, y, &shopDialogText.buy, "", true)
	case ShopModeRepair:
		render.DrawImageAt(shopImages.repair, at)
		drawShopInstructions(x, y, &shopDialogText.repair, "RepairInstructions", true)
	}
	return 1
}

func drawShopInstructions(x, y int32, text **uint16, key string, white bool) int {
	inventory := legacyWindowChildByID(shopWindow, 3806)
	origin, size := inventory.GlobalPos(), inventory.Size()
	render := GetClient().R2()
	if white {
		render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
	}
	render.DrawImageAt(shopBorderImage, image.Pt(int(x), int(y)))
	if *text == nil && key != "" {
		*text = clientShopText(key)
	}
	if *text == nil {
		return 0
	}
	left, top := int(int32(origin.X)+8), int(int32(origin.Y)+8)
	width, height := int(int32(size.X)-16), int(int32(size.Y)-16)
	return render.DrawStringWrapped(render.GetFonts().AsFont(nil), alloc.GoString16(*text), image.Rect(left, top, left+width, top+height))
}

func drawShopStock() int32 {
	gold := clientUIWords.player_gold
	saveRenderClip_49F7F0()
	bounds := memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)
	x0, y0, x1, y1 := int(bounds[0]), int(bounds[1]), int(bounds[2]), int(bounds[3])
	applyCurrentRenderClip_49F6F0(int32(x0), int32(y0), int32(x1-x0), int32(y1-y0))
	render := GetClient().R2()
	fontHeight := render.FontHeight(nil)
	y := y0 - int(int32(clientItemStorageNative.shopScroll))
	for row := 0; row < shopRows && y < y1; row, y = row+1, y+50 {
		if y <= y0-50 {
			continue
		}
		render.DrawImageAt(shopImages.rows[row%2], image.Pt(x0, y))
		for col := range shopCols {
			cell := shopStockAt(row, col)
			if cell.count == 0 {
				continue
			}
			x := x0 + 5 + 50*col
			cell.drawable.SetPos(image.Pt(x+20, y+25))
			cell.drawable.CallDraw(shopDrawViewport)
			if gold < cell.price {
				render.DrawRectFilledAlpha(int(int32(x-5)), int(int32(y)), 50, 50)
			}
			if cell.count > 1 {
				render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
				render.DrawStringWrapped(nil, strconv.Itoa(int(int32(cell.count))), image.Rect(x, y+5, x+320, y+5))
			}
			lineY := y - fontHeight + 45
			render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.yellow))
			render.DrawStringWrapped(nil, strconv.Itoa(int(int32(cell.price))), image.Rect(x, lineY, x+320, lineY))
		}
	}
	return restoreRenderClip_49F860()
}

func shopTooltip(_ *gui.Window, _ *gui.WindowData, packed uintptr) {
	if clientUIWords.shopMode_6E0918 == ShopModeStock {
		point := tradePackedPoint(packed)
		col := (uint32(point.X) - memmap.Uint32(0x5D4594, shopStockBoundsOffset_6E0820)) / 50
		row := int32(uint32(point.Y)-memmap.Uint32(0x5D4594, shopStockBoundsOffset_6E0820+4)+clientItemStorageNative.shopScroll) / 50
		cell := shopStockAt(int(max(0, min(row, shopRows-1))), int(min(col, shopCols-1)))
		if cell.count != 0 {
			item := cell.drawable
			item.NetCode32 = cell.netCodes[0]
			setCursorTooltipWide(clientItemTooltipWide_4BF050(item, clientItemTooltipDepsFactory_4BF050()))
		}
	}
}
