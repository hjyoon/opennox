package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var clientTradePacketSizes = [...]uint8{
	1: 2, 2: 2, 3: server.TradeP2PStatusPacketSize50F720, 4: server.TradeP2PItemPacketSize50FAE0,
	5: server.TradeP2PRemovePacketSize50FF90, 6: server.TradeP2PBalancePacketSize50FA00, 7: 2, 8: 18, 9: 4,
	12: 52, 13: 86, 27: 4, 29: 8, 31: 8,
}

func clientTradeStartPeer(data []byte) {
	// The ABI reader accepts a terminated name after the two header bytes.
	var packet [27]uint16
	for i := 0; i < len(data)/2; i++ {
		packet[i] = binary.LittleEndian.Uint16(data[2*i : 2*i+2])
	}
	startClientTrade_4C1320(unsafe.Pointer(&packet[0]))
}

func clientTradeStartShop(data []byte) {
	var title [26]uint16
	for i := 0; i < len(title)-1; i++ {
		title[i] = binary.LittleEndian.Uint16(data[4+2*i : 6+2*i])
	}
	introKey := alloc.GoStringS(data[54:86])
	kind := int32(binary.LittleEndian.Uint16(data[2:4]))
	openClientShop_478FD0(&title[0], introKey, kind)
}

// receiveClientTradePacket_4937C5 dispatches MSG_TRADE in GAME.EXE. The original
// subtype selectors are at 00494700 and the destinations are at 004946C4.
func receiveClientTradePacket_4937C5(data []byte) int {
	if len(data) < 2 || int(data[1]) >= len(clientTradePacketSizes) {
		return -1
	}
	size := int(clientTradePacketSizes[data[1]])
	if size == 0 || len(data) < size {
		return -1
	}
	if !Nox_client_isConnected() {
		return size
	}
	word := func(offset int) uint16 { return binary.LittleEndian.Uint16(data[offset : offset+2]) }
	switch data[1] {
	case 1:
		finishClientTrade_4C1590()
	case 2:
		CloseShopWindow_479280()
	case 3:
		updateTradeAcceptance_4C1BC0(data[:size])
	case 4:
		addTradeOffer_4C1790(data[:size])
	case 5:
		removeTradeOffer_4C15D0(data[:size])
	case 6:
		updateTradeGoldLabels_4C1B50(data[:size])
	case 7:
		prepareClientTrade_4C1BF0()
	case 8:
		price := binary.LittleEndian.Uint32(data[6:10])
		addShopStock_479300(uint32(word(2)), uint32(word(4)), price, word(10), (*[4]byte)(data[14:18]))
	case 9:
		removeShopStock_479480(uint32(word(2)))
	case 12:
		clientTradeStartPeer(data[:size])
	case 13:
		clientTradeStartShop(data[:size])
	case 27:
		showShopInsufficientGold_479520(int32(word(2)))
	case 29:
		openShopSellAmountDialog_4795E0(uint32(word(2)), int32(binary.LittleEndian.Uint32(data[4:8])))
	case 31:
		openShopRepairAmountDialog_479740(uint32(word(2)), binary.LittleEndian.Uint32(data[4:8]))
	}
	return size
}
