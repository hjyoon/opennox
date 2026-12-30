package legacy

/*
#include "GAME3_1.h"
#include "noxstring.h"
#include "common__strman.h"
#include "client__gui__guimsg.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type tradeClientSlot = C.nox_gui_trade_slot

var tradeClientSlots = (*[2][C.NOX_GUI_TRADE_SLOT_COUNT]tradeClientSlot)(unsafe.Pointer(tradeClientStorage))

var (
	_ [C.sizeof_nox_gui_trade_slot]byte                   = [unsafe.Sizeof(tradeOfferSlot{})]byte{}
	_ [unsafe.Sizeof(*tradeClientSlots)]byte              = [unsafe.Sizeof(*tradeClientStorage)]byte{}
	_ [unsafe.Offsetof(tradeClientSlot{}.count)]byte      = [unsafe.Offsetof(tradeOfferSlot{}.itemCount)]byte{}
	_ [unsafe.Offsetof(tradeClientSlot{}.item_ids)]byte   = [unsafe.Offsetof(tradeOfferSlot{}.itemNetCodes)]byte{}
	_ [unsafe.Offsetof(tradeClientSlot{}.total_cost)]byte = [unsafe.Offsetof(tradeOfferSlot{}.totalGoldValue)]byte{}
)

//export sub_4C1710
func sub_4C1710(slot *tradeClientSlot, id C.uint32_t) C.int {
	return C.int(removeTradeSlotItemID_4C1710((*tradeOfferSlot)(unsafe.Pointer(slot)), uint32(id)))
}

//export sub_4C1760
func sub_4C1760(slot *C.nox_trade_const_slot_t, id C.uint32_t) C.int {
	return C.int(bool2int(tradeSlotContainsItemID_4C1760((*tradeOfferSlot)(unsafe.Pointer(slot)), uint32(id))))
}

//export nox_xxx_tradeClientAddItem_4C1790
func nox_xxx_tradeClientAddItem_4C1790(data *C.nox_trade_const_u8_t) *tradeClientSlot {
	packet := tradePacketBytes(data, server.TradeP2PItemPacketSize50FAE0)
	return (*tradeClientSlot)(unsafe.Pointer(addTradeOffer_4C1790(packet)))
}

//export sub_4C18E0
func sub_4C18E0(thing C.uint32_t, slot *C.nox_trade_const_slot_t) C.int {
	return C.int(bool2int(tradeSlotAcceptsThing_4C18E0((*tradeOfferSlot)(unsafe.Pointer(slot)), uint32(thing))))
}

//export sub_4C1910
func sub_4C1910(thing C.uint32_t) *tradeClientSlot {
	return (*tradeClientSlot)(unsafe.Pointer(findLocalTradeOfferSlot_4C1910(uint32(thing))))
}

//export sub_4C19C0
func sub_4C19C0(thing C.uint32_t) *tradeClientSlot {
	return (*tradeClientSlot)(unsafe.Pointer(findRemoteTradeOfferSlot_4C19C0(uint32(thing))))
}

//export sub_4C1B50
func sub_4C1B50(data *C.nox_trade_const_u8_t) C.int {
	return C.int(updateTradeGoldLabels_4C1B50(tradePacketBytes(data, server.TradeP2PBalancePacketSize50FA00)))
}

//export sub_4C1BC0
func sub_4C1BC0(data *C.nox_trade_const_u8_t) C.int {
	return C.int(updateTradeAcceptance_4C1BC0(tradePacketBytes(data, server.TradeP2PStatusPacketSize50F720)))
}

//export nox_gui_trade_slot_at
func nox_gui_trade_slot_at(remote, index C.int) *tradeClientSlot {
	return (*tradeClientSlot)(unsafe.Pointer(tradeOfferAt(remote != 0, int(index))))
}

//export nox_gui_trade_slots_reset
func nox_gui_trade_slots_reset() { resetTradeOfferSlots() }

//export sub_4C15D0
func sub_4C15D0(data *C.nox_trade_const_u8_t) C.int {
	return C.int(removeTradeOffer_4C15D0(tradePacketBytes(data, server.TradeP2PRemovePacketSize50FF90)))
}

func tradePacketBytes(data *C.nox_trade_const_u8_t, size int) []byte {
	if data == nil {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(data)), size)
}
