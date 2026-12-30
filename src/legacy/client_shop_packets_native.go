package legacy

/*
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "client__gui__guishop.h"
#include "client__gui__guimsg.h"

*/
import "C"

func shopItemPacket(command byte, item uint16, amount ...byte) C.int {
	return C.int(sendShopItemPacket(command, item, amount...))
}

//export sub_478040
func sub_478040() C.int { return C.int(tryClientShopClose_478040()) }

//export sub_478850
func sub_478850(position *C.int2, itemID, typeID, amount, extra C.uint32_t) {
	shopBuyAction.run(nil, uint32(itemID), uint32(typeID), uint32(amount), uint32(extra))
}

//export nox_client_tradeXxxBuyAccept_478880
func nox_client_tradeXxxBuyAccept_478880(typeID C.int, code C.short) {
	acceptShopBuy(uint32(typeID), uint16(code), 1)
}

//export sub_4788F0
func sub_4788F0(typeID, amount C.int) {
	confirmBulkShopPurchase_4788F0(uint32(typeID), int32(amount))
}

//export sub_479680
func sub_479680(position *C.int2, itemID, typeID, amount, extra C.uint32_t) {
	shopCancelSellAction.run(nil, uint32(itemID), uint32(typeID), uint32(amount), uint32(extra))
}

//export sub_479690
func sub_479690(position *C.int2, itemID, typeID, amount, extra C.uint32_t) {
	shopSellAction.run(nil, uint32(itemID), uint32(typeID), uint32(amount), uint32(extra))
}

//export nox_client_tradeXxxSellAccept_4796D0
func nox_client_tradeXxxSellAccept_4796D0(code C.short) C.int {
	return shopItemPacket(24, uint16(code))
}

//export sub_479700
func sub_479700(typeID C.short, amount C.char) C.int {
	return shopItemPacket(25, uint16(typeID), byte(amount))
}

//export sub_479810
func sub_479810(position *C.int2, itemID, typeID, amount, extra C.uint32_t) {
	shopCancelRepairAction.run(nil, uint32(itemID), uint32(typeID), uint32(amount), uint32(extra))
}

//export sub_479820
func sub_479820(position *C.int2, itemID, typeID, amount, extra C.uint32_t) {
	shopRepairAction.run(nil, uint32(itemID), uint32(typeID), uint32(amount), uint32(extra))
}

//export sub_479840
func sub_479840(code C.short) C.int { return shopItemPacket(26, uint16(code)) }
