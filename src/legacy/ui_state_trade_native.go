package legacy

/*
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME4_1.h"
#include "client_ui_words.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_client_ui_words_storage
func nox_client_ui_words_storage() *C.nox_client_ui_words_t {
	return (*C.nox_client_ui_words_t)(unsafe.Pointer(clientUIWords))
}

var (
	_ [C.sizeof_nox_client_ui_words_t - unsafe.Sizeof(clientUIWordState{})]struct{}
	_ [unsafe.Sizeof(clientUIWordState{}) - C.sizeof_nox_client_ui_words_t]struct{}
)

// Each getter keeps the original signed 32-bit C ABI and reads the existing shared word.
//
//export sub_41E2F0
func sub_41E2F0() C.int { return C.int(clientUIWords.wolState_655408) }

//export nox_client_mousePriKey_430AF0
func nox_client_mousePriKey_430AF0() C.int { return C.int(clientUIWords.pickupMouseButton_699150) }

//export nox_xxx_cursor_430B00
func nox_xxx_cursor_430B00() C.int { return C.int(clientUIWords.pickupMouseDownCode_59AB84) }

//export sub_43AF30
func sub_43AF30() C.int { return C.int(clientUIWords.wolServerRecordReady_69B560) }

//export sub_43AF40
func sub_43AF40() C.int { return C.int(WOLHostSelectionActive_43AF40()) }

//export sub_43AF80
func sub_43AF80() C.int { return C.int(ClientJoinState_43AF80()) }

//export sub_4611A0
func sub_4611A0() C.int { return C.int(quickbarControls.targeting_ability) }

//export sub_4674A0
func sub_4674A0() C.int { return C.int(clientUIWords.localPlayerGold_6D7C2C) }

//export sub_4675B0
func sub_4675B0() C.int { return C.int(inventoryState.mode) }

//export sub_46A4A0
func sub_46A4A0() C.int { return C.int(*clientChatActive_6D8538) }

//export nox_xxx_playerGet_470A90
func nox_xxx_playerGet_470A90() C.int { return C.int(meterState.barsVisible) }

//export sub_478030
func sub_478030() C.int { return C.int(clientUIWords.shopActive_6E0914) }

//export sub_479590
func sub_479590() C.int { return C.int(clientUIWords.shopMode_6E0918) }

//export sub_47A260
func sub_47A260() C.int { return C.int(clientUIWords.npcDialogActive_6E6A54) }

//export sub_50FD20
func sub_50FD20(ptr unsafe.Pointer, owner *C.nox_object_t) C.int {
	return C.int(game4TradeOfferValue50FD20((*server.TradeSession)(ptr), asObjectS((*nox_object_t)(owner))))
}
