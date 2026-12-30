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
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

const (
	tradeCellSize                    = 50
	tradeDragOriginOffset_716700     = 0x716700 - 0x5D4594 // Two signed DWORDs stored at 004C0861 and 004C0867.
	tradeDragSideOffset_716B04       = 0x716B04 - 0x5D4594 // DWORD selected at 004C0692 and cleared at 004C08B6.
	tradeRemoteNameTextOffset_716938 = 0x716938 - 0x5D4594
	tradeCancelRequest               = 14
	tradeRemoveItemRequest           = 16
	tradeAcceptRequest               = 17
	tradeLocalClickTimerSlot         = 2
	tradeRemoteClickTimerSlot        = 3
)

type tradeDragSide uint32

const (
	tradeLocalDrag tradeDragSide = iota
	tradeRemoteDrag
)

func tradeChildWindow(id uint) *gui.Window {
	return legacyWindowChildByID(tradeWindow_716D80, int32(id))
}

func tradeActionPacket(command byte) int32 {
	data := [2]byte{byte(netmsg.MSG_TRADE), command}
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, netlist.Kind0, data[:])))
}

// sendTradeItemRemoval_4C08E0 sends the selected offer item's original packet.
// GAME.EXE PE32 file offset 0x0C08E0.
func sendTradeItemRemoval_4C08E0(item *client.Drawable) int32 {
	data := [4]byte{byte(netmsg.MSG_TRADE), tradeRemoveItemRequest}
	binary.LittleEndian.PutUint16(data[2:], uint16(objectFieldDrawableCode578B00(item)))
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, netlist.Kind0, data[:])))
}

func tradePointInWindow(win *gui.Window, point ntype.Point32) bool {
	pos, size := win.GlobalPos(), win.Size()
	x, y := int32(pos.X), int32(pos.Y)
	return point.X >= x && point.X <= x+int32(size.X) && point.Y >= y && point.Y <= y+int32(size.Y)
}

func tradeLocalOfferAtPoint_4C0910(point ntype.Point32) *tradeOfferSlot {
	return tradeOfferAtPoint(false, point)
}

func tradeRemoteOfferAtPoint_4C11E0(point ntype.Point32) *tradeOfferSlot {
	return tradeOfferAtPoint(true, point)
}

// tradeOfferAtPoint follows the cell search at 004C0910 and 004C11E0
// (PE32 0x0C0910 and 0x0C11E0). Scan rows left to right over column-major slots.
func tradeOfferAtPoint(remote bool, point ntype.Point32) *tradeOfferSlot {
	origin := tradeChildWindow(tradeLocalItemsID + uint(bool2int(remote))).GlobalPos()
	for row := int32(0); row < 2; row++ {
		for col := int32(0); col < 2; col++ {
			x, y := int32(origin.X)+tradeCellSize*col, int32(origin.Y)+tradeCellSize*row
			bounds := [4]int32{x, y, x + tradeCellSize, y + tradeCellSize}
			if guiGeometryPointInRect4281F0(&point, &bounds) != 0 {
				return tradeOfferAt(remote, int(row+2*col))
			}
		}
	}
	return nil
}

func tradePackedPoint(word uintptr) ntype.Point32 {
	return ntype.Point32{X: int32(uint16(word)), Y: int32(uint32(word) >> 16)}
}

// handleTradePointer_4C0630 handles the trade drag. GAME.EXE PE32 offset 0x0C0630.
func handleTradePointer_4C0630(event int, point ntype.Point32) int {
	switch event {
	case int(input.NOX_MOUSE_LEFT_DOWN):
		if tradePointInWindow(tradeChildWindow(tradeLocalItemsID), point) {
			if slot := tradeLocalOfferAtPoint_4C0910(point); slot != nil && slot.itemCount != 0 && slot.displayDrawable != nil {
				startTradeDrag(slot, point)
			}
		}
		return 1
	case int(input.NOX_MOUSE_LEFT_DRAG_END), int(input.NOX_MOUSE_LEFT_UP):
		if GetClient().Cli().GUI.Captured() == tradeWindow_716D80 {
			tradeWindow_716D80.Capture(false)
		}
		if state := clientItemStorageNative; state.tradeDragged != nil && state.tradeSource != nil {
			finishTradeDrag(point)
		}
		return 1
	default:
		return 0
	}
}

func startTradeDrag(slot *tradeOfferSlot, point ntype.Point32) {
	tradeWindow_716D80.Capture(true)
	MarkLegacyInputSlotFrame_4160D0(tradeLocalClickTimerSlot)
	*memmap.PtrT[ntype.Point32](0x5D4594, tradeDragOriginOffset_716700) = point
	item := slot.displayDrawable
	storage := clientItemStorageNative
	storeForeignPointer(unsafe.Pointer(&storage.tradeDragged), unsafe.Pointer(item))
	item.NetCode32 = slot.itemNetCodes[slot.itemCount-1]
	slot.itemNetCodes[slot.itemCount-1] = 0
	GetClient().Cli().SetDraggedItem_477690(item)
	slot.itemCount--
	if slot.itemCount == 0 {
		slot.displayDrawable = nil
	}
	storeForeignPointer(unsafe.Pointer(&storage.tradeSource), unsafe.Pointer(slot))
	*memmap.PtrT[tradeDragSide](0x5D4594, tradeDragSideOffset_716B04) = tradeLocalDrag
	Nox_xxx_clientPlaySoundSpecial_452D80(791, 100)
}

func tradeShortClick(point ntype.Point32, timerSlot byte) bool {
	origin := memmap.PtrT[ntype.Point32](0x5D4594, tradeDragOriginOffset_716700)
	dx, dy := origin.X-point.X, origin.Y-point.Y
	return !LegacyInputSlotElapsed_4160F0(timerSlot, gameFPS()/3) && dx*dx+dy*dy < 100
}

func finishTradeDrag(point ntype.Point32) {
	storage := clientItemStorageNative
	var remove bool
	switch *memmap.PtrT[tradeDragSide](0x5D4594, tradeDragSideOffset_716B04) {
	case tradeLocalDrag:
		remove = !tradePointInWindow(tradeChildWindow(tradeLocalItemsID), point) || tradeShortClick(point, tradeLocalClickTimerSlot)
	case tradeRemoteDrag:
		remove = !tradePointInWindow(tradeChildWindow(tradeRemoteItemsID), point) || tradeShortClick(point, tradeRemoteClickTimerSlot)
	}
	if remove {
		// 004C071B and 004C0790 reload the dragged item after the timer check.
		sendTradeItemRemoval_4C08E0((*client.Drawable)(storage.tradeDragged))
	}
	slot := (*tradeOfferSlot)(storage.tradeSource)
	item := (*client.Drawable)(storage.tradeDragged)
	slot.itemNetCodes[slot.itemCount] = item.NetCode32
	slot.itemCount++
	if slot.itemCount == 1 {
		slot.displayDrawable = item
	}
	GetClient().Cli().ClearDraggedItem_4776A0()
	storage.tradeDragged, storage.tradeSource = nil, nil
}

func handleTradeButton_4C0C90(event int, control *gui.Window) int {
	if event == gui.EventControlActivated {
		id := control.ID()
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch id {
		case tradeLocalAcceptID:
			tradeActionPacket(tradeAcceptRequest)
		case tradeCancelID:
			tradeActionPacket(tradeCancelRequest)
		}
	}
	return 0
}

func clientTradeState_4C12C0() uint32 { return tradeActive_716D98 }

func showClientTrade_4C12D0() int32 {
	if clientTradeState_4C12C0() == 0 {
		return 0
	}
	return int32(tradeWindow_716D80.ShowModal())
}

func setClientTradeNames(player *server.Player) int32 {
	ownedServerWindowText(tradeChildWindow(tradeLocalNameID), gui.EventStaticTextSetText, unsafe.Pointer(&player.NameFinal[0]), 0)
	return int32(ownedServerWindowText(tradeChildWindow(tradeRemoteNameID), gui.EventStaticTextSetText,
		memmap.PtrOff(0x5D4594, tradeRemoteNameTextOffset_716938), 0))
}

func startClientTrade_4C1320(packet unsafe.Pointer) int32 {
	player := LocalClientPlayer_853BB0()
	if player == nil || packet == nil || tradeActive_716D98 == 1 {
		return 0
	}
	tradeActive_716D98 = 1
	resetClientTradeContents_4C1410()
	copyLegacyWide(memmap.PtrUint16(0x5D4594, tradeRemoteNameTextOffset_716938), (*uint16)(unsafe.Add(packet, 2)))
	tradeWindow_716D80.SetEnabled(true)
	showClientTrade_4C12D0()
	tradeWindow_716D80.SetPos(image.Pt(198, 193))
	setClientTradeNames(player)
	openInventoryTray_467BB0()
	return 1
}

// resetClientTradeContents clears the trade display and the current offers.
// GAME.EXE 004C1410 is at PE32 file offset 0x0C1410.
func resetClientTradeContents_4C1410() int32 {
	for _, label := range tradeGoldLabels {
		*memmap.PtrUint16(0x5D4594, label.textOffset) = 0
	}
	ownedServerWindowText(tradeChildWindow(tradeLocalNameID), gui.EventStaticTextSetText, memmap.PtrOff(0x5D4594, tradeDraftLocalNameOffset_716DA4), 0)
	ownedServerWindowText(tradeChildWindow(tradeRemoteNameID), gui.EventStaticTextSetText, memmap.PtrOff(0x5D4594, tradeDraftRemoteNameOffset_716DA8), 0)
	resetTradeOfferSlots()
	var text [64]uint16
	args := [...]formatValue{{number: 0}}
	format := memmap.PtrUint16(0x5D4594, tradeZeroGoldFormatOffset_7169B8)
	formatWithArgs(&text[0], uintptr(len(text)-1), format, formatArguments{values: args[:]})
	var result uintptr
	for _, label := range tradeGoldLabels {
		result = ownedServerWindowText(tradeChildWindow(label.windowID), gui.EventStaticTextSetText, unsafe.Pointer(&text[0]), 0)
	}
	tradeLocalAccepted_716D84, tradeRemoteAccepted_716D88 = 0, 0
	storage := clientItemStorageNative
	storage.tradeDragged, storage.tradeSource = nil, nil
	storage.tradeLocal, storage.tradeRemote = nil, nil
	return int32(result)
}

func finishClientTrade_4C1590() int32 {
	if clientTradeState_4C12C0() == 0 {
		return 0
	}
	resetClientTradeContents_4C1410()
	tradeWindow_716D80.Hide()
	tradeWindow_716D80.SetEnabled(false)
	tradeActive_716D98 = 0
	return int32(CloseInventoryTray_467C10())
}

func prepareClientTrade_4C1BF0() int32 {
	result := tradeActive_716D98
	player := LocalClientPlayer_853BB0()
	if result != 0 && player != nil {
		resetClientTradeContents_4C1410()
		return setClientTradeNames(player)
	}
	return int32(result)
}
