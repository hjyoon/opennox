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

var tradeWindowEventC, tradeWindowInputC, tradeWindowDrawC, tradeWindowTooltipC unsafe.Pointer

func InitializeTradeWindow_4C09D0() int {
	initialize := clientTradeWindowEvent
	if tradeWindowEventC != nil {
		initialize = gui.WrapFuncC(tradeWindowEventC)
	}
	root := Nox_new_window_from_file("Trade.wnd", initialize)
	tradeWindow = root
	if root == nil {
		return 0
	}
	root.AddCleanup(func() {
		if tradeWindow == root {
			tradeWindow, tradeActive = nil, 0
		}
	})
	if tradeWindowEventC != nil {
		root.SetMessageProcC(tradeWindowEventC)
		root.SetInputProcC(tradeWindowInputC)
		root.SetDrawC(tradeWindowDrawC)
		root.SetTooltipFunc(nil)
	} else {
		root.SetAllFuncs(clientTradeWindowInput, drawClientTradeWindow, nil)
	}
	strings := GetClient().Cli().Strings()
	root.DrawData().SetTooltip(strings, alloc.GoString16(loadClientTradeString("TradeMain")))
	setTip := func(id uint, key string) {
		tradeChildWindow(id).DrawData().SetTooltip(strings, alloc.GoString16(loadClientTradeString(key)))
	}
	setTip(3702, "TradePlayerName")
	setTip(3703, "TradeVendorName")
	for _, id := range [...]uint{3704, 3705} {
		w := tradeChildWindow(id)
		if tradeWindowTooltipC != nil {
			w.SetTooltipFunc(tradeWindowTooltipC)
		} else {
			w.SetTooltip(tradeWindowTooltip)
		}
	}
	setTip(3708, "TradePlayerAccept")
	setTip(3709, "TradeVendorAccept")
	setTip(3710, "TradeCancel")
	root.Hide()
	root.SetEnabled(false)
	resetTradeOfferSlots()
	copyLegacyWide(memmap.PtrUint16(0x5D4594, 1319972), loadClientTradeString("TotalValueLabel"))
	display := clientDisplayStorageNative
	for _, offset := range [...]uintptr{1320188, 1320192, 1320204, 1320208} {
		*memmap.PtrUint32(0x5D4594, offset) = 0
	}
	for _, offset := range [...]uintptr{1320196, 1320220} {
		*memmap.PtrUint32(0x5D4594, offset) = uint32(display.width)
		*memmap.PtrUint32(0x5D4594, offset+4) = uint32(display.height)
	}
	root.OnCanvasResize(func(_, size image.Point) { resizeClientOverlayViewport(1320188, size) })
	for i, name := range [...]string{
		"TradeBase", "TradeLeftAcceptPushed", "TradeLeftAcceptLit", "TradeRightAcceptLit", "TradeCancelLit", "TradeGold",
	} {
		*memmap.PtrPtr(0x5D4594, 1320164+4*uintptr(i)) = unsafe.Pointer(Nox_xxx_gLoadImg(name).C())
	}
	return 1
}

func clientTradeWindowEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	sender, _ := ev.EventArgsC()
	return gui.RawEventResp(handleTradeButton(ev.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func clientTradeWindowInput(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleTradePointer(ev.EventCode(), tradePackedPoint(packed)))
}

func drawClientTradeSlots(render Render2, remote bool, origin image.Point, fontHeight int32) {
	font := render.GetFonts().AsFont(nil)
	for row := int32(0); row < 2; row++ {
		for col := int32(0); col < 2; col++ {
			slot := tradeOfferAt(remote, int(row+2*col))
			if slot.count == 0 || slot.drawable == nil {
				continue
			}
			x, y := int32(origin.X)+col*tradeCellSize, int32(origin.Y)+row*tradeCellSize
			slot.drawable.SetPos(image.Pt(int(x+25), int(y+25)))
			viewport := packedGUIViewport(1320188)
			slot.drawable.CallDraw(&viewport)
			render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
			render.DrawString(font, strconv.Itoa(int(int32(slot.count))), image.Pt(int(x+5), int(y+5)))
			render.Data().SetTextColor(noxcolor.RGBA5551(clientRenderColors.yellow))
			render.DrawString(font, strconv.Itoa(int(int32(slot.total))), image.Pt(int(x+5), int(y+45-fontHeight)))
		}
	}
}

func drawClientTradeWindow(_ *gui.Window, _ *gui.WindowData) int {
	pos := tradeWindow.Offs()
	x, y := int32(pos.X), int32(pos.Y)
	render := GetClient().R2()
	drawImage := func(offset uintptr, x, y int32) {
		handle := noxrender.ImageHandle(*memmap.PtrPtr(0x5D4594, offset))
		render.DrawImageAt(render.GetBag().AsImage(handle), image.Pt(int(x), int(y)))
	}
	drawImage(1320164, x, y)
	for i, offset := range [...]uintptr{1320240, 1320868, 1320100} {
		ownedServerWindowText(tradeChildWindow(uint(3711+i)), 16385, memmap.PtrOff(0x5D4594, offset), 0)
	}
	for _, offset := range [...]uintptr{183696, 183704} {
		gx := x + memmap.Int32(0x587000, offset) - 64
		gy := y + memmap.Int32(0x587000, offset+4) - 64
		drawImage(1320184, gx, gy)
	}
	accept := tradeChildWindow(3708)
	if tradeLocalAccepted != 0 {
		drawImage(1320172, x, y)
	} else if accept.DrawData().StateFlags&4 != 0 {
		drawImage(1320168, x, y)
	}
	if tradeRemoteAccepted != 0 {
		drawImage(1320176, x, y)
	}
	cancel := tradeChildWindow(3710)
	if memmap.Uint32(0x5D4594, 1320960) != 0 || cancel.DrawData().StateFlags&4 != 0 {
		drawImage(1320180, x, y)
	}
	local := tradeChildWindow(3704).GlobalPos()
	height := int32(render.FontHeight(render.GetFonts().AsFont(nil)))
	drawClientTradeSlots(render, false, local, height)
	remote := tradeChildWindow(3705).GlobalPos()
	drawClientTradeSlots(render, true, remote, height)
	return 1
}

func tradeWindowTooltip(_ *gui.Window, _ *gui.WindowData, word uintptr) {
	point := tradePackedPoint(word)
	var slot *tradeOfferSlot
	if tradePointInWindow(tradeChildWindow(3704), point) {
		slot = tradeOfferAtPoint(false, point)
	} else if tradePointInWindow(tradeChildWindow(3705), point) {
		slot = tradeOfferAtPoint(true, point)
	}
	if slot != nil && slot.count != 0 && slot.drawable != nil {
		item := slot.drawable
		item.NetCode32 = slot.itemIDs[0]
		SetCursorTooltipUTF16_4776B0(clientItemTooltipWide_4BF050(item, clientItemTooltipDepsFactory_4BF050()))
	}
}
