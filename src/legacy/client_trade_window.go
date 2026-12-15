package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	tradeLocalNameID    = 3702
	tradeRemoteNameID   = 3703
	tradeLocalItemsID   = 3704
	tradeRemoteItemsID  = 3705
	tradeLocalAcceptID  = 3708
	tradeRemoteAcceptID = 3709
	tradeCancelID       = 3710
	tradeLocalGoldID    = 3711
	tradeGoldNeededID   = 3712
	tradeRemoteGoldID   = 3713

	tradeZeroGoldFormatOffset_7169B8      = 0x7169B8 - 0x5D4594
	tradeRemoteGoldTextOffset_716A38      = 0x716A38 - 0x5D4594
	tradeBackgroundImageOffset_716A78     = 0x716A78 - 0x5D4594
	tradeAcceptPressedImageOffset_716A7C  = 0x716A7C - 0x5D4594
	tradeLocalAcceptedImageOffset_716A80  = 0x716A80 - 0x5D4594
	tradeRemoteAcceptedImageOffset_716A84 = 0x716A84 - 0x5D4594
	tradeCancelLitImageOffset_716A88      = 0x716A88 - 0x5D4594
	tradeGoldImageOffset_716A8C           = 0x716A8C - 0x5D4594
	tradeItemViewportOffset_716A90        = 0x716A90 - 0x5D4594
	tradeLocalGoldTextOffset_716AC4       = 0x716AC4 - 0x5D4594
	tradeGoldNeededTextOffset_716D38      = 0x716D38 - 0x5D4594
	tradeCancelHighlightOffset_716D94     = 0x716D94 - 0x5D4594
	tradeDraftLocalNameOffset_716DA4      = 0x716DA4 - 0x5D4594
	tradeDraftRemoteNameOffset_716DA8     = 0x716DA8 - 0x5D4594
	tradeNoGoldNeededTextOffset_716DAC    = 0x716DAC - 0x5D4594
	tradeGoldIconCentersOffset_5B3D90     = 0x5B3D90 - 0x587000
	tradeGoldIconHotspotX_583B20          = 64
	tradeGoldIconHotspotY_583B24          = 64
	tradeButtonPressedMask                = 0x04
)

var tradeGoldLabels = [...]struct {
	windowID   uint
	textOffset uintptr
}{
	{tradeLocalGoldID, tradeLocalGoldTextOffset_716AC4},
	{tradeGoldNeededID, tradeGoldNeededTextOffset_716D38},
	{tradeRemoteGoldID, tradeRemoteGoldTextOffset_716A38},
}

var tradeWindowEventC, tradeWindowInputC, tradeWindowDrawC, tradeWindowTooltipC unsafe.Pointer

// InitializeTradeWindow_4C09D0 installs the Trade.wnd callbacks and localized
// tooltips. GAME.EXE PE32 file offset 0x0C09D0.
func InitializeTradeWindow_4C09D0() int {
	initialize := clientTradeWindowEvent
	if tradeWindowEventC != nil {
		initialize = gui.WrapFuncC(tradeWindowEventC)
	}
	root := Nox_new_window_from_file("Trade.wnd", initialize)
	tradeWindow_716D80 = root
	if root == nil {
		return 0
	}
	root.AddCleanup(func() {
		if tradeWindow_716D80 == root {
			tradeWindow_716D80, tradeActive_716D98 = nil, 0
		}
	})
	if tradeWindowEventC != nil {
		root.SetMessageProcC(tradeWindowEventC)
		root.SetInputProcC(tradeWindowInputC)
		root.SetDrawC(tradeWindowDrawC)
		root.SetTooltipFunc(nil)
	} else {
		root.SetAllFuncs(clientTradeWindowInput, drawTradeWindow_4C0D00, nil)
	}
	stringManager := GetClient().Cli().Strings()
	root.DrawData().SetTooltipUTF16(stringManager, loadClientTradeString("TradeMain"))
	setTip := func(id uint, key string) {
		tradeChildWindow(id).DrawData().SetTooltipUTF16(stringManager, loadClientTradeString(key))
	}
	setTip(tradeLocalNameID, "TradePlayerName")
	setTip(tradeRemoteNameID, "TradeVendorName")
	for _, id := range [...]uint{tradeLocalItemsID, tradeRemoteItemsID} {
		w := tradeChildWindow(id)
		if tradeWindowTooltipC != nil {
			w.SetTooltipFunc(tradeWindowTooltipC)
		} else {
			w.SetTooltip(showTradeOfferTooltip_4C1120)
		}
	}
	setTip(tradeLocalAcceptID, "TradePlayerAccept")
	setTip(tradeRemoteAcceptID, "TradeVendorAccept")
	setTip(tradeCancelID, "TradeCancel")
	root.Hide()
	root.SetEnabled(false)
	resetTradeOfferSlots()
	copyLegacyWide(memmap.PtrUint16(0x5D4594, tradeZeroGoldFormatOffset_7169B8), loadClientTradeString("TotalValueLabel"))
	display := clientDisplayStorageNative
	for _, offset := range [...]uintptr{tradeItemViewportOffset_716A90, tradeItemViewportOffset_716A90 + 4,
		tradeItemViewportOffset_716A90 + 16, tradeItemViewportOffset_716A90 + 20} {
		*memmap.PtrUint32(0x5D4594, offset) = 0
	}
	for _, offset := range [...]uintptr{tradeItemViewportOffset_716A90 + 8, tradeItemViewportOffset_716A90 + 32} {
		*memmap.PtrUint32(0x5D4594, offset) = uint32(display.width)
		*memmap.PtrUint32(0x5D4594, offset+4) = uint32(display.height)
	}
	root.OnCanvasResize(func(_, size image.Point) { resizeClientOverlayViewport(tradeItemViewportOffset_716A90, size) })
	for i, name := range [...]string{
		"TradeBase", "TradeLeftAcceptPushed", "TradeLeftAcceptLit", "TradeRightAcceptLit", "TradeCancelLit", "TradeGold",
	} {
		*memmap.PtrPtr(0x5D4594, tradeBackgroundImageOffset_716A78+4*uintptr(i)) = unsafe.Pointer(Nox_xxx_gLoadImg(name).C())
	}
	return 1
}

func clientTradeWindowEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	sender, _ := ev.EventArgsC()
	return gui.RawEventResp(handleTradeButton(ev.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func clientTradeWindowInput(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleTradePointer_4C0630(ev.EventCode(), tradePackedPoint(packed)))
}

// drawTradeOfferSlots follows the row-first display traversal in GAME.EXE
// at PE32 file offsets 0x0C0EF3 and 0x0C1012.
func drawTradeOfferSlots(render Render2, remote bool, origin image.Point, fontHeight int32) {
	var amount [tradeGoldTextCapacity]uint16
	for row := int32(0); row < 2; row++ {
		for column := int32(0); column < 2; column++ {
			slot := tradeOfferAt(remote, int(row+2*column))
			if slot.itemCount == 0 || slot.displayDrawable == nil {
				continue
			}
			x, y := int32(origin.X)+column*tradeCellSize, int32(origin.Y)+row*tradeCellSize
			slot.displayDrawable.SetPos(image.Pt(int(x+25), int(y+25)))
			viewport := packedGUIViewport(tradeItemViewportOffset_716A90)
			slot.displayDrawable.CallDraw(&viewport)
			formatTradeNumber(amount[:], &tradeGoldFormat[0], int32(slot.itemCount))
			render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
			drawStringNative_43F6E0(render, nil, &amount[0], image.Pt(int(x+5), int(y+5)), noxrender.TextPlain)
			formatTradeNumber(amount[:], &tradeGoldFormat[0], int32(slot.totalGoldValue))
			render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.yellow))
			drawStringNative_43F6E0(render, nil, &amount[0], image.Pt(int(x+5), int(y+45-fontHeight)), noxrender.TextPlain)
		}
	}
}

// drawTradeWindow_4C0D00 publishes the balance labels and draws the offers.
// GAME.EXE PE32 file offset 0x0C0D00.
func drawTradeWindow_4C0D00(_ *gui.Window, _ *gui.WindowData) int {
	windowOffset := tradeWindow_716D80.Offs()
	windowX, windowY := int32(windowOffset.X), int32(windowOffset.Y)
	position := image.Pt(int(windowX), int(windowY))
	render := GetClient().R2()
	drawImage := func(offset uintptr, at image.Point) {
		handle := noxrender.ImageHandle(*memmap.PtrPtr(0x5D4594, offset))
		render.DrawImageAt(render.GetBag().AsImage(handle), at)
	}
	drawImage(tradeBackgroundImageOffset_716A78, position)
	for _, label := range tradeGoldLabels {
		ownedServerWindowText(tradeChildWindow(label.windowID), gui.EventStaticTextSetText, memmap.PtrOff(0x5D4594, label.textOffset), 0)
	}
	coinCenters := memmap.PtrT[[2]ntype.Point32](0x587000, tradeGoldIconCentersOffset_5B3D90)
	for _, center := range coinCenters {
		coinX := windowX + center.X - tradeGoldIconHotspotX_583B20
		coinY := windowY + center.Y - tradeGoldIconHotspotY_583B24
		drawImage(tradeGoldImageOffset_716A8C, image.Pt(int(coinX), int(coinY)))
	}
	accept := tradeChildWindow(tradeLocalAcceptID)
	if tradeLocalAccepted_716D84 != 0 {
		drawImage(tradeLocalAcceptedImageOffset_716A80, position)
	} else if accept.DrawData().StateFlags&tradeButtonPressedMask != 0 {
		drawImage(tradeAcceptPressedImageOffset_716A7C, position)
	}
	if tradeRemoteAccepted_716D88 != 0 {
		drawImage(tradeRemoteAcceptedImageOffset_716A84, position)
	}
	cancel := tradeChildWindow(tradeCancelID)
	if memmap.Uint32(0x5D4594, tradeCancelHighlightOffset_716D94) != 0 || cancel.DrawData().StateFlags&tradeButtonPressedMask != 0 {
		drawImage(tradeCancelLitImageOffset_716A88, position)
	}
	local := tradeChildWindow(tradeLocalItemsID).GlobalPos()
	height := int32(render.FontHeight(nil))
	drawTradeOfferSlots(render, false, local, height)
	remote := tradeChildWindow(tradeRemoteItemsID).GlobalPos()
	drawTradeOfferSlots(render, true, remote, height)
	return 1
}

// showTradeOfferTooltip_4C1120 identifies the first item in the pointed offer
// slot. GAME.EXE PE32 file offset 0x0C1120.
func showTradeOfferTooltip_4C1120(_ *gui.Window, _ *gui.WindowData, packedPosition uintptr) {
	point := tradePackedPoint(packedPosition)
	var slot *tradeOfferSlot
	if tradePointInWindow(tradeChildWindow(tradeLocalItemsID), point) {
		slot = tradeOfferAtPoint(false, point)
	} else if tradePointInWindow(tradeChildWindow(tradeRemoteItemsID), point) {
		slot = tradeOfferAtPoint(true, point)
	}
	if slot != nil && slot.displayDrawable != nil {
		item := slot.displayDrawable
		item.NetCode32 = slot.itemNetCodes[0]
		SetCursorTooltipUTF16_4776B0(ClientItemTooltipUTF16_4BF050(item))
	}
}
