package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type game4TradeRuntimeProvider interface {
	Game4TradeP2PRuntime() server.TradeP2PRuntime50F3A0
	Game4ShopBuyRuntime() server.ShopBuyRuntime5100C0
	Game4ShopSellRuntime() server.ShopSellRuntime5109C0
	Game4ShopRepairRuntime() server.ShopRepairRuntime5108D0
	Game4TradePacketNative(*server.Object, []byte) int
	Game4TradeStartNative50EF10(starter, target *server.Object) *server.TradeSession
	Game4ShopOpenNative50E8F0(player, merchant *server.Object) *server.TradeSession
	Game4ShopLoadNative50E970(session *server.TradeSession)
}

// A scoped test override supplies actual server transaction services, never
// substitute gold/transaction algorithms. Tests restore it before returning.
type game4TradeServices struct {
	world   *server.Server
	p2p     func() server.TradeP2PRuntime50F3A0
	buy     func() server.ShopBuyRuntime5100C0
	sell    func() server.ShopSellRuntime5109C0
	repair  func() server.ShopRepairRuntime5108D0
	packet  func(*server.Object, []byte) int
	start   func(starter, target *server.Object) *server.TradeSession
	open    func(player, merchant *server.Object) *server.TradeSession
	load    func(session *server.TradeSession)
	reprice func(session *server.TradeSession)
}

var game4TradeServicesForTest *game4TradeServices

func game4TradeRuntime() game4TradeServices {
	if override := game4TradeServicesForTest; override != nil {
		return *override
	}
	root := GetServer()
	provider, ok := root.(game4TradeRuntimeProvider)
	if !ok {
		panic("GAME4 native trade runtime is not connected")
	}
	return game4TradeServices{
		world: root.S(), p2p: provider.Game4TradeP2PRuntime,
		buy: provider.Game4ShopBuyRuntime, sell: provider.Game4ShopSellRuntime,
		repair: provider.Game4ShopRepairRuntime, packet: provider.Game4TradePacketNative,
		start: provider.Game4TradeStartNative50EF10,
		open:  provider.Game4ShopOpenNative50E8F0,
		load:  provider.Game4ShopLoadNative50E970,
		reprice: func(session *server.TradeSession) {
			game4TradeReprice50FB90(session)
		},
	}
}

func game4GoldReturn50F7F0(owner, gold *server.Object) uintptr {
	if uint8(owner.ObjClass)&4 == 0 {
		return uintptr(unsafe.Pointer(owner))
	}
	return uintptr(game4GoldAdd(owner, gold.InitDataGold().Amount))
}

func game4TradeOfferValue50FD20(session *server.TradeSession, owner *server.Object) uint32 {
	var gold *server.Object
	var head *server.TradeItem
	if session.FirstTrader == owner {
		gold, head = session.FirstGoldOffer, session.FirstOffer
	} else {
		gold, head = session.SecondGoldOffer, session.SecondOffer
	}
	result := gold.InitDataGold().Amount
	for node := head; node != nil; node = node.Next {
		result += node.Cost
	}
	return result
}

// The return word carries either a scalar result or the native address of a
// session's gold amount.
func game4TradeReprice50FB90(session *server.TradeSession) uintptr {
	first := session.FirstTrader
	result := uintptr(uint32(first.ObjClass) & 4)
	if result == 4 && uint8(session.SecondTrader.ObjClass)&4 == 4 {
		return result
	}
	goldA := session.FirstGoldOffer.InitDataGold()
	if result != 0 {
		game4GoldAdd(first, goldA.Amount)
	}
	goldA.Amount = 0
	second := session.SecondTrader
	goldB := session.SecondGoldOffer.InitDataGold()
	if uint8(second.ObjClass)&4 != 0 {
		game4GoldAdd(second, goldB.Amount)
	}
	goldB.Amount = 0
	valueA := game4TradeOfferValue50FD20(session, session.FirstTrader)
	second = session.SecondTrader
	session.FirstOfferTotal = valueA
	valueB := game4TradeOfferValue50FD20(session, second)
	result = uintptr(valueB)
	valueA = session.FirstOfferTotal
	session.SecondOfferTotal = valueB
	if valueB < valueA {
		delta := valueA - valueB
		owner := session.SecondTrader
		if uint8(owner.ObjClass)&4 != 0 {
			available := game4GoldGet(owner)
			if available < delta {
				delta = available
			}
			session.SecondOfferTotal += delta
			session.SecondGoldOffer.InitDataGold().Amount += delta
			result = uintptr(game4GoldSub(session.SecondTrader, delta))
		} else {
			session.SecondOfferTotal = valueA
			amount := &session.SecondGoldOffer.InitDataGold().Amount
			*amount += delta
			result = uintptr(unsafe.Pointer(amount))
		}
	} else if valueB > valueA {
		delta := valueB - valueA
		owner := session.FirstTrader
		if uint8(owner.ObjClass)&4 != 0 {
			available := game4GoldGet(owner)
			if available < delta {
				delta = available
			}
			session.FirstOfferTotal += delta
			session.FirstGoldOffer.InitDataGold().Amount += delta
			result = uintptr(game4GoldSub(session.FirstTrader, delta))
		} else {
			session.FirstOfferTotal += delta
			amount := &session.FirstGoldOffer.InitDataGold().Amount
			*amount += delta
			result = uintptr(unsafe.Pointer(amount))
		}
	}
	runtime.KeepAlive(session)
	return result
}
