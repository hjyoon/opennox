package legacy

/*
#include "GAME1_1.h"
#include <stdlib.h>

typedef const char wol_const_char_t;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type wolEndpointPort = C.uint16_t

func init() { wolFreeForeignRecord = func(record unsafe.Pointer) { C.free(record) } }

//export sub_41EC30
func sub_41EC30() C.int { return C.int(clearWOLChannelMessages()) }

//export sub_41F4B0
func sub_41F4B0() C.int { return C.int(clearWOLGames()) }

//export sub_41F790
func sub_41F790(name *C.wol_const_char_t) *C.uint32_t {
	if name == nil {
		return nil
	}
	return (*C.uint32_t)(unsafe.Pointer(findWOLGame(alloc.GoString((*byte)(unsafe.Pointer(name))))))
}

//export sub_41F800
func sub_41F800(name *C.wol_const_char_t) unsafe.Pointer {
	if game := sub_41F790(name); game != nil {
		return (*wolGameListNode)(unsafe.Pointer(game)).Data
	}
	return nil
}

//export sub_41D650
func sub_41D650() C.int {
	sub_41F800((*C.wol_const_char_t)(sub_41FA40()))
	*memmap.PtrUint32(0x5D4594, 371700) = 1
	return 0
}

//export sub_41D670
func sub_41D670(_ *C.char) C.int {
	var address [128]C.char
	var port C.uint16_t
	if sub_420230(&address[0], &port) != 0 {
		wolAbortLadderRequest()
	}
	return 0
}

//export sub_41D6C0
func sub_41D6C0() C.int {
	var address [128]C.char
	var port C.uint16_t
	if sub_420230(&address[0], &port) == 0 {
		return 0
	}
	players := &GetServer().S().Players
	split := players.Count() > 25
	for player, i := players.First(), 0; player != nil; player, i = players.Next(player), i+1 {
		// The stock second batch starts after the first 25 and the intervening player.
		if split && i == 25 {
			continue
		}
		if player.Field2096Buf[0] != 0 {
			wolAbortLadderRequest()
		}
	}
	return 1
}

func wolAbortLadderRequest() {
	sub_4200E0()
	C.abort()
}

//export sub_420230
func sub_420230(address *C.char, port *C.uint16_t) C.int {
	if address == nil || port == nil {
		return 0
	}
	for endpoint := *wolServiceListHead(); endpoint != nil; endpoint = endpoint.Next {
		if wolEqualFoldASCII(alloc.GoStringS(endpoint.Kind[:]), "LAD") && wolReadEndpoint(endpoint, address, port) {
			return 1
		}
	}
	return 0
}

//export sub_420360
func sub_420360(address *C.char, port *C.uint16_t) C.int {
	return C.int(wolGameresEndpoint((*byte)(unsafe.Pointer(address)), (*uint16)(unsafe.Pointer(port))))
}

func wolReadEndpoint(endpoint *wolServiceEntry, address *C.char, port *C.uint16_t) bool {
	return wolReadNativeEndpoint(endpoint, (*byte)(unsafe.Pointer(address)), (*uint16)(unsafe.Pointer(port)))
}
