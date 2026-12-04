package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type legacyTradePoolStorage struct {
	sessions, items unsafe.Pointer
	headWord        uint32
}

var legacyTradePoolState, _ = alloc.New(legacyTradePoolStorage{})

func cancelP2PTrade50F3A0(session *server.TradeSession) {
	rt := game4TradeRuntime()
	rt.world.CancelP2PTradeNative50F3A0(session, rt.p2p())
}

func releaseLegacyTradeItems(head *server.TradeItem, pool *alloc.Class, freeObject func(*server.Object) int) {
	for node := head; node != nil && pool.HasActiveObject(unsafe.Pointer(node)); {
		next := node.Next
		if node.Item != nil && freeObject != nil {
			freeObject(node.Item)
		}
		pool.FreeObjectFirst(unsafe.Pointer(node))
		node = next
	}
}

func releaseTradeOffer(head *server.TradeItem) int32 {
	if head == nil {
		return 0
	}
	world := game4TradeRuntime().world
	if !world.ReleaseTradeOfferNodesNative50F6B0(head) && unsafe.Sizeof(uintptr(0)) == 4 {
		releaseLegacyTradeItems(head, alloc.AsClass(legacyTradePoolState.items), nil)
	}
	return 0
}

func releaseTradeSession(session *server.TradeSession) {
	if session == nil {
		return
	}
	world := game4TradeRuntime().world
	if world.ReleaseTradeSessionNative510000(session) || unsafe.Sizeof(uintptr(0)) != 4 {
		return
	}
	ptr := unsafe.Pointer(session)
	sessionPool := alloc.AsClass(legacyTradePoolState.sessions)
	if !sessionPool.HasActiveObject(ptr) {
		return
	}
	itemPool := alloc.AsClass(legacyTradePoolState.items)
	releaseLegacyTradeItems(session.ShopItems, itemPool, world.Objs.FreeObject)
	for _, gold := range [...]*server.Object{session.FirstGoldOffer, session.SecondGoldOffer} {
		if gold != nil {
			world.Objs.FreeObject(gold)
		}
	}
	releaseLegacyTradeItems(session.FirstOffer, itemPool, nil)
	releaseLegacyTradeItems(session.SecondOffer, itemPool, nil)
	if next := session.Next; next != nil {
		next.Prev = session.Prev
	}
	if previous := session.Prev; previous != nil {
		previous.Next = session.Next
	}
	if legacyTradePoolState.headWord == uint32(uintptr(ptr)) {
		legacyTradePoolState.headWord = uint32(uintptr(unsafe.Pointer(session.Next)))
	}
	sessionPool.FreeObjectFirst(ptr)
}

func shopExit50F4C0(session *server.TradeSession) {
	if session == nil {
		return
	}
	world := game4TradeRuntime().world
	ptr := unsafe.Pointer(session)
	if world.CloseShopNative50F4C0(session, Nox_xxx_unitUnFreeze_4E7A60) || unsafe.Sizeof(uintptr(0)) != 4 {
		return
	}
	pool := alloc.AsClass(legacyTradePoolState.sessions)
	if !pool.HasActiveObject(ptr) {
		return
	}
	index, notified := world.NotifyShopExit50F4C0(session, Nox_xxx_unitUnFreeze_4E7A60)
	if !pool.HasActiveObject(ptr) {
		return
	}
	if notified && index >= 0 && index < 32 && noxflags.HasGame(noxflags.GameModeQuest) {
		*questShopSessionSlotPE32(index) = ptr
		return
	}
	releaseTradeSession(session)
}

func cancelPE32TradeSession(session *server.TradeSession) {
	ptr := unsafe.Pointer(session)
	if unsafe.Sizeof(uintptr(0)) != 4 || !alloc.AsClass(legacyTradePoolState.sessions).HasActiveObject(ptr) {
		return
	}
	if session.ShopMode != 0 {
		shopExit50F4C0(session)
	} else {
		cancelP2PTrade50F3A0(session)
	}
}

// questShopSessionSlotPE32 is used only when a native pointer fits the legacy slot.
func questShopSessionSlotPE32(index int) *unsafe.Pointer {
	const cachedQuestShopSessionsOffset_81AF50 = 2386364
	return memmap.PtrPtr(0x5D4594, cachedQuestShopSessionsOffset_81AF50+4*uintptr(index))
}

func ReleaseCachedQuestShopSession_510E20(playerIndex int) {
	index := int(int32(playerIndex))
	if index < 0 || index >= 32 {
		return
	}
	cleared := false
	if GetServer != nil {
		if srv := GetServer(); srv != nil {
			cleared = srv.ClearQuestShopSessionNative510E20(index)
		}
	}
	if unsafe.Sizeof(uintptr(0)) != 4 {
		return
	}
	slot := questShopSessionSlotPE32(index)
	if !cleared {
		releaseTradeSession((*server.TradeSession)(*slot))
	}
	*slot = nil
}
