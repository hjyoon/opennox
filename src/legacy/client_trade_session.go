package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

const tradeCellSize = 50

func tradeChildWindow(id uint) *gui.Window {
	return legacyWindowChildByID(tradeWindow, int32(id))
}

func tradeActionPacket(command byte) int32 {
	data := [2]byte{0xc9, command}
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, netlist.Kind0, data[:])))
}

func sendTradeItemRemoval(item *client.Drawable) int32 {
	data := [4]byte{0xc9, 16}
	binary.LittleEndian.PutUint16(data[2:], uint16(objectFieldDrawableCode578B00(item)))
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, netlist.Kind0, data[:])))
}

func tradePointInWindow(win *gui.Window, point ntype.Point32) bool {
	pos, size := win.GlobalPos(), win.Size()
	x, y := int32(pos.X), int32(pos.Y)
	return point.X >= x && point.X <= x+int32(size.X) && point.Y >= y && point.Y <= y+int32(size.Y)
}

func tradeOfferAtPoint(remote bool, point ntype.Point32) *tradeOfferSlot {
	origin := tradeChildWindow(3704 + uint(bool2int(remote))).GlobalPos()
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

func handleTradePointer(event int, point ntype.Point32) int {
	switch event {
	case 5:
		if tradePointInWindow(tradeChildWindow(3704), point) {
			if slot := tradeOfferAtPoint(false, point); slot != nil && slot.count != 0 && slot.drawable != nil {
				startTradeDrag(slot, point)
			}
		}
		return 1
	case 6, 7:
		if GetClient().Cli().GUI.Captured() == tradeWindow {
			tradeWindow.Capture(false)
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
	tradeWindow.Capture(true)
	MarkLegacyInputSlotFrame_4160D0(2)
	*memmap.PtrT[ntype.Point32](0x5D4594, 1319276) = point
	item := slot.drawable
	storage := clientItemStorageNative
	storeForeignPointer(unsafe.Pointer(&storage.tradeDragged), unsafe.Pointer(item))
	item.NetCode32 = slot.itemIDs[slot.count-1]
	slot.itemIDs[slot.count-1] = 0
	Nox_xxx_cursorSetDraggedItem_477690(item)
	slot.count--
	if slot.count == 0 {
		slot.drawable = nil
	}
	storeForeignPointer(unsafe.Pointer(&storage.tradeSource), unsafe.Pointer(slot))
	*memmap.PtrUint32(0x5D4594, 1320304) = 0
	Nox_xxx_clientPlaySoundSpecial_452D80(791, 100)
}

func tradeShortClick(point ntype.Point32, key byte) bool {
	dx := memmap.Int32(0x5D4594, 1319276) - point.X
	dy := memmap.Int32(0x5D4594, 1319280) - point.Y
	return !LegacyInputSlotElapsed_4160F0(key, gameFPS()/3) && dx*dx+dy*dy < 100
}

func finishTradeDrag(point ntype.Point32) {
	storage := clientItemStorageNative
	item := (*client.Drawable)(storage.tradeDragged)
	switch memmap.Uint32(0x5D4594, 1320304) {
	case 0:
		if !tradePointInWindow(tradeChildWindow(3704), point) || tradeShortClick(point, 2) {
			sendTradeItemRemoval(item)
		}
	case 1:
		if !tradePointInWindow(tradeChildWindow(3705), point) || tradeShortClick(point, 3) {
			sendTradeItemRemoval(item)
		}
	}
	slot := (*tradeOfferSlot)(storage.tradeSource)
	item = (*client.Drawable)(storage.tradeDragged)
	slot.itemIDs[slot.count] = item.NetCode32
	slot.count++
	if slot.count == 1 {
		slot.drawable = item
	}
	Nox_xxx_cursorResetDraggedItem_4776A0()
	storage.tradeDragged, storage.tradeSource = nil, nil
}

func handleTradeButton(event int, control *gui.Window) int {
	if event == 16391 {
		id := control.ID()
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch id {
		case 3708:
			tradeActionPacket(17)
		case 3710:
			tradeActionPacket(14)
		}
	}
	return 0
}

func showClientTrade() int32 {
	if tradeActive == 0 {
		return 0
	}
	return int32(tradeWindow.ShowModal())
}

func setClientTradeNames(player *server.Player) int32 {
	ownedServerWindowText(tradeChildWindow(3702), 16385, unsafe.Pointer(&player.NameFinal[0]), 0)
	return int32(ownedServerWindowText(tradeChildWindow(3703), 16385, memmap.PtrOff(0x5D4594, 1319844), 0))
}

func startClientTrade(packet unsafe.Pointer) int32 {
	player := LocalClientPlayer_853BB0()
	if player == nil || packet == nil || tradeActive == 1 {
		return 0
	}
	tradeActive = 1
	resetClientTradeContents()
	copyLegacyWide(memmap.PtrUint16(0x5D4594, 1319844), (*uint16)(unsafe.Add(packet, 2)))
	tradeWindow.SetEnabled(true)
	showClientTrade()
	tradeWindow.SetPos(image.Pt(198, 193))
	setClientTradeNames(player)
	openInventoryTray_467BB0()
	return 1
}

func resetClientTradeContents() int32 {
	for _, offset := range [...]uintptr{1320240, 1320868, 1320100} {
		*memmap.PtrUint16(0x5D4594, offset) = 0
	}
	ownedServerWindowText(tradeChildWindow(3702), 16385, memmap.PtrOff(0x5D4594, 1320976), 0)
	ownedServerWindowText(tradeChildWindow(3703), 16385, memmap.PtrOff(0x5D4594, 1320980), 0)
	resetTradeOfferSlots()
	var text [64]uint16
	args := [...]formatValue{{number: 0}}
	formatWithArgs(&text[0], 0x3fffffff, memmap.PtrUint16(0x5D4594, 1319972), formatArguments{values: args[:]})
	ptr := unsafe.Pointer(&text[0])
	ownedServerWindowText(tradeChildWindow(3711), 16385, ptr, 0)
	ownedServerWindowText(tradeChildWindow(3712), 16385, ptr, 0)
	result := ownedServerWindowText(tradeChildWindow(3713), 16385, ptr, 0)
	tradeLocalAccepted, tradeRemoteAccepted = 0, 0
	storage := clientItemStorageNative
	storage.tradeDragged, storage.tradeSource = nil, nil
	storage.tradeLocal, storage.tradeRemote = nil, nil
	return int32(result)
}

func finishClientTrade() int32 {
	if tradeActive == 0 {
		return 0
	}
	resetClientTradeContents()
	tradeWindow.Hide()
	tradeWindow.SetEnabled(false)
	tradeActive = 0
	return int32(CloseInventoryTray_467C10())
}

func prepareClientTrade() int32 {
	result := tradeActive
	player := LocalClientPlayer_853BB0()
	if result != 0 && player != nil {
		resetClientTradeContents()
		return setClientTradeNames(player)
	}
	return int32(result)
}
