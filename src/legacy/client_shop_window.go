package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const shopStockCellSize = 50

// The count and price use the same signed decimal format at PE32 file offsets
// 0x1AC4F0 and 0x1AC4F8, respectively.
var shopStockValueFormat = [...]uint16{'%', 'd', 0}

var shopTextBorderImage_6E086C *noxrender.Image
var shopStockViewport_6E0890, _ = alloc.New(noxrender.Viewport{})
var shopWindowEventC, shopWindowInputC, shopWindowDrawC, shopWindowOfferC unsafe.Pointer

var shopImages struct {
	base          *noxrender.Image    // PE32 006E0834.
	stockOverlay  *noxrender.Image    // PE32 006E0838.
	sellOverlay   *noxrender.Image    // PE32 006E083C.
	repairOverlay *noxrender.Image    // PE32 006E0840 and 006E0844 load ShopRepairMode.
	rowStripes    [2]*noxrender.Image // PE32 006E084C and 006E0850.
}

func initShopViewport(width, height int32) {
	size := image.Pt(int(width), int(height))
	*shopStockViewport_6E0890 = noxrender.Viewport{Screen: image.Rectangle{Max: size}, Size: size}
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
		root.SetAllFuncs(clientShopWindowInput, drawClientShop_478970, nil)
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
		inventory.SetTooltip(showShopItemTooltip_478E50)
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
	shopImages.stockOverlay = Nox_xxx_gLoadImg("ShopTradeMode")
	shopImages.sellOverlay = Nox_xxx_gLoadImg("ShopIdentifyMode")
	shopImages.repairOverlay = Nox_xxx_gLoadImg("ShopRepairMode")
	Nox_xxx_gLoadImg("ShopExitMode")
	shopImages.rowStripes = [2]*noxrender.Image{Nox_xxx_gLoadImg("ShopInventoryBar1"), Nox_xxx_gLoadImg("ShopInventoryBar2")}
	thumb := Nox_xxx_gLoadImg("ShopInventorySlider")
	thumbPressed := Nox_xxx_gLoadImg("ShopInventorySliderSelected")
	for _, name := range [...]string{"ShopInventoryUp", "ShopInventoryUpSelected", "ShopInventorydown", "ShopInventorydownSelected"} {
		Nox_xxx_gLoadImg(name)
	}
	shopTextBorderImage_6E086C = Nox_xxx_gLoadImg("ShopTextBorder")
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
	return gui.RawEventResp(handleShopEvent_478480(ev.EventCode(), sender, value))
}

func clientShopWindowInput(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleShopStockPointer_478650(ev.EventCode(), packed))
}

func showInventoryRepair_467650() int32 {
	closeInventoryIdentify_462740()
	inventoryOwner.interactionMode_6D4A9C = inventoryShopMode
	GetClient().Nox_client_setCursorType(8)
	if inventoryTrayOpenOrOpening_467C80() {
		return 1
	}
	return openInventoryTray_467BB0()
}

func handleShopEvent_478480(event int, sender, value uintptr) int {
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
		tryClientShopClose_478040()
	case 3802:
		if clientUIWords.shopActive_6E0914 != 0 {
			if clientUIWords.shopMode_6E0918 == ShopModeRepair {
				clearInventoryShopMode_467680()
			}
			GetClient().Nox_client_setCursorType(12)
			clientUIWords.shopMode_6E0918 = ShopModeSell
			if !inventoryTrayOpenOrOpening_467C80() {
				openInventoryTray_467BB0()
			}
		}
	case 3803:
		if clientUIWords.shopActive_6E0914 != 0 {
			showInventoryRepair_467650()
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

func handleShopStockPointer_478650(event int, packed uintptr) int {
	if BookRewardActive_45D9B0() != 0 {
		return 1
	}
	switch event {
	case 5:
		point := tradePackedPoint(packed)
		if clientUIWords.shopMode_6E0918 == ShopModeStock && pointInShopStockGrid_479880(&point) {
			openShopBuyAmountDialog_478730(point)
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

// drawClientShop_478970 chooses the panel overlay and contents for the current
// shop mode. GAME.EXE PE32 file offset 0x078970.
func drawClientShop_478970(_ *gui.Window, _ *gui.WindowData) int {
	display := clientDisplayStorageNative
	x, y := display.width-640, display.height-480
	render := GetClient().R2()
	at := image.Pt(int(x), int(y))
	render.DrawImageAt(shopImages.base, at)
	switch clientUIWords.shopMode_6E0918 {
	case ShopModeStock:
		render.DrawImageAt(shopImages.stockOverlay, at)
		drawShopStock_478C80()
	case ShopModeSell:
		render.DrawImageAt(shopImages.sellOverlay, at)
		drawShopSellInstructions_478B10(x, y)
	case ShopModeGreeting:
		render.DrawImageAt(shopImages.repairOverlay, at)
		drawShopBuyInstructions_478A70(x, y)
	case ShopModeRepair:
		render.DrawImageAt(shopImages.repairOverlay, at)
		drawShopRepairInstructions_478BC0(x, y)
	}
	return 1
}

func drawShopBuyInstructions_478A70(x, y int32) int {
	return drawShopInstructions(x, y, &shopDialogText.buy, "", true)
}

func drawShopSellInstructions_478B10(x, y int32) *uint16 {
	drawShopInstructions(x, y, &shopDialogText.sell, "SellInstructions", false)
	return shopDialogText.sell
}

func drawShopRepairInstructions_478BC0(x, y int32) *uint16 {
	drawShopInstructions(x, y, &shopDialogText.repair, "RepairInstructions", true)
	return shopDialogText.repair
}

func drawShopInstructions(x, y int32, text **uint16, key string, white bool) int {
	inventory := legacyWindowChildByID(shopWindow, 3806)
	origin, size := inventory.GlobalPos(), inventory.Size()
	render := GetClient().R2()
	if white {
		render.Data().SetTextColorPacked(clientRenderColors.white)
	}
	render.DrawImageAt(shopTextBorderImage_6E086C, image.Pt(int(x), int(y)))
	if *text == nil && key != "" {
		*text = clientShopText(key)
	}
	if *text == nil {
		return 0
	}
	inside := wrappedTextRect(int32(origin.X)+8, int32(origin.Y)+8, int32(size.X)-16, int32(size.Y)-16)
	return int(drawWrappedTextNative_43FAF0(render, nil, *text, inside, noxrender.TextPlain))
}

// drawShopStock_478C80 draws visible rows, dims items the player cannot afford
// and paints signed count and price labels. GAME.EXE PE32 file offset 0x078C80.
func drawShopStock_478C80() int32 {
	playerGold := Nox_client_gold_4674A0()
	saveRenderClip_49F7F0()
	bounds := memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)
	applyCurrentRenderClip_49F6F0(bounds[0], bounds[1], bounds[2]-bounds[0], bounds[3]-bounds[1])
	left, rowY := bounds[0], bounds[1]-int32(clientItemStorageNative.shopScroll)
	render := GetClient().R2()
	fontHeight := int32(render.FontHeight(nil))
	var valueText [32]uint16
	drawValue := func(value uint32, x, y int32, color *uint32) {
		args := [...]formatValue{{number: int32(value)}}
		formatWithArgs(&valueText[0], uintptr(len(valueText)), &shopStockValueFormat[0], formatArguments{values: args[:]})
		render.Data().SetTextColorPacked(*color)
		drawWrappedTextNative_43FAF0(render, nil, &valueText[0], wrappedTextRect(x, y, 320, 0), noxrender.TextPlain)
	}
	for row := 0; row < shopRows; row, rowY = row+1, rowY+shopStockCellSize {
		// 00478E15 checks the live bottom edge after the first row.
		if row != 0 && rowY >= bounds[3] {
			break
		}
		if rowY <= bounds[1]-shopStockCellSize {
			continue
		}
		render.DrawImageAt(shopImages.rowStripes[row%2], image.Pt(int(left), int(rowY)))
		for column := range shopCols {
			cell := shopStockAt(row, column)
			if cell.count == 0 {
				continue
			}
			cellLeft := left + shopStockCellSize*int32(column)
			cell.drawable.SetPos(image.Pt(int(cellLeft+25), int(rowY+25)))
			cell.drawable.CallDraw(shopStockViewport_6E0890)
			if playerGold < cell.price {
				render.DrawRectFilledAlpha(int(cellLeft), int(rowY), shopStockCellSize, shopStockCellSize)
			}
			if cell.count > 1 {
				drawValue(cell.count, cellLeft+5, rowY+5, &clientRenderColors.white)
			}
			drawValue(cell.price, cellLeft+5, rowY+45-fontHeight, &clientRenderColors.yellow)
		}
	}
	return restoreRenderClip_49F860()
}

// showShopItemTooltip_478E50 identifies the first item in the hovered stock
// cell. GAME.EXE PE32 file offset 0x078E50 uses signed coordinate differences.
func showShopItemTooltip_478E50(_ *gui.Window, _ *gui.WindowData, packedPosition uintptr) {
	if clientUIWords.shopMode_6E0918 != ShopModeStock {
		return
	}
	point := tradePackedPoint(packedPosition)
	bounds := memmap.PtrT[[4]int32](0x5D4594, shopStockBoundsOffset_6E0820)
	column := (point.X - bounds[0]) / shopStockCellSize
	row := (point.Y - bounds[1] + int32(clientItemStorageNative.shopScroll)) / shopStockCellSize
	cell := shopStockAt(int(max(0, min(row, shopRows-1))), int(max(0, min(column, shopCols-1))))
	if cell.count == 0 || cell.drawable == nil {
		return
	}
	cell.drawable.NetCode32 = cell.netCodes[0]
	SetCursorTooltipUTF16_4776B0(ClientItemTooltipUTF16_4BF050(cell.drawable))
}
