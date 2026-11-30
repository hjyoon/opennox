package legacy

/*
#include "GAME4_1.h"
#include "server__system__trade.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var legacyTradePools = (*C.nox_legacy_trade_pools_t)(unsafe.Pointer(legacyTradePoolState))

var (
	_ [C.sizeof_nox_legacy_trade_pools_t - unsafe.Sizeof(legacyTradePoolStorage{})]struct{}
	_ [unsafe.Sizeof(legacyTradePoolStorage{}) - C.sizeof_nox_legacy_trade_pools_t]struct{}
)

//export nox_legacy_trade_pool_storage
func nox_legacy_trade_pool_storage() *C.nox_legacy_trade_pools_t { return legacyTradePools }

//export sub_50F6B0
func sub_50F6B0(ptr unsafe.Pointer) C.int { return C.int(releaseTradeOffer((*server.TradeItem)(ptr))) }

//export sub_510000
func sub_510000(ptr unsafe.Pointer) { releaseTradeSession((*server.TradeSession)(ptr)) }
