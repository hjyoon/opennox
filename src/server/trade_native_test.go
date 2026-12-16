package server

import (
	"encoding/binary"
	"math"
	"reflect"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func nativeTradeTestValue[T comparable](t *testing.T, value T) *T {
	t.Helper()
	ptr, free := alloc.NewHigh(value)
	*ptr = value
	t.Cleanup(free)
	return ptr
}

func addTestNativeTradeItem(t *testing.T, s *Server, session *TradeSession, item *Object, cost uint32) *TradeItem {
	t.Helper()
	state := s.tradeNative.sessions[session]
	if state == nil {
		t.Fatal("test session is not native")
	}
	node, freeNode := alloc.NewHigh(TradeItem{})
	node.Item = item
	node.Cost = cost
	insertShopItem50EE00(&session.ShopItems, node)
	state.items[node] = nativeTradeItemAllocation{
		freeNode:   freeNode,
		freeObject: func() {},
	}
	return node
}

func TestShopRemovalNativeSendMayReleaseSession(t *testing.T) {
	srv := &Server{}
	player := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer})
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster})
	item := nativeTradeTestValue(t, Object{NetCode: 123})
	remaining := nativeTradeTestValue(t, Object{NetCode: 124})
	session := srv.NewShopSessionNative50E8F0(player, merchant)
	defer srv.ReleaseTradeSessionNative510000(session)
	node := addTestNativeTradeItem(t, srv, session, item, 20)
	other := addTestNativeTradeItem(t, srv, session, remaining, 21)
	state := srv.tradeNative.sessions[session]
	allocation := state.items[node]
	freeNode := allocation.freeNode
	nodeFreed, remainingFreed := 0, 0
	allocation.freeNode = func() { nodeFreed++; freeNode() }
	allocation.freeObject = func() { t.Fatal("session released the buyer's item") }
	state.items[node] = allocation
	allocation = state.items[other]
	allocation.freeObject = func() { remainingFreed++ }
	state.items[other] = allocation

	if !srv.DetachShopItemNative50E7A0(session, item, func(recipient, removed *Object) {
		if recipient != player || removed != item || session.ShopItems != other || other.Prev != nil || nodeFreed != 0 {
			t.Fatal("shop removal callback got the wrong owners or list state")
		}
		if !srv.ReleaseTradeSessionNative510000(session) || nodeFreed != 0 || remainingFreed != 1 {
			t.Fatal("session release took ownership of the detached node")
		}
	}) {
		t.Fatal("shop removal failed")
	}
	if nodeFreed != 1 || remainingFreed != 1 || item.NetCode != 123 || srv.IsTradeSessionNative(session) {
		t.Fatal("trade ownership after the send is inconsistent")
	}
}

func TestBuyShopItemsByTypeNative510640StopsAfterRemovalReplacesSession(t *testing.T) {
	srv := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	player := nativeTradeTestValue(t, Player{GoldVal: 100})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	unit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)})
	init := nativeTradeTestValue(t, ShopkeeperInitData{BuyMultiplier: 1})
	init.Count = 1
	init.Items[0] = ShopkeeperItemDefinition{TypeInd: 7, Count: 2}
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(init)})
	session := srv.NewShopSessionNative50E8F0(unit, merchant)
	allocation := srv.tradeNative.sessions[session]
	freeSession := allocation.freeSession
	allocation.freeSession = func() {}
	defer freeSession()
	defer srv.ReleaseTradeSessionNative510000(session)
	update.TradeSession = session
	first := nativeTradeTestValue(t, Object{TypeInd: 7, NetCode: 123, Worth: 40})
	second := nativeTradeTestValue(t, Object{TypeInd: 7, NetCode: 124, Worth: 50})
	addTestNativeTradeItem(t, srv, session, first, 40)
	addTestNativeTradeItem(t, srv, session, second, 50)
	replacement := nativeTradeTestValue(t, Object{TypeInd: 7, NetCode: 600, Worth: 30})
	var moved, removed, goldReports int
	got := srv.BuyShopItemsByTypeNative510640(unit, session, 7, 2, ShopBuyRuntime5100C0{
		PutInventory: func(recipient, item *Object) {
			if recipient != unit || item != first {
				t.Fatal("the old request bought an item from the replacement session")
			}
			moved++
		},
		SendItemRemoved: func(recipient *Player, item *Object) {
			if recipient != player || item != first || update.TradeSession != session {
				t.Fatal("unexpected removal report")
			}
			removed++
			update.TradeSession = nil
			if !srv.ReleaseTradeSessionNative510000(session) {
				t.Fatal("session teardown during removal report failed")
			}
			// Simulate immediate reuse of the address by a different session.
			*session = TradeSession{FirstTrader: unit, SecondTrader: merchant, ShopMode: 1}
			srv.tradeNative.sessions[session] = &nativeTradeSessionAllocation{
				freeSession: func() {},
				items:       make(map[*TradeItem]nativeTradeItemAllocation),
			}
			srv.tradeNative.head = session
			update.TradeSession = session
			addTestNativeTradeItem(t, srv, session, replacement, 30)
		},
		ReportGold: func(recipient *Player, owner *Object) {
			if recipient != player || owner != unit || recipient.GoldVal != 60 {
				t.Fatal("completed purchase was charged incorrectly")
			}
			goldReports++
		},
	})
	if got != 1 || moved != 1 || removed != 1 || goldReports != 1 {
		t.Fatalf("completed %d purchases with %d moved, %d removed, %d gold reports", got, moved, removed, goldReports)
	}
	if !srv.IsTradeSessionNative(session) || session.ShopItems == nil || session.ShopItems.Item != replacement {
		t.Fatal("the replacement session lost its inventory")
	}
}

func TestShopkeeperInitDataLayout50E970(t *testing.T) {
	if got := unsafe.Sizeof(ShopkeeperItemDefinition{}); got != 28 {
		t.Fatalf("shop item definition size = %d, want 28", got)
	}
	if got := unsafe.Offsetof(ShopkeeperItemDefinition{}.Count); got != 4 {
		t.Fatalf("shop item count offset = %d, want 4", got)
	}
	if got := unsafe.Offsetof(ShopkeeperItemDefinition{}.Param); got != 8 {
		t.Fatalf("shop item param offset = %d, want 8", got)
	}
	if got := unsafe.Offsetof(ShopkeeperItemDefinition{}.ModifierSlots); got != 12 {
		t.Fatalf("shop item modifier slots offset = %d, want 12", got)
	}
	if got := unsafe.Sizeof(ShopkeeperInitData{}); got != 1724 {
		t.Fatalf("shopkeeper init data size = %d, want 1724", got)
	}
	if got := unsafe.Offsetof(ShopkeeperInitData{}.Items); got != 4 {
		t.Fatalf("shopkeeper items offset = %d, want 4", got)
	}
	if got := unsafe.Offsetof(ShopkeeperInitData{}.ShopText); got != 1684 {
		t.Fatalf("shopkeeper text offset = %d, want 1684", got)
	}
	if got := unsafe.Offsetof(ShopkeeperInitData{}.BuyMultiplier); got != 1716 {
		t.Fatalf("shopkeeper buy multiplier offset = %d, want 1716", got)
	}
	if got := unsafe.Offsetof(ShopkeeperInitData{}.SellMultiplier); got != 1720 {
		t.Fatalf("shopkeeper sell multiplier offset = %d, want 1720", got)
	}
}

func TestShopObjectNameKey4E39F0(t *testing.T) {
	tests := []struct {
		objectID string
		typeID   string
		want     string
	}{
		{objectID: "MapGroup:Inn_Keeper", typeID: "Shopkeeper", want: "NPC:InnKeeper"},
		{objectID: "Inn_Keeper", typeID: "Shopkeeper", want: "NPC:InnKeeper"},
		{typeID: "Shop_keeper", want: "NPC:Shopkeeper"},
	}
	for _, tc := range tests {
		if got := shopObjectNameKey4E39F0(tc.objectID, tc.typeID); got != tc.want {
			t.Errorf("shopObjectNameKey4E39F0(%q, %q) = %q, want %q", tc.objectID, tc.typeID, got, tc.want)
		}
	}
}

func TestShopObjectNameKey4E39F0KeepsNativePointer(t *testing.T) {
	id, freeID := alloc.CStringHigh("MapGroup:Inn_Keeper")
	defer freeID()
	obj, freeObj := alloc.NewHigh(Object{})
	defer freeObj()
	obj.IDPtr = unsafe.Pointer(id)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(obj)) <= uintptr(^uint32(0)) {
		t.Fatalf("test object address = %#x, want native high address", uintptr(unsafe.Pointer(obj)))
	}
	if got := shopObjectNameKey4E39F0(obj.ID(), "ignored"); got != "NPC:InnKeeper" {
		t.Fatalf("native object name key = %q, want NPC:InnKeeper", got)
	}
}

func TestNativeShopSessionAllocation50E8F0(t *testing.T) {
	player, freePlayer := alloc.NewHigh(Object{})
	defer freePlayer()
	merchant, freeMerchant := alloc.NewHigh(Object{})
	defer freeMerchant()
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(player, merchant)
	if session.FirstTrader != player || session.SecondTrader != merchant || session.ShopMode != 1 {
		t.Fatalf("session = %+v, want native player/merchant shop session", session)
	}
	if !s.IsTradeSessionNative(session) {
		t.Fatal("native session was not tracked")
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(session)) <= uintptr(^uint32(0)) {
		t.Fatalf("session address %#x did not exercise the high native half", uintptr(unsafe.Pointer(session)))
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
	if s.IsTradeSessionNative(session) || s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("released session remained owned or was released twice")
	}
	if s.ReleaseTradeSessionNative510000(&TradeSession{}) {
		t.Fatal("legacy/untracked session was released by native allocator")
	}
}

func TestQuestShopSessionCacheLifecycle50E8F0(t *testing.T) {
	player1, freePlayer1 := alloc.NewHigh(Object{})
	defer freePlayer1()
	merchant1, freeMerchant1 := alloc.NewHigh(Object{})
	defer freeMerchant1()
	player2, freePlayer2 := alloc.NewHigh(Object{})
	defer freePlayer2()
	merchant2, freeMerchant2 := alloc.NewHigh(Object{})
	defer freeMerchant2()

	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session, reused := s.OpenShopSessionNative50E8F0(player1, merchant1, true, 7)
	if reused || session == nil {
		t.Fatalf("fresh Quest shop = %p, reused %t; want non-nil/false", session, reused)
	}
	item, freeItem := alloc.NewHigh(Object{})
	defer freeItem()
	node := addTestNativeTradeItem(t, s, session, item, 41)
	state := s.tradeNative.sessions[session]
	freeCalls := 0
	originalFree := state.freeSession
	state.freeSession = func() {
		freeCalls++
		originalFree()
	}

	if !s.CacheQuestShopSessionNative50F4C0(7, session) {
		t.Fatal("Quest shop session was not cached")
	}
	if !s.IsTradeSessionNative(session) || freeCalls != 0 {
		t.Fatalf("cached Quest shop ownership/free calls = %t/%d, want true/0", s.IsTradeSessionNative(session), freeCalls)
	}

	reopened, reused := s.OpenShopSessionNative50E8F0(player2, merchant2, true, 7)
	if !reused || reopened != session {
		t.Fatalf("reopened Quest shop = %p, reused %t; want %p/true", reopened, reused, session)
	}
	if reopened.FirstTrader != player2 || reopened.SecondTrader != merchant2 || reopened.ShopMode != 1 {
		t.Fatalf("reopened participants = (%p,%p,%d), want (%p,%p,1)", reopened.FirstTrader, reopened.SecondTrader, reopened.ShopMode, player2, merchant2)
	}
	if reopened.ShopItems != node || node.Item != item || node.Cost != 41 {
		t.Fatal("reopened Quest shop did not retain its generated inventory")
	}
	if cached := s.tradeNative.questShopSession[7]; cached != nil {
		t.Fatalf("taken Quest cache slot = %p, want nil", cached)
	}

	if !s.CacheQuestShopSessionNative50F4C0(7, reopened) {
		t.Fatal("reopened Quest shop session was not cached")
	}
	if !s.ClearQuestShopSessionNative510E20(7) {
		t.Fatal("cached Quest shop session was not cleared")
	}
	if freeCalls != 1 || s.IsTradeSessionNative(session) || s.tradeNative.questShopSession[7] != nil {
		t.Fatalf("cleared Quest shop = frees:%d owned:%t cached:%p, want 1/false/nil", freeCalls, s.IsTradeSessionNative(session), s.tradeNative.questShopSession[7])
	}
	if s.ClearQuestShopSessionNative510E20(7) {
		t.Fatal("empty Quest shop cache slot was cleared twice")
	}
}

func TestQuestShopSessionCacheRejectsInvalidAndClearsOnRelease50F4C0(t *testing.T) {
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(nil, nil)
	if s.CacheQuestShopSessionNative50F4C0(-1, session) ||
		s.CacheQuestShopSessionNative50F4C0(questShopSessionSlots50E8F0, session) ||
		s.CacheQuestShopSessionNative50F4C0(0, &TradeSession{}) {
		t.Fatal("Quest shop cache accepted an invalid index or unowned session")
	}
	if !s.CacheQuestShopSessionNative50F4C0(3, session) {
		t.Fatal("valid Quest shop session was not cached")
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("cached Quest shop session was not released")
	}
	if s.tradeNative.questShopSession[3] != nil || s.ClearQuestShopSessionNative510E20(3) {
		t.Fatal("release left a dangling Quest shop cache entry")
	}
}

func TestNativeTradeSessionAllocation50E870LinksGoldAndReleases(t *testing.T) {
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	var allocated []*Object
	var released []*Object
	newGold := func() (*Object, func()) {
		obj, free := alloc.NewHigh(Object{})
		allocated = append(allocated, obj)
		return obj, func() {
			released = append(released, obj)
			free()
		}
	}

	first := s.newTradeSessionNative50E870(newGold)
	second := s.newTradeSessionNative50E870(newGold)
	third := s.newTradeSessionNative50E870(newGold)
	if len(allocated) != 6 {
		t.Fatalf("Gold allocations = %d, want 6", len(allocated))
	}
	if first.FirstGoldOffer != allocated[0] || first.SecondGoldOffer != allocated[1] ||
		second.FirstGoldOffer != allocated[2] || second.SecondGoldOffer != allocated[3] ||
		third.FirstGoldOffer != allocated[4] || third.SecondGoldOffer != allocated[5] {
		t.Fatal("session Gold objects do not preserve the original allocation order")
	}
	if s.tradeNative.head != third || third.Next != second || third.Prev != nil ||
		second.Next != first || second.Prev != third ||
		first.Next != nil || first.Prev != second {
		t.Fatalf("native session list = head %p; third (%p,%p), second (%p,%p), first (%p,%p)",
			s.tradeNative.head, third.Next, third.Prev, second.Next, second.Prev, first.Next, first.Prev)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		for _, ptr := range []unsafe.Pointer{
			unsafe.Pointer(first), unsafe.Pointer(second), unsafe.Pointer(third),
			unsafe.Pointer(first.FirstGoldOffer), unsafe.Pointer(first.SecondGoldOffer),
		} {
			if uintptr(ptr) <= uintptr(^uint32(0)) {
				t.Fatalf("native allocation address %#x did not exercise the high half", uintptr(ptr))
			}
		}
	}

	if !s.ReleaseTradeSessionNative510000(second) {
		t.Fatal("middle session was not released")
	}
	if s.tradeNative.head != third || third.Next != first || first.Prev != third {
		t.Fatalf("middle unlink left head/links = %p/(%p,%p)", s.tradeNative.head, third.Next, first.Prev)
	}
	if !reflect.DeepEqual(released, allocated[2:4]) {
		t.Fatalf("middle release order = %p, want %p", released, allocated[2:4])
	}
	if !s.ReleaseTradeSessionNative510000(third) || s.tradeNative.head != first || first.Prev != nil {
		t.Fatalf("head unlink left head/previous = %p/%p", s.tradeNative.head, first.Prev)
	}
	if !s.ReleaseTradeSessionNative510000(first) || s.tradeNative.head != nil || len(s.tradeNative.sessions) != 0 {
		t.Fatalf("final unlink left head/sessions = %p/%d", s.tradeNative.head, len(s.tradeNative.sessions))
	}
	if want := []*Object{allocated[2], allocated[3], allocated[4], allocated[5], allocated[0], allocated[1]}; !reflect.DeepEqual(released, want) {
		t.Fatalf("Gold release order = %p, want %p", released, want)
	}
}

func TestNativeShopLifecycle50E2A0ResetAndFree(t *testing.T) {
	player, freePlayer := alloc.NewHigh(Object{})
	defer freePlayer()
	merchant, freeMerchant := alloc.NewHigh(Object{})
	defer freeMerchant()

	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	if !s.TradeInit50E2A0() || s.tradeNative.sessions == nil {
		t.Fatal("native trade registry was not initialized")
	}
	session := s.NewShopSessionNative50E8F0(player, merchant)
	state := s.tradeNative.sessions[session]
	if state == nil {
		t.Fatal("native trade session was not registered")
	}

	var events []string
	originalFreeSession := state.freeSession
	state.freeSession = func() {
		events = append(events, "session")
		originalFreeSession()
	}
	node, freeNode := alloc.NewHigh(TradeItem{})
	state.items[node] = nativeTradeItemAllocation{
		freeObject: func() { events = append(events, "object") },
		freeNode: func() {
			events = append(events, "node")
			freeNode()
		},
	}

	s.TradeReset50E360()
	if want := []string{"object", "node", "session"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("reset cleanup events = %v, want %v", events, want)
	}
	if s.tradeNative.sessions == nil || len(s.tradeNative.sessions) != 0 {
		t.Fatalf("reset registry = %#v, want initialized and empty", s.tradeNative.sessions)
	}
	if s.IsTradeSessionNative(session) {
		t.Fatal("reset session remained registered")
	}

	next := s.NewShopSessionNative50E8F0(player, merchant)
	if !s.IsTradeSessionNative(next) {
		t.Fatal("reset registry did not accept a new session")
	}
	s.TradeFree50E300()
	if s.tradeNative.sessions != nil || s.IsTradeSessionNative(next) {
		t.Fatalf("free registry = %#v, want nil", s.tradeNative.sessions)
	}
	// Shutdown and a later new-session initialization are both idempotent.
	s.TradeFree50E300()
	if !s.TradeInit50E2A0() || s.tradeNative.sessions == nil || len(s.tradeNative.sessions) != 0 {
		t.Fatal("trade registry did not reinitialize after shutdown")
	}
}

func TestInsertShopItem50EE00OriginalOrder(t *testing.T) {
	items := []*TradeItem{
		{Cost: 20},
		{Cost: 10},
		{Cost: 20},
		{Cost: 15},
	}
	var head *TradeItem
	for _, item := range items {
		insertShopItem50EE00(&head, item)
	}
	want := []*TradeItem{items[1], items[3], items[2], items[0]}
	var prev *TradeItem
	for i, item := range want {
		if head != item {
			t.Fatalf("item[%d] = %p cost=%d, want %p cost=%d", i, head, head.Cost, item, item.Cost)
		}
		if head.Prev != prev {
			t.Fatalf("item[%d] previous = %p, want %p", i, head.Prev, prev)
		}
		prev = head
		head = head.Next
	}
	if head != nil {
		t.Fatalf("list has unexpected tail %p", head)
	}
}

func TestShopItemSortKey50EEC0Categories(t *testing.T) {
	tests := []struct {
		name     string
		class    object.Class
		subclass object.SubClass
		category uint32
	}{
		{name: "weapon", class: object.ClassWeapon, category: 0xff},
		{name: "wand", class: object.ClassWand, category: 0xff},
		{name: "armor", class: object.ClassArmor, category: 0xfe},
		{name: "field guide", class: object.ClassInfoBook, subclass: object.SubClass(object.BookFieldGuide), category: 0xfd},
		{name: "spell book", class: object.ClassInfoBook, subclass: object.SubClass(object.BookSpell), category: 0xfc},
		{name: "ability book", class: object.ClassInfoBook, subclass: object.SubClass(object.BookAbility), category: 0xfb},
		{name: "potion", class: object.ClassFood, subclass: object.SubClass(object.FoodPotion), category: 0xfa},
		{name: "food", class: object.ClassFood, category: 0xf9},
		{name: "default", class: object.ClassMonster, category: 0xf8},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			item := &Object{ObjClass: tc.class, ObjSubClass: tc.subclass}
			if got, want := shopItemSortKey50EEC0(item, 7), tc.category<<24|7; got != want {
				t.Fatalf("sort key = %#x, want %#x", got, want)
			}
		})
	}
	if got, want := shopItemSortKey50EEC0(&Object{ObjClass: object.ClassMonster}, 0x01000000), uint32(0xf9000000); got != want {
		t.Fatalf("wide-cost OR key = %#x, want %#x", got, want)
	}
}

func TestShopItemBuyCost50E3D0(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.BuyMultiplier = 1.5
	merchant := &Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)}
	player := &Object{ObjClass: object.ClassPlayer}
	session := &TradeSession{FirstTrader: player, SecondTrader: merchant, ShopMode: 1}
	health := &HealthData{Cur: 1, Max: 2}
	item := &Object{Worth: 101, HealthData: health}
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	if got, ok := s.shopItemBuyCost50E3D0(session, item); !ok || got != 75 {
		t.Fatalf("simple health-adjusted cost = %d, %t, want 75, true", got, ok)
	}
	health.Cur = health.Max
	if got, ok := s.shopItemBuyCost50E3D0(session, item); !ok || got != 151 {
		t.Fatalf("full cost with truncation = %d, %t, want 151, true", got, ok)
	}
	idata.BuyMultiplier = 0
	if got, ok := s.shopItemBuyCost50E3D0(session, item); !ok || got != 1 {
		t.Fatalf("minimum cost = %d, %t, want 1, true", got, ok)
	}
	modifier := &ModifierEff{index: 7, PriceBonus: 20}
	attrs := &ModifierInitData{Modifiers: [4]*ModifierEff{modifier}}
	item.ObjClass = object.ClassWeapon
	item.InitData = unsafe.Pointer(attrs)
	item.Worth = 101
	idata.BuyMultiplier = 1
	if got, ok := s.shopItemBuyCost50E3D0(session, item); !ok || got != 121 {
		t.Fatalf("modified weapon cost = %d, %t, want 121, true", got, ok)
	}
	item.ObjClass = object.ClassFood
	item.InitData = nil
	item.Worth = 0x01000000
	if got, ok := s.shopItemBuyCost50E3D0(session, item); !ok || got != 0x01000000 {
		t.Fatalf("wide sort-key cost = %#x, %t, want 0x01000000, true", got, ok)
	}
	idata.BuyMultiplier = float32(math.NaN())
	if got, ok := s.shopItemBuyCost50E3D0(session, item); !ok || got != 1 {
		t.Fatalf("NaN cost = %d, %t, want original minimum 1", got, ok)
	}
}

func TestShopkeeperModifierIDEncoding50E970(t *testing.T) {
	for _, id := range []int{0, 1, 127, 254} {
		slot, ok := EncodeShopkeeperModifierID(id)
		if !ok {
			t.Fatalf("modifier ID %d was rejected", id)
		}
		got, present, valid := DecodeShopkeeperModifierID(slot)
		if !valid || !present || got != id {
			t.Fatalf("modifier ID %d round trip = %d/%t/%t through %#x", id, got, present, valid, slot)
		}
	}
	if _, ok := EncodeShopkeeperModifierID(-1); ok {
		t.Fatal("negative modifier ID was accepted")
	}
	if _, ok := EncodeShopkeeperModifierID(255); ok {
		t.Fatal("no-modifier sentinel was accepted")
	}
	if id, present, valid := DecodeShopkeeperModifierID(0); id != 0 || present || !valid {
		t.Fatalf("empty modifier token = %d/%t/%t", id, present, valid)
	}
	if _, _, valid := DecodeShopkeeperModifierID(0x100); valid {
		t.Fatal("out-of-range modifier token was accepted")
	}
}

func TestShopDefinitionMatchesItem5103F0(t *testing.T) {
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	s.Types.byInd = make([]*ObjectType, 6)
	s.Types.byInd[5] = &ObjectType{ind: 5, id: "Wasp"}

	slot0, ok := EncodeShopkeeperModifierID(0)
	if !ok {
		t.Fatal("modifier ID zero was not encodable")
	}
	slot7, ok := EncodeShopkeeperModifierID(7)
	if !ok {
		t.Fatal("modifier ID seven was not encodable")
	}
	attrs := &ModifierInitData{Modifiers: [4]*ModifierEff{
		{index: 0},
		nil,
		{index: 7},
		nil,
	}}
	weapon := &Object{TypeInd: 11, ObjClass: object.ClassWeapon, InitData: unsafe.Pointer(attrs)}
	weaponDef := ShopkeeperItemDefinition{TypeInd: 11, ModifierSlots: [4]uint32{slot0, 0, slot7, 0}}
	if !s.ShopDefinitionMatchesItemNative5103F0(weapon, &weaponDef) {
		t.Fatal("matching modifier-bearing weapon definition was rejected")
	}
	weaponDef.ModifierSlots[2] = slot0
	if s.ShopDefinitionMatchesItemNative5103F0(weapon, &weaponDef) {
		t.Fatal("mismatched modifier-bearing weapon definition was accepted")
	}

	spellData := &SpellRewardUseData{Spell: 9}
	spellBook := &Object{
		TypeInd:     12,
		ObjClass:    object.ClassInfoBook,
		ObjSubClass: object.SubClass(object.BookSpell),
		UseData:     UseDataPtr{Ptr: unsafe.Pointer(spellData)},
	}
	if !s.ShopDefinitionMatchesItemNative5103F0(spellBook, &ShopkeeperItemDefinition{TypeInd: 12, Param: 9}) ||
		s.ShopDefinitionMatchesItemNative5103F0(spellBook, &ShopkeeperItemDefinition{TypeInd: 12, Param: 8}) {
		t.Fatal("spell reward parameter matching is not exact")
	}

	abilityData := &AbilityRewardUseData{Ability: 4}
	abilityBook := &Object{
		TypeInd:     13,
		ObjClass:    object.ClassInfoBook,
		ObjSubClass: object.SubClass(object.BookAbility),
		UseData:     UseDataPtr{Ptr: unsafe.Pointer(abilityData)},
	}
	if !s.ShopDefinitionMatchesItemNative5103F0(abilityBook, &ShopkeeperItemDefinition{TypeInd: 13, Param: 4}) ||
		s.ShopDefinitionMatchesItemNative5103F0(abilityBook, &ShopkeeperItemDefinition{TypeInd: 13, Param: 3}) {
		t.Fatal("ability reward parameter matching is not exact")
	}

	guideData := &FieldGuideUseData{}
	guideData.SetCreature("Wasp")
	fieldGuide := &Object{
		TypeInd:     14,
		ObjClass:    object.ClassInfoBook,
		ObjSubClass: object.SubClass(object.BookFieldGuide),
		UseData:     UseDataPtr{Ptr: unsafe.Pointer(guideData)},
	}
	if !s.ShopDefinitionMatchesItemNative5103F0(fieldGuide, &ShopkeeperItemDefinition{TypeInd: 14, Param: 5}) ||
		s.ShopDefinitionMatchesItemNative5103F0(fieldGuide, &ShopkeeperItemDefinition{TypeInd: 14, Param: 4}) {
		t.Fatal("field guide creature matching is not exact")
	}
}

func TestBuildShopStartPacket50F0F0(t *testing.T) {
	packet := BuildShopStartPacket50F0F0(0x1234, "상점 Merchant", []byte("ShopGreeting\x00ignored"))
	if len(packet) != ShopStartPacketSize50F0F0 || packet[0] != byte(netmsg.MSG_TRADE) || packet[1] != 0x0d {
		t.Fatalf("header = % x", packet[:4])
	}
	if got := binary.LittleEndian.Uint16(packet[2:4]); got != 0x1234 {
		t.Fatalf("type = %#x, want 0x1234", got)
	}
	wantName := utf16.Encode([]rune("상점 Merchant"))
	for i, want := range wantName {
		if got := binary.LittleEndian.Uint16(packet[4+2*i : 6+2*i]); got != want {
			t.Fatalf("name[%d] = %#x, want %#x", i, got, want)
		}
	}
	if packet[52] != 0 || packet[53] != 0 {
		t.Fatalf("name terminator = % x", packet[52:54])
	}
	if got := string(packet[54 : 54+len("ShopGreeting")]); got != "ShopGreeting" {
		t.Fatalf("shop text = %q", got)
	}
	for i, ch := range packet[54+len("ShopGreeting"):] {
		if ch != 0 {
			t.Fatalf("shop text tail[%d] = %#x, want zero", i, ch)
		}
	}
}

func TestBuildShopStartPacketBounds50F0F0(t *testing.T) {
	packet := BuildShopStartPacket50F0F0(7, "123456789012345678901234EXTRA", []byte("1234567890123456789012345678901EXTRA"))
	name := make([]uint16, 24)
	for i := range name {
		name[i] = binary.LittleEndian.Uint16(packet[4+2*i : 6+2*i])
	}
	if got := string(utf16.Decode(name)); got != "123456789012345678901234" {
		t.Fatalf("bounded name = %q", got)
	}
	if got := string(packet[54:85]); got != "1234567890123456789012345678901" || packet[85] != 0 {
		t.Fatalf("bounded shop text = %q tail=%#x", got, packet[85])
	}
}

func TestBuildShopItemPacket50F2B0(t *testing.T) {
	health := &HealthData{Cur: 0x1122, Baseline: 0x3344}
	item := &Object{TypeInd: 0x5566, NetCode: 0x778899aa, HealthData: health}
	packet := BuildShopItemPacket50F2B0(item, 0xaabbccdd)
	if len(packet) != ShopItemPacketSize50F2B0 || packet[0] != byte(netmsg.MSG_TRADE) || packet[1] != 0x08 {
		t.Fatalf("header = % x", packet[:2])
	}
	if got := binary.LittleEndian.Uint16(packet[2:4]); got != item.TypeInd {
		t.Fatalf("type = %#x, want %#x", got, item.TypeInd)
	}
	if got := binary.LittleEndian.Uint16(packet[4:6]); got != uint16(item.NetCode) {
		t.Fatalf("net code = %#x, want %#x", got, uint16(item.NetCode))
	}
	if got := binary.LittleEndian.Uint32(packet[6:10]); got != 0xaabbccdd {
		t.Fatalf("cost = %#x, want 0xaabbccdd", got)
	}
	if got := binary.LittleEndian.Uint32(packet[10:14]); got != 0x1122 {
		t.Fatalf("zero-extended current health = %#x, want 0x1122", got)
	}
	if got := packet[14:18]; got[0] != 0xff || got[1] != 0xff || got[2] != 0xff || got[3] != 0xff {
		t.Fatalf("plain modifiers = % x, want ff ff ff ff", got)
	}
}

func TestBuildShopItemPacketModifierIDs50F2B0(t *testing.T) {
	attrs, freeAttrs := alloc.NewHigh(ModifierInitData{})
	defer freeAttrs()
	mods, freeMods := alloc.MakeHigh([]ModifierEff{}, 4)
	defer freeMods()
	for i, id := range [4]uint32{1, 17, 128, 255} {
		mods[i].index = id
	}
	for i := range mods {
		attrs.Modifiers[i] = &mods[i]
	}
	item := &Object{
		ObjClass: object.ClassWeapon,
		InitData: unsafe.Pointer(attrs),
	}
	packet := BuildShopItemPacket50F2B0(item, 1)
	want := [4]byte{1, 17, 128, 255}
	if got := [4]byte(packet[14:18]); got != want {
		t.Fatalf("modifier IDs = %v, want %v", got, want)
	}
}

func TestSendShopItemsNative50F280StopsAfterSessionReplacement(t *testing.T) {
	recipient := &Object{
		ObjClass:   object.ClassPlayer,
		UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{PlayerInd: 3}}),
	}
	second := &TradeItem{Item: &Object{TypeInd: 2}}
	first := &TradeItem{Item: &Object{TypeInd: 1}, Next: second}
	session := &TradeSession{ShopItems: first}
	s := &Server{}
	s.tradeNative.init()
	s.tradeNative.sessions[session] = &nativeTradeSessionAllocation{}

	calls := 0
	s.NetSendPacketXxx = func(index int, packet []byte, _ *Object, _, _ int) int {
		calls++
		if index != 3 || calls != 1 || binary.LittleEndian.Uint16(packet[2:4]) != 1 {
			t.Fatalf("unexpected stock send %d to %d: %x", calls, index, packet)
		}
		s.tradeNative.sessions[session] = &nativeTradeSessionAllocation{}
		return 27
	}
	if got := s.SendShopItemsNative50F280(recipient, session); got != 27 || calls != 1 {
		t.Fatalf("stock send result %d, calls %d", got, calls)
	}
}

func TestBuyShopItemNative5100C0TransfersOwnershipAndGold(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.Count = 1
	idata.Items[0] = ShopkeeperItemDefinition{TypeInd: 7, Count: 2}
	idata.BuyMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{GoldVal: 100, ProtPlayerGold: 0xfedcba98})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)})
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	update.TradeSession = session
	item := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 7, NetCode: 0x1234, Worth: 40})
	other := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 7, NetCode: 0x1235, Worth: 40})
	targetNode := addTestNativeTradeItem(t, s, session, item, 40)
	otherNode := addTestNativeTradeItem(t, s, session, other, 40)

	events := make([]string, 0, 5)
	got := s.BuyShopItemNative5100C0(playerUnit, session, 0x1234, ShopBuyRuntime5100C0{
		PutInventory: func(gotPlayer, gotItem *Object) {
			events = append(events, "put")
			if gotPlayer != playerUnit || gotItem != item {
				t.Fatalf("inventory = %p/%p, want %p/%p", gotPlayer, gotItem, playerUnit, item)
			}
			gotPlayer.InvFirstItem = gotItem
			gotItem.InvHolder = gotPlayer
		},
		CallPickup: func(*Object, *Object) {
			t.Fatal("food purchase called its Pickup callback")
		},
		PlayPickupSound: func(gotPlayer *Object) {
			events = append(events, "sound")
			if gotPlayer != playerUnit {
				t.Fatalf("sound player = %p, want %p", gotPlayer, playerUnit)
			}
		},
		SendItemRemoved: func(gotPlayer *Player, gotItem *Object) {
			events = append(events, "removed")
			if gotPlayer != player || gotItem != item || player.GoldVal != 100 || idata.Items[0].Count != 1 {
				t.Fatalf("remove state = player %p item %p gold %d definition count %d", gotPlayer, gotItem, player.GoldVal, idata.Items[0].Count)
			}
		},
		ProtectGold: func(token uint32, delta int32) {
			events = append(events, "protect")
			if token != 0xfedcba98 || delta != -40 || player.GoldVal != 60 {
				t.Fatalf("protection = token %#x delta %d gold %d", token, delta, player.GoldVal)
			}
		},
		ReportGold: func(gotPlayer *Player, gotUnit *Object) {
			events = append(events, "gold")
			if gotPlayer != player || gotUnit != playerUnit || player.GoldVal != 60 {
				t.Fatalf("gold report = %p/%p gold %d", gotPlayer, gotUnit, player.GoldVal)
			}
		},
	})
	if got != ShopBuyComplete5100C0 {
		t.Fatalf("result = %d, want complete", got)
	}
	if want := []string{"put", "sound", "removed", "protect", "gold"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if session.ShopItems != otherNode || otherNode.Prev != nil || playerUnit.InvFirstItem != item || item.InvHolder != playerUnit {
		t.Fatalf("post-purchase ownership/list = head %p prev %p inventory %p holder %p", session.ShopItems, otherNode.Prev, playerUnit.InvFirstItem, item.InvHolder)
	}
	if _, ok := s.tradeNative.sessions[session].items[targetNode]; ok {
		t.Fatal("purchased node remained owned by the shop session")
	}
	if _, ok := s.tradeNative.sessions[session].items[otherNode]; !ok {
		t.Fatal("remaining node lost shop-session ownership")
	}
	if idata.Count != 1 || idata.Items[0].Count != 1 || player.GoldVal != 60 {
		t.Fatalf("post-purchase definition/gold = %d/%d/%d, want 1/1/60", idata.Count, idata.Items[0].Count, player.GoldVal)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && (uintptr(unsafe.Pointer(session)) <= uintptr(^uint32(0)) || uintptr(unsafe.Pointer(targetNode)) <= uintptr(^uint32(0))) {
		t.Fatalf("native trade pointers did not exercise the high half")
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("remaining native session was not released")
	}
}

func TestBuyShopItemNative5100C0RejectsMissingGold(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.Count = 1
	idata.Items[0] = ShopkeeperItemDefinition{TypeInd: 7, Count: 1}
	idata.BuyMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{GoldVal: 3})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)})
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	item := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 7, NetCode: 0x1234, Worth: 40})
	node := addTestNativeTradeItem(t, s, session, item, 40)
	missingCalls := 0
	got := s.BuyShopItemNative5100C0(playerUnit, session, 0x1234, ShopBuyRuntime5100C0{
		ReportMissingGold: func(gotPlayer *Player, amount uint16) int {
			missingCalls++
			if gotPlayer != player || amount != 37 {
				t.Fatalf("missing gold = %p/%d, want %p/37", gotPlayer, amount, player)
			}
			return 1
		},
		PutInventory: func(*Object, *Object) { t.Fatal("rejected purchase moved inventory") },
	})
	if got != ShopBuyMissingGold5100C0 || missingCalls != 1 || player.GoldVal != 3 || session.ShopItems != node || idata.Items[0].Count != 1 {
		t.Fatalf("rejected purchase = result %d calls %d gold %d head %p count %d", got, missingCalls, player.GoldVal, session.ShopItems, idata.Items[0].Count)
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestBuyShopItemNative5100C0EnforcesFoodLimit(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.Count = 1
	idata.Items[0] = ShopkeeperItemDefinition{TypeInd: 7, Count: 1}
	idata.BuyMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{GoldVal: 100})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)})
	for i := 0; i < 3; i++ {
		playerUnit.InvFirstItem = nativeTradeTestValue(t, Object{TypeInd: 7, InvNextItem: playerUnit.InvFirstItem})
	}
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	item := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 7, NetCode: 0x1234, Worth: 40})
	node := addTestNativeTradeItem(t, s, session, item, 40)
	maxCalls := 0
	got := s.BuyShopItemNative5100C0(playerUnit, session, 0x1234, ShopBuyRuntime5100C0{
		ReportMaxSameItem: func(gotPlayer *Object) bool {
			maxCalls++
			if gotPlayer != playerUnit {
				t.Fatalf("max-item player = %p, want %p", gotPlayer, playerUnit)
			}
			return true
		},
		PutInventory: func(*Object, *Object) { t.Fatal("limited purchase moved inventory") },
	})
	if got != ShopBuyMaxSameItem5100C0 || maxCalls != 1 || player.GoldVal != 100 || session.ShopItems != node {
		t.Fatalf("limited purchase = result %d calls %d gold %d head %p", got, maxCalls, player.GoldVal, session.ShopItems)
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestBuyShopItemsByTypeNative510640UsesStartingGoldAndNativePointers(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.Count = 2
	idata.Items[0] = ShopkeeperItemDefinition{TypeInd: 7, Count: 2}
	idata.Items[1] = ShopkeeperItemDefinition{TypeInd: 8, Count: 1}
	idata.BuyMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{GoldVal: 50, ProtPlayerGold: 0xfedcba98})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)})
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	update.TradeSession = session
	first := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 7, NetCode: 0x1234, Worth: 40})
	other := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 8, NetCode: 0x1235, Worth: 40})
	second := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 7, NetCode: 0x1236, Worth: 40})
	firstNode := addTestNativeTradeItem(t, s, session, first, 40)
	otherNode := addTestNativeTradeItem(t, s, session, other, 40)
	secondNode := addTestNativeTradeItem(t, s, session, second, 40)

	var moved []*Object
	var removed []*Object
	var reportedGold []uint32
	protectCalls := 0
	runtime := ShopBuyRuntime5100C0{
		PutInventory: func(gotPlayer, gotItem *Object) {
			if gotPlayer != playerUnit {
				t.Fatalf("inventory player = %p, want %p", gotPlayer, playerUnit)
			}
			moved = append(moved, gotItem)
			gotItem.InvNextItem = gotPlayer.InvFirstItem
			gotPlayer.InvFirstItem = gotItem
			gotItem.InvHolder = gotPlayer
		},
		CallPickup: func(*Object, *Object) {
			t.Fatal("nil Pickup pointer dispatched through CallPickup")
		},
		SendItemRemoved: func(gotPlayer *Player, gotItem *Object) {
			if gotPlayer != player {
				t.Fatalf("removed player = %p, want %p", gotPlayer, player)
			}
			removed = append(removed, gotItem)
		},
		ProtectGold: func(token uint32, delta int32) {
			protectCalls++
			if token != 0xfedcba98 || delta != -40 {
				t.Fatalf("gold protection = %#x/%d, want %#x/-40", token, delta, uint32(0xfedcba98))
			}
		},
		ReportGold: func(gotPlayer *Player, gotUnit *Object) {
			if gotPlayer != player || gotUnit != playerUnit {
				t.Fatalf("gold report = %p/%p, want %p/%p", gotPlayer, gotUnit, player, playerUnit)
			}
			reportedGold = append(reportedGold, gotPlayer.GoldVal)
		},
		ReportMissingGold: func(*Player, uint16) int {
			t.Fatal("bulk buy compared a later item with the depleted live balance")
			return 0
		},
	}
	if got, word := s.BuyShopItemsByType510640(playerUnit, session, 7, 3, runtime); got != 2 || word != 0 {
		t.Fatalf("purchased = %d, native return = %#x, want 2/0", got, word)
	}
	if want := []*Object{second, first}; !reflect.DeepEqual(moved, want) {
		t.Fatalf("moved = %p, want %p", moved, want)
	}
	if want := []*Object{second, first}; !reflect.DeepEqual(removed, want) {
		t.Fatalf("removed = %p, want %p", removed, want)
	}
	if want := []uint32{10, 0}; !reflect.DeepEqual(reportedGold, want) {
		t.Fatalf("reported gold = %v, want %v", reportedGold, want)
	}
	if protectCalls != 2 || player.GoldVal != 0 {
		t.Fatalf("gold state = calls %d gold %d, want 2/0", protectCalls, player.GoldVal)
	}
	if session.ShopItems != otherNode || otherNode.Prev != nil || otherNode.Next != nil {
		t.Fatalf("remaining shop list = head %p prev %p next %p, want only %p", session.ShopItems, otherNode.Prev, otherNode.Next, otherNode)
	}
	if playerUnit.InvFirstItem != first || first.InvNextItem != second || second.InvHolder != playerUnit {
		t.Fatalf("inventory chain = head %p next %p second holder %p", playerUnit.InvFirstItem, first.InvNextItem, second.InvHolder)
	}
	state := s.tradeNative.sessions[session]
	if _, ok := state.items[firstNode]; ok {
		t.Fatal("first purchased node remained session-owned")
	}
	if _, ok := state.items[secondNode]; ok {
		t.Fatal("second purchased node remained session-owned")
	}
	if _, ok := state.items[otherNode]; !ok {
		t.Fatal("unrelated shop node lost ownership")
	}
	if idata.Count != 1 || idata.Items[0].TypeInd != 8 || idata.Items[0].Count != 1 {
		t.Fatalf("shop definition = count %d first %#v", idata.Count, idata.Items[0])
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && (uintptr(unsafe.Pointer(session)) <= uintptr(^uint32(0)) || uintptr(unsafe.Pointer(firstNode)) <= uintptr(^uint32(0)) || uintptr(unsafe.Pointer(secondNode)) <= uintptr(^uint32(0))) {
		t.Fatal("bulk-buy pointers did not exercise the high native half")
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestBuyShopItemsByTypeNative510640ClonesQuestAnkhAndStopsAtLimit(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.Count = 1
	idata.Items[0] = ShopkeeperItemDefinition{TypeInd: 7, Count: 3}
	idata.BuyMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{GoldVal: 100, ProtPlayerGold: 0x12345678})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player, ExtraLives: 2})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)})
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	update.TradeSession = session
	original := nativeTradeTestValue(t, Object{ObjClass: object.ClassPickup, TypeInd: 7, NetCode: 0x2222, Worth: 10})
	node := addTestNativeTradeItem(t, s, session, original, 10)
	clone := nativeTradeTestValue(t, Object{ObjClass: object.ClassPickup, TypeInd: 7, NetCode: 0x3333, Worth: 10})
	clone.Pickup.Ptr = unsafe.Pointer(clone)

	events := make([]string, 0, 5)
	clones := 0
	runtime := ShopBuyRuntime5100C0{
		QuestMode:          true,
		MaxExtraLives:      3.5,
		ForceOfNatureLimit: 1,
		QuestPersistent: func(item *Object) bool {
			return item == original
		},
		ClonePersistent: func(item *Object) *Object {
			clones++
			if item != original {
				t.Fatalf("clone source = %p, want %p", item, original)
			}
			return clone
		},
		ItemIsAnkhTradable: func(item *Object) bool {
			return item == original
		},
		PutInventory: func(*Object, *Object) {
			t.Fatal("Ankh clone with Pickup callback used direct inventory insertion")
		},
		CallPickup: func(gotPlayer, item *Object) {
			events = append(events, "pickup")
			if gotPlayer != playerUnit || item != clone {
				t.Fatalf("pickup = %p/%p, want %p/%p", gotPlayer, item, playerUnit, clone)
			}
			update.ExtraLives++
		},
		SendItemRemoved: func(*Player, *Object) {
			t.Fatal("Quest-persistent source was removed from the shop")
		},
		ProtectGold: func(token uint32, delta int32) {
			events = append(events, "protect")
			if token != 0x12345678 || delta != -10 {
				t.Fatalf("protect = %#x/%d", token, delta)
			}
		},
		ReportGold: func(gotPlayer *Player, gotUnit *Object) {
			events = append(events, "gold")
			if gotPlayer != player || gotUnit != playerUnit || gotPlayer.GoldVal != 90 {
				t.Fatalf("gold report = %p/%p/%d", gotPlayer, gotUnit, gotPlayer.GoldVal)
			}
		},
		ReportMaxTradableAnkh: func(gotPlayer *Object) {
			events = append(events, "max-ankh")
			if gotPlayer != playerUnit {
				t.Fatalf("max-Ankh player = %p, want %p", gotPlayer, playerUnit)
			}
		},
		PlayRejectSound: func(gotPlayer *Object) uintptr {
			events = append(events, "reject")
			if gotPlayer != playerUnit {
				t.Fatalf("reject player = %p, want %p", gotPlayer, playerUnit)
			}
			return 7
		},
	}
	if got, word := s.BuyShopItemsByType510640(playerUnit, session, 7, 2, runtime); got != 1 || word != 7 {
		t.Fatalf("purchased = %d, native return = %#x, want 1/7", got, word)
	}
	if want := []string{"pickup", "protect", "gold", "max-ankh", "reject"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if clones != 1 || update.ExtraLives != 3 || player.GoldVal != 90 {
		t.Fatalf("Quest state = clones %d lives %d gold %d, want 1/3/90", clones, update.ExtraLives, player.GoldVal)
	}
	if session.ShopItems != node || node.Item != original || idata.Items[0].Count != 2 {
		t.Fatalf("persistent shop state = head %p item %p definition count %d", session.ShopItems, node.Item, idata.Items[0].Count)
	}
	if _, ok := s.tradeNative.sessions[session].items[node]; !ok {
		t.Fatal("Quest-persistent node lost session ownership")
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && (uintptr(unsafe.Pointer(node)) <= uintptr(^uint32(0)) || uintptr(unsafe.Pointer(clone)) <= uintptr(^uint32(0))) {
		t.Fatal("Quest bulk-buy pointers did not exercise the high native half")
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestShopBuyLimitViolation5100C0EnforcesQuestForceOfNatureLimit(t *testing.T) {
	item := &Object{
		ObjClass:    object.ClassWand,
		ObjSubClass: object.SubClass(object.WeaponStaffForceOfNature),
		TypeInd:     9,
	}
	playerUnit := &Object{InvFirstItem: &Object{TypeInd: 9}}
	maxCalls := 0
	rejectCalls := 0
	result, word := shopBuyLimitViolation5100C0(playerUnit, item, &PlayerUpdateData{}, ShopBuyRuntime5100C0{
		QuestMode:          true,
		ForceOfNatureLimit: 1.5,
		ReportMaxForceOfNature: func(got *Object) {
			maxCalls++
			if got != playerUnit {
				t.Fatalf("max-item player = %p, want %p", got, playerUnit)
			}
		},
		PlayRejectSound: func(got *Object) uintptr {
			rejectCalls++
			if got != playerUnit {
				t.Fatalf("reject player = %p, want %p", got, playerUnit)
			}
			return 11
		},
	})
	if word != 11 || result != ShopBuyMaxSameItem5100C0 || maxCalls != 1 || rejectCalls != 1 {
		t.Fatalf("limit = word %#x result %d max %d reject %d", word, result, maxCalls, rejectCalls)
	}
}

func TestShopInventoryItemCost50E3D0SellAndRepair(t *testing.T) {
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	idata, freeShop := alloc.NewHigh(ShopkeeperInitData{})
	defer freeShop()
	idata.BuyMultiplier = 2
	idata.SellMultiplier = 0.5
	merchant := &Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)}
	session := &TradeSession{FirstTrader: &Object{ObjClass: object.ClassPlayer}, SecondTrader: merchant, ShopMode: 1}
	attrs, freeAttrs := alloc.NewHigh(ModifierInitData{})
	defer freeAttrs()
	modifier := nativeTradeTestValue(t, ModifierEff{PriceBonus: 20})
	attrs.Modifiers[0] = modifier
	health := nativeTradeTestValue(t, HealthData{Cur: 25, Max: 100})
	item := &Object{
		ObjClass:   object.ClassWeapon,
		Worth:      100,
		HealthData: health,
		InitData:   unsafe.Pointer(attrs),
	}
	if got, ok := s.shopInventoryItemCost50E3D0(session, item, shopPriceSell50E3D0, 0); !ok || got != 15 {
		t.Fatalf("sell cost = %d, %t, want 15, true", got, ok)
	}
	if got, ok := s.shopInventoryItemCost50E3D0(session, item, shopPriceRepair50E3D0, 0.5); !ok || got != 90 {
		t.Fatalf("repair cost = %d, %t, want 90, true", got, ok)
	}
	item.ObjSubClass = 0x82
	if got, ok := s.shopInventoryItemCost50E3D0(session, item, shopPriceSell50E3D0, 0); !ok || got != 15 {
		t.Fatalf("ammo weapon without optional charge data = %d, %t, want 15, true", got, ok)
	}
}

func TestShopSellQuoteAndCompletion5109C0(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.SellMultiplier = 0.5
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{GoldVal: 60, ProtPlayerGold: 0xfedcba98})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	item := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 7, NetCode: 0x1234, Worth: 40})
	other := nativeTradeTestValue(t, Object{ObjClass: object.ClassFood, TypeInd: 8, NetCode: 0x1235, Worth: 10})
	playerUnit := nativeTradeTestValue(t, Object{
		ObjClass:     object.ClassPlayer,
		UpdateData:   unsafe.Pointer(update),
		InvFirstItem: item,
	})
	item.InvHolder = playerUnit
	item.InvNextItem = other
	other.InvHolder = playerUnit
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	update.TradeSession = session

	events := make([]string, 0, 8)
	runtime := ShopSellRuntime5109C0{
		ItemIsQuest: func(got *Object) bool {
			events = append(events, "quest")
			return false
		},
		ItemIsGlyph: func(got *Object) bool {
			events = append(events, "glyph")
			return false
		},
		SendQuote: func(gotPlayer *Player, gotItem *Object, cost uint32) int {
			events = append(events, "quote")
			if gotPlayer != player || gotItem != item || cost != 20 {
				t.Fatalf("quote = %p/%p/%d, want %p/%p/20", gotPlayer, gotItem, cost, player, item)
			}
			return 1
		},
		DetachInventory: func(gotPlayer, gotItem *Object) {
			events = append(events, "detach")
			if gotPlayer != playerUnit || gotItem != item || player.GoldVal != 60 {
				t.Fatalf("detach state = %p/%p gold %d", gotPlayer, gotItem, player.GoldVal)
			}
			gotPlayer.InvFirstItem = gotItem.InvNextItem
			gotItem.InvHolder = nil
			gotItem.InvNextItem = nil
		},
		DelayedDelete: func(gotItem *Object) {
			events = append(events, "delete")
			if gotItem != item || playerUnit.InvFirstItem != other || player.GoldVal != 60 {
				t.Fatalf("delete state = item %p head %p gold %d", gotItem, playerUnit.InvFirstItem, player.GoldVal)
			}
		},
		ProtectGold: func(token uint32, delta int32) {
			events = append(events, "protect")
			if token != 0xfedcba98 || delta != 20 || player.GoldVal != 80 {
				t.Fatalf("protection = %#x/%d gold %d", token, delta, player.GoldVal)
			}
		},
		ReportGold: func(gotPlayer *Player, gotUnit *Object) {
			events = append(events, "gold")
			if gotPlayer != player || gotUnit != playerUnit || player.GoldVal != 80 {
				t.Fatalf("gold report = %p/%p/%d", gotPlayer, gotUnit, player.GoldVal)
			}
		},
		PlaySellSound: func(gotPlayer *Object) uintptr {
			events = append(events, "sound")
			if gotPlayer != playerUnit {
				t.Fatalf("sound player = %p, want %p", gotPlayer, playerUnit)
			}
			return 0
		},
	}
	if got := s.QuoteShopSellNative5109C0(playerUnit, session, 0x1234, runtime); got != ShopSellQuoted5109C0 {
		t.Fatalf("quote result = %d, want quoted", got)
	}
	if want := []string{"quest", "glyph", "quote"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("quote events = %v, want %v", events, want)
	}
	events = events[:0]
	if got := s.SellShopItemNative510BE0(playerUnit, session, 0x1234, runtime); got != ShopSellComplete5109C0 {
		t.Fatalf("sell result = %d, want complete", got)
	}
	if want := []string{"quest", "glyph", "detach", "delete", "protect", "gold", "sound"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("sell events = %v, want %v", events, want)
	}
	if playerUnit.InvFirstItem != other || player.GoldVal != 80 {
		t.Fatalf("sell result state = head %p gold %d, want %p/80", playerUnit.InvFirstItem, player.GoldVal, other)
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestShopSellUsesFullInventoryNetCode5109C0(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.SellMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	lowHalfOnly := nativeTradeTestValue(t, Object{NetCode: 0x10001234, Worth: 99})
	exact := nativeTradeTestValue(t, Object{NetCode: 0x1234, Worth: 7})
	lowHalfOnly.InvNextItem = exact
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update), InvFirstItem: lowHalfOnly})
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	quoted := (*Object)(nil)
	got := s.QuoteShopSellNative5109C0(playerUnit, session, 0x1234, ShopSellRuntime5109C0{
		SendQuote: func(_ *Player, item *Object, cost uint32) int {
			quoted = item
			if cost != 7 {
				t.Fatalf("quote cost = %d, want 7", cost)
			}
			return 1
		},
	})
	if got != ShopSellQuoted5109C0 || quoted != exact {
		t.Fatalf("full-code quote = result %d item %p, want quoted/%p", got, quoted, exact)
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestSellShopItemsByTypeNative510D10UsesNativePointers(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.SellMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{GoldVal: 10, ProtPlayerGold: 0x89abcdef})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	first := nativeTradeTestValue(t, Object{TypeInd: 7, Worth: 20})
	other := nativeTradeTestValue(t, Object{TypeInd: 9, Worth: 100})
	second := nativeTradeTestValue(t, Object{TypeInd: 7, Worth: 30})
	first.InvNextItem = other
	other.InvNextItem = second
	playerUnit := nativeTradeTestValue(t, Object{
		ObjClass:     object.ClassPlayer,
		UpdateData:   unsafe.Pointer(update),
		InvFirstItem: first,
	})
	for _, item := range []*Object{first, other, second} {
		item.InvHolder = playerUnit
	}
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	update.TradeSession = session
	events := make([]string, 0, 9)
	runtime := ShopSellRuntime5109C0{
		ItemIsQuest: func(*Object) bool {
			t.Fatal("bulk sale called the single-item quest filter")
			return false
		},
		ItemIsGlyph: func(*Object) bool {
			t.Fatal("bulk sale called the single-item glyph filter")
			return false
		},
		DetachInventory: func(gotPlayer, gotItem *Object) {
			events = append(events, "detach")
			if gotPlayer != playerUnit || gotItem.TypeInd != 7 {
				t.Fatalf("detach = %p/%p", gotPlayer, gotItem)
			}
			var prev *Object
			for it := gotPlayer.InvFirstItem; it != nil; it = it.InvNextItem {
				if it == gotItem {
					if prev == nil {
						gotPlayer.InvFirstItem = it.InvNextItem
					} else {
						prev.InvNextItem = it.InvNextItem
					}
					it.InvHolder = nil
					it.InvNextItem = nil
					return
				}
				prev = it
			}
			t.Fatal("detached item was not in inventory")
		},
		DelayedDelete: func(item *Object) {
			events = append(events, "delete")
			if item.InvHolder != nil || item.InvNextItem != nil {
				t.Fatalf("deleted item remained linked: holder %p next %p", item.InvHolder, item.InvNextItem)
			}
		},
		ProtectGold: func(token uint32, delta int32) {
			events = append(events, "protect")
			if token != 0x89abcdef || (delta != 20 && delta != 30) {
				t.Fatalf("protection = %#x/%d", token, delta)
			}
		},
		ReportGold: func(gotPlayer *Player, gotUnit *Object) {
			events = append(events, "gold")
			if gotPlayer != player || gotUnit != playerUnit {
				t.Fatalf("gold report = %p/%p", gotPlayer, gotUnit)
			}
		},
		PlaySellSound: func(gotPlayer *Object) uintptr {
			events = append(events, "sound")
			if gotPlayer != playerUnit {
				t.Fatalf("sound player = %p, want %p", gotPlayer, playerUnit)
			}
			return 0
		},
	}
	if got := s.SellShopItemsByTypeNative510D10(playerUnit, session, 7, 2, runtime); got != 2 {
		t.Fatalf("sold = %d, want 2", got)
	}
	if want := []string{"detach", "delete", "protect", "gold", "detach", "delete", "protect", "gold", "sound"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if player.GoldVal != 60 || playerUnit.InvFirstItem != other || other.InvNextItem != nil {
		t.Fatalf("state = gold %d head %p next %p, want 60/%p/nil", player.GoldVal, playerUnit.InvFirstItem, other.InvNextItem, other)
	}
	for name, ptr := range map[string]unsafe.Pointer{
		"player":  unsafe.Pointer(playerUnit),
		"session": unsafe.Pointer(session),
		"first":   unsafe.Pointer(first),
		"second":  unsafe.Pointer(second),
	} {
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(ptr) <= uintptr(^uint32(0)) {
			t.Fatalf("%s address %#x did not exercise the high native half", name, uintptr(ptr))
		}
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestSellShopItemsByTypeNative510D10StopsWithoutCompletionSound(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.SellMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	item := nativeTradeTestValue(t, Object{TypeInd: 7, Worth: 10})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update), InvFirstItem: item})
	item.InvHolder = playerUnit
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	sounds := 0
	sold := s.SellShopItemsByTypeNative510D10(playerUnit, session, 7, 2, ShopSellRuntime5109C0{
		DetachInventory: func(player, got *Object) {
			player.InvFirstItem = nil
			got.InvHolder = nil
		},
		DelayedDelete: func(*Object) {},
		PlaySellSound: func(*Object) uintptr {
			sounds++
			return 0
		},
	})
	if sold != 1 || sounds != 0 || player.GoldVal != 10 {
		t.Fatalf("partial sale = sold %d sounds %d gold %d, want 1/0/10", sold, sounds, player.GoldVal)
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestSellShopItemsByType510D10PricesAndCreditsAfterRemoval(t *testing.T) {
	merchantInit := &ShopkeeperInitData{SellMultiplier: 1}
	merchant := &Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(merchantInit)}
	entryPlayer := &Player{GoldVal: 3}
	livePlayer := &Player{GoldVal: 5}
	update := &PlayerUpdateData{Player: entryPlayer}
	item := &Object{TypeInd: 7, Worth: 20}
	unit := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update), InvFirstItem: item}
	s := &Server{}
	session := s.NewShopSessionNative50E8F0(unit, merchant)
	t.Cleanup(func() { s.ReleaseTradeSessionNative510000(session) })

	var reported *Player
	sold := s.SellShopItemsByTypeNative510D10(unit, session, item.TypeInd, 1, ShopSellRuntime5109C0{
		DetachInventory: func(owner, item *Object) {
			owner.InvFirstItem = nil
		},
		DelayedDelete: func(item *Object) {
			item.Worth = 25
			update.Player = livePlayer
		},
		ReportGold: func(player *Player, _ *Object) {
			reported = player
		},
	})
	if sold != 1 || entryPlayer.GoldVal != 3 || livePlayer.GoldVal != 30 || reported != livePlayer {
		t.Fatalf("sold %d, balances %d/%d, report %p, want 1, 3/30, %p",
			sold, entryPlayer.GoldVal, livePlayer.GoldVal, reported, livePlayer)
	}
}

func TestShopRepairQuoteAndCompletion5108D0(t *testing.T) {
	idata, freeShop := alloc.NewHigh(ShopkeeperInitData{})
	defer freeShop()
	idata.BuyMultiplier = 2
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	attrs, freeAttrs := alloc.NewHigh(ModifierInitData{})
	defer freeAttrs()
	health := nativeTradeTestValue(t, HealthData{Cur: 25, Max: 100})
	item := nativeTradeTestValue(t, Object{
		ObjClass:   object.ClassWeapon,
		NetCode:    0x4321,
		Worth:      100,
		HealthData: health,
		InitData:   unsafe.Pointer(attrs),
	})
	player := nativeTradeTestValue(t, Player{GoldVal: 100, ProtPlayerGold: 0x89abcdef})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update), InvFirstItem: item})
	item.InvHolder = playerUnit
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	update.TradeSession = session
	events := make([]string, 0, 7)
	runtime := ShopRepairRuntime5108D0{
		RepairCoefficient: 0.5,
		SendQuote: func(gotPlayer *Player, gotItem *Object, cost uint32) int {
			events = append(events, "quote")
			if gotPlayer != player || gotItem != item || cost != 75 {
				t.Fatalf("repair quote = %p/%p/%d, want %p/%p/75", gotPlayer, gotItem, cost, player, item)
			}
			return 1
		},
		ProtectGold: func(token uint32, delta int32) {
			events = append(events, "protect")
			if token != 0x89abcdef || delta != -75 || player.GoldVal != 25 {
				t.Fatalf("repair protection = %#x/%d gold %d", token, delta, player.GoldVal)
			}
		},
		SetHealth: func(gotItem *Object, amount uint16) {
			events = append(events, "health")
			if gotItem != item || amount != 100 || player.GoldVal != 25 {
				t.Fatalf("set health = %p/%d gold %d", gotItem, amount, player.GoldVal)
			}
			gotItem.HealthData.Cur = amount
		},
		ReportHealth: func(gotPlayer *Player, gotItem *Object) {
			events = append(events, "report-health")
			if gotPlayer != player || gotItem != item || health.Cur != health.Max {
				t.Fatalf("health report = %p/%p health %d/%d", gotPlayer, gotItem, health.Cur, health.Max)
			}
		},
		ReportGold: func(gotPlayer *Player, gotUnit *Object) {
			events = append(events, "gold")
			if gotPlayer != player || gotUnit != playerUnit || player.GoldVal != 25 {
				t.Fatalf("repair gold report = %p/%p/%d", gotPlayer, gotUnit, player.GoldVal)
			}
		},
		PlayRepairSound: func(gotPlayer *Object) uintptr {
			events = append(events, "sound")
			if gotPlayer != playerUnit {
				t.Fatalf("repair sound player = %p, want %p", gotPlayer, playerUnit)
			}
			return 0
		},
	}
	if got := s.QuoteShopRepairNative5108D0(playerUnit, session, 0x4321, runtime); got != ShopRepairQuoted5108D0 {
		t.Fatalf("repair quote result = %d, want quoted", got)
	}
	if want := []string{"quote"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("repair quote events = %v, want %v", events, want)
	}
	events = events[:0]
	if got := s.RepairShopItemNative510AE0(playerUnit, session, 0x4321, runtime); got != ShopRepairComplete5108D0 {
		t.Fatalf("repair result = %d, want complete", got)
	}
	if want := []string{"protect", "health", "report-health", "gold", "sound"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("repair events = %v, want %v", events, want)
	}
	if player.GoldVal != 25 || health.Cur != health.Max {
		t.Fatalf("repair state = gold %d health %d/%d, want 25/100/100", player.GoldVal, health.Cur, health.Max)
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestShopRepairQuoteRejectsPristineItem5108D0(t *testing.T) {
	idata, freeInit := alloc.NewHigh(ShopkeeperInitData{})
	defer freeInit()
	idata.BuyMultiplier = 1
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(idata)})
	player := nativeTradeTestValue(t, Player{})
	update := nativeTradeTestValue(t, PlayerUpdateData{Player: player})
	health := nativeTradeTestValue(t, HealthData{Cur: 10, Max: 10})
	item := nativeTradeTestValue(t, Object{NetCode: 9, HealthData: health})
	playerUnit := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update), InvFirstItem: item})
	s := &Server{tradeNative: serverTradeNativeState{highAddresses: true}}
	session := s.NewShopSessionNative50E8F0(playerUnit, merchant)
	rejects := 0
	got := s.QuoteShopRepairNative5108D0(playerUnit, session, 9, ShopRepairRuntime5108D0{
		PlayRejectSound: func(gotPlayer *Object) uintptr {
			rejects++
			if gotPlayer != playerUnit {
				t.Fatalf("reject player = %p, want %p", gotPlayer, playerUnit)
			}
			return 0
		},
		SendQuote: func(*Player, *Object, uint32) int {
			t.Fatal("pristine item was quoted")
			return 0
		},
	})
	if got != ShopRepairNotDamaged5108D0 || rejects != 1 {
		t.Fatalf("pristine quote = result %d rejects %d", got, rejects)
	}
	if !s.ReleaseTradeSessionNative510000(session) {
		t.Fatal("native session was not released")
	}
}

func TestShopPurchasePacketsMatchOriginalBytes(t *testing.T) {
	item := &Object{NetCode: 0x12345678}
	if got, want := BuildShopItemRemovePacket50E820(item), [4]byte{0xc9, 0x09, 0x78, 0x56}; got != want {
		t.Fatalf("remove packet = % x, want % x", got, want)
	}
	if got, want := BuildShopMissingGoldPacket5104F0(0xabcd), [4]byte{0xc9, 0x1b, 0xcd, 0xab}; got != want {
		t.Fatalf("missing-gold packet = % x, want % x", got, want)
	}
	if got, want := BuildShopGoldReportPacket4D8870(0x12345678), [5]byte{0x4a, 0x78, 0x56, 0x34, 0x12}; got != want {
		t.Fatalf("gold packet = % x, want % x", got, want)
	}
	if got, want := BuildShopSellQuotePacket5109C0(item, 0xaabbccdd), [8]byte{0xc9, 0x1d, 0x78, 0x56, 0xdd, 0xcc, 0xbb, 0xaa}; got != want {
		t.Fatalf("sell quote packet = % x, want % x", got, want)
	}
	if got, want := BuildShopRepairQuotePacket5108D0(item, 0x01020304), [8]byte{0xc9, 0x1f, 0x78, 0x56, 0x04, 0x03, 0x02, 0x01}; got != want {
		t.Fatalf("repair quote packet = % x, want % x", got, want)
	}
	healthItem := &Object{NetCode: 0x12345678, HealthData: &HealthData{Cur: 0x1122, Max: 0x3344}}
	if got, want := BuildShopItemHealthPacket4D87A0(healthItem), [7]byte{0x44, 0x78, 0x56, 0x22, 0x11, 0x44, 0x33}; got != want {
		t.Fatalf("item health packet = % x, want % x", got, want)
	}
}
