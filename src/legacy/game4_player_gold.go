package legacy

/*
#include <stdint.h>
#include "GAME4.h"
#include "GAME5_2.h"
*/
import "C"

//export nox_xxx_playerAddGold_4FA590
func nox_xxx_playerAddGold_4FA590(unit *C.nox_object_t, delta C.int32_t) C.int32_t {
	return C.int32_t(game4GoldAdd(asObjectS(unit), uint32(delta)))
}

//export nox_xxx_playerSubGold_4FA5D0
func nox_xxx_playerSubGold_4FA5D0(unit *C.nox_object_t, amount C.uint32_t) C.int32_t {
	return C.int32_t(game4GoldSub(asObjectS(unit), uint32(amount)))
}

//export nox_object_setGold_4FA620
func nox_object_setGold_4FA620(unit *C.nox_object_t, delta C.int) {
	Nox_object_setGold_4FA620(asObjectS(unit), int(int32(delta)))
}

//export nox_xxx_playerGetGold_4FA6B0
func nox_xxx_playerGetGold_4FA6B0(unit *C.nox_object_t) C.int {
	return C.int(game4GoldGet(asObjectS(unit)))
}

//export nox_object_getGold_4FA6D0
func nox_object_getGold_4FA6D0(unit *C.nox_object_t) C.int {
	return C.int(int32(objectGetGoldNative4FA6D0(asObjectS(unit))))
}
