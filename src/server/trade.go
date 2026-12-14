package server

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
)

const (
	ShopStartPacketSize50F0F0       = 86
	ShopItemPacketSize50F2B0        = 18
	ShopItemRemovePacketSize50E820  = 4
	ShopMissingGoldPacketSize5104F0 = 4
	ShopGoldReportPacketSize4D8870  = 5
	ShopSellQuotePacketSize5109C0   = 8
	ShopRepairQuotePacketSize5108D0 = 8
	ShopItemHealthPacketSize4D87A0  = 7

	shopModifierClassMask50E3D0 = object.ClassWand | object.ClassWeapon | object.ClassArmor | object.ClassFlag
	questShopSessionSlots50E8F0 = 32
)

type shopPriceMode50E3D0 uint8

const (
	shopPriceSell50E3D0 shopPriceMode50E3D0 = iota
	shopPriceBuy50E3D0
	shopPriceRepair50E3D0
)

type ShopBuyResult5100C0 uint8

const (
	ShopBuyNoItem5100C0 ShopBuyResult5100C0 = iota
	ShopBuyUnsupported5100C0
	ShopBuyMissingGold5100C0
	ShopBuyMaxSameItem5100C0
	ShopBuyMaxTradableAnkh5100C0
	ShopBuyComplete5100C0
)

// ShopBuyRuntime5100C0 binds services that still cross the legacy runtime.
// The native transaction owns all Object, Player, TradeSession, and TradeItem
// pointers; callbacks receive native pointers without an IA-32 integer cast.
type ShopBuyRuntime5100C0 struct {
	ExpandedFoodLimit      bool
	QuestMode              bool
	QuestPersistent        func(*Object) bool
	ClonePersistent        func(*Object) *Object
	ItemIsAnkhTradable     func(*Object) bool
	MaxExtraLives          float32
	ForceOfNatureLimit     float32
	PutInventory           func(player, item *Object)
	CallPickup             func(player, item *Object)
	PlayPickupSound        func(*Object)
	PlayRejectSound        func(*Object) uintptr
	ProtectGold            func(token uint32, delta int32)
	SendItemRemoved        func(*Player, *Object)
	ReportGold             func(*Player, *Object)
	ReportMissingGold      func(*Player, uint16) int
	ReportMaxSameItem      func(*Object) bool
	ReportMaxForceOfNature func(*Object)
	ReportMaxTradableAnkh  func(*Object)
}

// ShopItemLoadRuntime50E970 binds the three type-specific parameter writes
// whose identity is still registered by legacy transfer callbacks. Ordinary
// item types return true without changing the object.
type ShopItemLoadRuntime50E970 struct {
	ConfigureParam func(item *Object, param uint32) bool
}

type ShopSellResult5109C0 uint8

const (
	ShopSellNoItem5109C0 ShopSellResult5109C0 = iota
	ShopSellUnsupported5109C0
	ShopSellQuestItem5109C0
	ShopSellGlyph5109C0
	ShopSellQuoted5109C0
	ShopSellComplete5109C0
)

// ShopSellRuntime5109C0 binds the native single-item quote and completion
// paths restored from 005109C0 and 00510BE0. All item and player arguments
// remain native pointers; only the protocol net code is intentionally narrow.
type ShopSellRuntime5109C0 struct {
	ItemIsQuest           func(*Object) bool
	ItemIsGlyph           func(*Object) bool
	DetachInventory       func(player, item *Object)
	DelayedDelete         func(*Object)
	ProtectGold           func(token uint32, delta int32)
	SendQuote             func(*Player, *Object, uint32) int
	ReportGold            func(*Player, *Object)
	ReportCannotSellQuest func(*Object)
	ReportCannotSellItem  func(*Object)
	PlayRejectSound       func(*Object) uintptr
	PlaySellSound         func(*Object) uintptr
}

type ShopRepairResult5108D0 uint8

const (
	ShopRepairNoItem5108D0 ShopRepairResult5108D0 = iota
	ShopRepairUnsupported5108D0
	ShopRepairNotDamaged5108D0
	ShopRepairQuoted5108D0
	ShopRepairComplete5108D0
)

// ShopRepairRuntime5108D0 binds the durability and rechargeable-wand services
// used by the quote and completion paths at 005108D0 and 00510AE0.
type ShopRepairRuntime5108D0 struct {
	RepairCoefficient float32
	SetHealth         func(*Object, uint16)
	ProtectGold       func(token uint32, delta int32)
	SendQuote         func(*Player, *Object, uint32) int
	ReportHealth      func(*Player, *Object)
	ReportCharges     func(*Player, *Object, uint8, uint8)
	ReportGold        func(*Player, *Object)
	PlayRejectSound   func(*Object) uintptr
	PlayRepairSound   func(*Object) uintptr
}

// TradeSession field comments retain the PE32 offsets used by GAME.EXE
// 0050E870, 0050EF10, and 0050F5A0.
type TradeSession struct {
	Active           uint32        // 0, 0
	StartFrame       uint32        // 1, 4
	FirstTrader      *Object       // 2, 8
	SecondTrader     *Object       // 3, 12
	ShopMode         uint32        // PE32 +0x10. 00510DC5 selects shop cancellation when this DWORD is nonzero.
	ShopItems        *TradeItem    // 5, 20
	FirstAccepted    uint32        // 6, 24
	SecondAccepted   uint32        // 7, 28
	FirstOffer       *TradeItem    // 8, 32
	SecondOffer      *TradeItem    // 9, 36
	FirstOfferTotal  uint32        // 10, 40
	SecondOfferTotal uint32        // 11, 44
	FirstGoldOffer   *Object       // 12, 48
	SecondGoldOffer  *Object       // 13, 52
	Next             *TradeSession // 14, 56
	Prev             *TradeSession // 15, 60
}

// TradeItem field comments retain the PE32 node offsets used by GAME.EXE
// 0050EE00 and 0050F820.
type TradeItem struct {
	Item *Object    // 0, 0
	Cost uint32     // 1, 4
	Next *TradeItem // 2, 8
	Prev *TradeItem // 3, 12
}

type nativeTradeItemAllocation struct {
	freeNode   func()
	freeObject func()
}

type nativeTradeSessionAllocation struct {
	freeSession func()
	freeGold    [2]func()
	items       map[*TradeItem]nativeTradeItemAllocation
}

func (allocation nativeTradeItemAllocation) release(releaseObject bool) {
	if releaseObject && allocation.freeObject != nil {
		allocation.freeObject()
	}
	if allocation.freeNode != nil {
		allocation.freeNode()
	}
}

func (state *nativeTradeSessionAllocation) releaseItemList(head *TradeItem, releaseObjects bool) {
	for node := head; node != nil; {
		allocation, ok := state.items[node]
		if !ok {
			return
		}
		next := node.Next
		delete(state.items, node)
		allocation.release(releaseObjects)
		node = next
	}
}

type serverTradeNativeState struct {
	highAddresses    bool
	sessions         map[*TradeSession]*nativeTradeSessionAllocation
	head             *TradeSession
	questShopSession [questShopSessionSlots50E8F0]*TradeSession
}

func (t *serverTradeNativeState) init() {
	if t.sessions == nil {
		t.sessions = make(map[*TradeSession]*nativeTradeSessionAllocation)
	}
}

func (t *serverTradeNativeState) close() {
	for t.head != nil {
		t.release(t.head)
	}
	// Keep shutdown safe if a partially constructed session was registered
	// before it could be linked into the native list.
	for session := range t.sessions {
		t.release(session)
	}
	t.questShopSession = [questShopSessionSlots50E8F0]*TradeSession{}
}

func (t *serverTradeNativeState) release(session *TradeSession) bool {
	if session == nil || t.sessions == nil {
		return false
	}
	state, ok := t.sessions[session]
	if !ok {
		return false
	}
	for i, cached := range t.questShopSession {
		if cached == session {
			t.questShopSession[i] = nil
		}
	}
	delete(t.sessions, session)
	state.releaseItemList(session.ShopItems, true)
	for _, free := range state.freeGold {
		if free != nil {
			free()
		}
	}
	state.releaseItemList(session.FirstOffer, false)
	state.releaseItemList(session.SecondOffer, false)
	// Construction can register an allocation before it is linked.
	for item, allocation := range state.items {
		delete(state.items, item)
		allocation.release(true)
	}
	if next := session.Next; next != nil {
		next.Prev = session.Prev
	}
	if prev := session.Prev; prev != nil {
		prev.Next = session.Next
	}
	if t.head == session {
		t.head = session.Next
	}
	state.freeSession()
	return true
}

func (t *serverTradeNativeState) reset() {
	t.close()
	t.init()
}

func (t *serverTradeNativeState) free() {
	t.close()
	t.sessions = nil
	t.head = nil
	t.questShopSession = [questShopSessionSlots50E8F0]*TradeSession{}
}

func (t *serverTradeNativeState) takeQuestShopSession(playerIndex int) *TradeSession {
	if playerIndex < 0 || playerIndex >= len(t.questShopSession) {
		return nil
	}
	session := t.questShopSession[playerIndex]
	t.questShopSession[playerIndex] = nil
	if session == nil || t.sessions == nil {
		return nil
	}
	if _, ok := t.sessions[session]; !ok {
		return nil
	}
	return session
}

func (t *serverTradeNativeState) cacheQuestShopSession(playerIndex int, session *TradeSession) bool {
	if playerIndex < 0 || playerIndex >= len(t.questShopSession) || session == nil || t.sessions == nil {
		return false
	}
	if _, ok := t.sessions[session]; !ok {
		return false
	}
	// The stock close replaces only this slot. Any displaced session stays
	// linked until its owner releases it or trade shutdown clears the list.
	t.questShopSession[playerIndex] = session
	return true
}

func (t *serverTradeNativeState) clearQuestShopSession(playerIndex int) bool {
	session := t.takeQuestShopSession(playerIndex)
	return session != nil && t.release(session)
}

// TradeInit50E2A0 replaces the two fixed-size PE32 allocation classes used
// by GAME.EXE for TradeSession and TradeItem records. Native sessions already
// own pointer-width-safe C-heap records, so session startup only needs to
// establish an empty ownership registry.
// TradeInitHigh50E2A0 selects high foreign session and item records for this
// server's trade registry. Existing records are released before the new policy.
func (s *Server) TradeInitHigh50E2A0() bool {
	s.tradeNative.close()
	s.tradeNative.highAddresses = true
	s.tradeNative.init()
	return true
}

func (s *Server) TradeInit50E2A0() bool {
	s.tradeNative.reset()
	return true
}

// TradeFree50E300 releases every native trade object, item node, and session
// before discarding the ownership registry at server-session shutdown.
func (s *Server) TradeFree50E300() {
	s.tradeNative.free()
}

// TradeReset50E360 performs the map-transition cleanup from GAME.EXE while
// retaining an initialized registry for the next map.
func (s *Server) TradeReset50E360() {
	s.tradeNative.reset()
}

type tradeSessionObjectFactory50E870 func() (*Object, func())

func (s *Server) newTradeSessionGold50E870() (*Object, func()) {
	obj := s.NewObjectByTypeID("Gold")
	if obj == nil {
		return nil, nil
	}
	return obj, func() {
		s.Objs.FreeObject(obj)
	}
}

// newTradeSessionNative50E870 restores the full allocator-side contract of
// GAME.EXE 0050E870 with native-width pointers: two private Gold objects and
// newest-first insertion into the global doubly linked session list. The
// caller supplies the object factory so the allocation and failure order can
// be tested independently from the object database.
func (s *Server) newTradeSessionNative50E870(newObject tradeSessionObjectFactory50E870) *TradeSession {
	s.tradeNative.init()
	session, free := serverNativeNew(s.tradeNative.highAddresses, TradeSession{})
	state := &nativeTradeSessionAllocation{
		freeSession: free,
		items:       make(map[*TradeItem]nativeTradeItemAllocation),
	}
	s.tradeNative.sessions[session] = state
	if newObject != nil {
		session.FirstGoldOffer, state.freeGold[0] = newObject()
		session.SecondGoldOffer, state.freeGold[1] = newObject()
	}
	session.Next = s.tradeNative.head
	if session.Next != nil {
		session.Next.Prev = session
	}
	s.tradeNative.head = session
	return session
}

// NewTradeSessionNative50E870 replaces the fixed 64-byte PE32 allocation at
// 0050E870. Its TradeSession and Object links remain pointer-width-safe on
// every host architecture.
func (s *Server) NewTradeSessionNative50E870() *TradeSession {
	return s.newTradeSessionNative50E870(s.newTradeSessionGold50E870)
}

// NewShopSessionNative50E8F0 extends the native 0050E870 session with the
// regular player/shopkeeper participants and shop-mode marker.
func (s *Server) NewShopSessionNative50E8F0(player, merchant *Object) *TradeSession {
	session := s.NewTradeSessionNative50E870()
	session.FirstTrader = player
	session.SecondTrader = merchant
	session.ShopMode = 1
	return session
}

// OpenShopSessionNative50E8F0 restores the Quest session cache used by the
// original 0050E8F0 path. A cached Quest session keeps its generated shop
// inventory; only the participants and shop-mode marker are refreshed.
func (s *Server) OpenShopSessionNative50E8F0(player, merchant *Object, quest bool, playerIndex int) (session *TradeSession, reused bool) {
	if quest {
		session = s.tradeNative.takeQuestShopSession(playerIndex)
		reused = session != nil
	}
	if session == nil {
		session = s.NewTradeSessionNative50E870()
	}
	session.FirstTrader = player
	session.SecondTrader = merchant
	session.ShopMode = 1
	return session, reused
}

// CacheQuestShopSessionNative50F4C0 keeps a closed Quest shop session in the
// player's fixed slot, matching GAME.EXE without narrowing its native pointer.
func (s *Server) CacheQuestShopSessionNative50F4C0(playerIndex int, session *TradeSession) bool {
	return s.tradeNative.cacheQuestShopSession(playerIndex, session)
}

// ClearQuestShopSessionNative510E20 releases the cached Quest session during
// player teardown. It replaces the PE32 pointer stored at 005D4594:2386364.
func (s *Server) ClearQuestShopSessionNative510E20(playerIndex int) bool {
	return s.tradeNative.clearQuestShopSession(playerIndex)
}

// IsTradeSessionNative reports whether session is owned by the native-width
// allocator rather than the original PE32 pool.
func (s *Server) IsTradeSessionNative(session *TradeSession) bool {
	if session == nil || s.tradeNative.sessions == nil {
		return false
	}
	_, ok := s.tradeNative.sessions[session]
	return ok
}

// ReleaseTradeSessionNative510000 releases only sessions allocated by the
// native-width trade subsystem. It is deliberately safe for legacy sessions.
func (s *Server) ReleaseTradeSessionNative510000(session *TradeSession) bool {
	return s.tradeNative.release(session)
}

// ReleaseTradeOfferNodesNative50F6B0 detaches and releases a native offer
// list. The objects remain with the code that transfers the player inventory.
func (s *Server) ReleaseTradeOfferNodesNative50F6B0(head *TradeItem) bool {
	if head == nil {
		return true
	}
	for session, state := range s.tradeNative.sessions {
		switch head {
		case session.FirstOffer:
			session.FirstOffer = nil
		case session.SecondOffer:
			session.SecondOffer = nil
		default:
			continue
		}
		state.releaseItemList(head, false)
		return true
	}
	return false
}

type shopItemCategory50EEC0 struct {
	class    object.Class
	subclass uint32
}

// shopItemCategories50EEC0 is the seven-row class and subclass table
// at GAME.EXE 00583C90..00583CC7.
var shopItemCategories50EEC0 = [...]shopItemCategory50EEC0{
	{class: object.ClassWeapon | object.ClassWand},
	{class: object.ClassArmor},
	{class: object.ClassInfoBook, subclass: uint32(object.BookFieldGuide)},
	{class: object.ClassInfoBook, subclass: uint32(object.BookSpell)},
	{class: object.ClassInfoBook, subclass: uint32(object.BookAbility)},
	{class: object.ClassFood, subclass: uint32(object.FoodPotion)},
	{class: object.ClassFood},
}

func shopItemSortKey50EEC0(item *Object, cost uint32) uint32 {
	category := uint32(0xff - len(shopItemCategories50EEC0))
	if item != nil {
		class := item.Class()
		subclass := uint32(item.SubClass())
		for i, row := range shopItemCategories50EEC0 {
			if class.HasAny(row.class) && (row.subclass == 0 || subclass&row.subclass != 0) {
				category = uint32(0xff - i)
				break
			}
		}
	}
	// GAME.EXE uses OR rather than masking cost to 24 bits. Preserve that
	// behavior for unusually expensive map definitions as well.
	return cost | category<<24
}

func (node *TradeItem) ShopSortKey50EEC0() uint32 {
	return shopItemSortKey50EEC0(node.Item, node.Cost)
}

func insertShopItem50EE00(head **TradeItem, item *TradeItem) {
	key := item.ShopSortKey50EEC0()
	if *head == nil || key <= (*head).ShopSortKey50EEC0() {
		item.Next = *head
		if item.Next != nil {
			item.Next.Prev = item
		}
		*head = item
		return
	}
	prev := *head
	for prev.Next != nil && key > prev.Next.ShopSortKey50EEC0() {
		prev = prev.Next
	}
	item.Next = prev.Next
	if item.Next != nil {
		item.Next.Prev = item
	}
	prev.Next = item
	item.Prev = prev
}

// InsertShopItem50EE00 links a freshly allocated node. Equal sort keys go
// before existing nodes with the same key.
func (session *TradeSession) InsertShopItem50EE00(node *TradeItem) {
	insertShopItem50EE00(&session.ShopItems, node)
}

// AddShopItemNative50EE00 takes ownership of item after pricing and insertion
// succeed. The caller retains ownership if it returns nil.
func (s *Server) AddShopItemNative50EE00(session *TradeSession, item *Object) *TradeItem {
	state := s.tradeNative.sessions[session]
	if state == nil || item == nil {
		return nil
	}
	node, freeNode := serverNativeNew(s.tradeNative.highAddresses, TradeItem{})
	node.Item = item
	cost, ok := s.shopItemBuyCost50E3D0(session, item)
	if !ok || s.tradeNative.sessions[session] != state {
		freeNode()
		return nil
	}
	node.Cost = cost
	session.InsertShopItem50EE00(node)
	state.items[node] = nativeTradeItemAllocation{
		freeNode: freeNode,
		freeObject: func() {
			s.Objs.FreeObject(item)
		},
	}
	return node
}

func (s *Server) findNativeTradeItem5100C0(session *TradeSession, netCode uint16) *TradeItem {
	if session == nil || !s.IsTradeSessionNative(session) {
		return nil
	}
	for node := session.ShopItems; node != nil; node = node.Next {
		if node.Item != nil && node.Item.NetCode == uint32(netCode) {
			return node
		}
	}
	return nil
}

// ShopDefinitionMatchesItemNative5103F0 compares a live object with the
// type and modifier IDs in a fixed-width shop definition.
func (s *Server) ShopDefinitionMatchesItemNative5103F0(item *Object, def *ShopkeeperItemDefinition) bool {
	if item == nil || def == nil || def.TypeInd != uint32(item.TypeInd) {
		return false
	}
	class := item.Class()
	if class.HasAny(shopModifierClassMask50E3D0) {
		if item.InitData == nil {
			return false
		}
		for i, modifier := range item.InitDataModifier().Modifiers {
			id, present, valid := DecodeShopkeeperModifierID(def.ModifierSlots[i])
			if !valid || present != (modifier != nil) || (present && modifier.Index() != id) {
				return false
			}
		}
	}
	if !class.Has(object.ClassInfoBook) {
		return true
	}
	book := item.SubClass().AsBook()
	if book.Has(object.BookSpell) {
		if item.UseData.Ptr == nil {
			return false
		}
		return uint32(item.UseDataSpellReward().Spell) == def.Param
	}
	if book.Has(object.BookAbility) {
		if item.UseData.Ptr == nil {
			return false
		}
		return uint32(item.UseDataAbilityReward().Ability) == def.Param
	}
	if item.UseData.Ptr == nil {
		return false
	}
	typ := s.Types.ByInd(int(def.Param))
	return typ != nil && item.UseDataFieldGuide().Creature() == typ.ID()
}

func shopDefinitions5103A0(session *TradeSession) (*ShopkeeperInitData, []ShopkeeperItemDefinition) {
	if session == nil {
		return nil, nil
	}
	merchant := session.FirstTrader
	if merchant.Class().Has(object.ClassPlayer) {
		merchant = session.SecondTrader
	}
	if merchant == nil || merchant.InitData == nil {
		return nil, nil
	}
	idata := merchant.InitDataShopkeeper()
	return idata, idata.Items[:min(int(idata.Count), len(idata.Items))]
}

func (s *Server) indexShopDefinition5103A0(items []ShopkeeperItemDefinition, item *Object) int {
	for i := range items {
		if s.ShopDefinitionMatchesItemNative5103F0(item, &items[i]) {
			return i
		}
	}
	return -1
}

// IndexShopDefinitionNative5103A0 finds the first matching merchant record.
func (s *Server) IndexShopDefinitionNative5103A0(session *TradeSession, item *Object) int {
	_, items := shopDefinitions5103A0(session)
	return s.indexShopDefinition5103A0(items, item)
}

// DecrementShopDefinitionNative510320 removes a depleted record from the
// active stock, retaining the original bytes beyond the new count.
func (s *Server) DecrementShopDefinitionNative510320(session *TradeSession, item *Object) {
	if item == nil {
		return
	}
	idata, items := shopDefinitions5103A0(session)
	i := s.indexShopDefinition5103A0(items, item)
	if i < 0 {
		return
	}
	items[i].Count--
	if items[i].Count == 0 {
		copy(items[i:], items[i+1:])
		idata.Count--
	}
}

// detachNativeTradeItem50E7A0 unlinks and releases a native TradeItem node
// after its Object has moved into the buyer's inventory. The Object itself is
// deliberately removed from session ownership and remains alive.
func (s *Server) detachNativeTradeItem50E7A0(session *TradeSession, node *TradeItem, notify func(*Object)) bool {
	if session == nil || node == nil || s.tradeNative.sessions == nil {
		return false
	}
	state := s.tradeNative.sessions[session]
	if state == nil {
		return false
	}
	allocation, ok := state.items[node]
	if !ok {
		return false
	}
	if node.Prev == nil && session.ShopItems != node {
		return false
	}
	if next := node.Next; next != nil {
		next.Prev = node.Prev
	}
	if prev := node.Prev; prev != nil {
		prev.Next = node.Next
	}
	if session.ShopItems == node {
		session.ShopItems = node.Next
	}
	item := node.Item
	// A synchronous send may close the session. Transfer ownership before
	// calling it so teardown sees only the items that remain in the shop.
	delete(state.items, node)
	defer allocation.freeNode()
	if notify != nil {
		notify(item)
	}
	return true
}

// DetachShopItemNative50E7A0 removes the first entry with the given object
// identity and reports it to the player participant before releasing the node.
func (s *Server) DetachShopItemNative50E7A0(session *TradeSession, item *Object, notify func(*Object, *Object)) bool {
	if !s.IsTradeSessionNative(session) {
		return false
	}
	for node := session.ShopItems; node != nil; node = node.Next {
		if node.Item == item {
			return s.detachNativeTradeItem50E7A0(session, node, func(removed *Object) {
				recipient := session.FirstTrader
				if !recipient.Class().Has(object.ClassPlayer) {
					recipient = session.SecondTrader
				}
				notify(recipient, removed)
			})
		}
	}
	return false
}

func shopBuyLimitViolation5100C0(
	playerUnit, item *Object,
	update *PlayerUpdateData,
	runtime ShopBuyRuntime5100C0,
) (ShopBuyResult5100C0, uintptr) {
	if item.Class().Has(object.ClassFood) {
		limit := int32(3)
		if runtime.ExpandedFoodLimit {
			limit = 9
		}
		if playerUnit.CountInventoryWithType(int32(item.TypeInd)) >= limit {
			if runtime.ReportMaxSameItem != nil && runtime.ReportMaxSameItem(playerUnit) {
				return ShopBuyMaxSameItem5100C0, 1
			}
			return ShopBuyMaxSameItem5100C0, 0
		}
	}
	if runtime.ItemIsAnkhTradable != nil && runtime.ItemIsAnkhTradable(item) {
		limit := questInventoryRoundFloat32ToInt32_4F2C30(runtime.MaxExtraLives)
		if int32(update.ExtraLives) >= limit {
			if runtime.ReportMaxTradableAnkh != nil {
				runtime.ReportMaxTradableAnkh(playerUnit)
			}
			if runtime.PlayRejectSound != nil {
				return ShopBuyMaxTradableAnkh5100C0, runtime.PlayRejectSound(playerUnit)
			}
			return ShopBuyMaxTradableAnkh5100C0, 0
		}
	}
	if runtime.QuestMode && item.Class().Has(object.ClassWand) && item.SubClass().AsWeapon().Has(object.WeaponStaffForceOfNature) {
		limit := questInventoryRoundFloat32ToInt32_4F2C30(runtime.ForceOfNatureLimit)
		if playerUnit.CountInventoryWithType(int32(item.TypeInd)) >= limit {
			if runtime.ReportMaxForceOfNature != nil {
				runtime.ReportMaxForceOfNature(playerUnit)
			}
			if runtime.PlayRejectSound != nil {
				return ShopBuyMaxSameItem5100C0, runtime.PlayRejectSound(playerUnit)
			}
			return ShopBuyMaxSameItem5100C0, 0
		}
	}
	return ShopBuyComplete5100C0, 0
}

func subtractShopGold4FA5D0(owner *Object, cost uint32, protect func(uint32, int32)) {
	player, ok := shopPlayer5108D0(owner)
	if !ok {
		return
	}
	player.GoldVal -= min(player.GoldVal, cost)
	if protect != nil {
		protect(player.ProtPlayerGold, int32(uint32(0)-cost))
	}
}

func reportShopGold4D8870(update *PlayerUpdateData, owner *Object, report func(*Player, *Object)) {
	if report != nil && update.Player != nil {
		report(update.Player, owner)
	}
}

// shopPurchaseItem_510258 chooses the stock item or a Quest-persistent
// copy. GAME.EXE PE32 offsets 0x110258 (single) and 0x1107AC (quantity).
func (runtime *ShopBuyRuntime5100C0) shopPurchaseItem_510258(stock *Object) (*Object, bool) {
	if runtime.QuestPersistent == nil || !runtime.QuestPersistent(stock) {
		return stock, false
	}
	if runtime.ClonePersistent == nil {
		return nil, true
	}
	return runtime.ClonePersistent(stock), true
}

// BuyShopItemNative5100C0 restores the single-item purchase path from
// GAME.EXE 005100C0, including Quest-persistent gem/Ankh cloning and the
// original food, extra-life, and Force-of-Nature inventory limits. Every
// accepted Object and list pointer remains native-width.
func (s *Server) BuyShopItemNative5100C0(
	playerUnit *Object,
	session *TradeSession,
	netCode uint16,
	runtime ShopBuyRuntime5100C0,
) ShopBuyResult5100C0 {
	node := s.findNativeTradeItem5100C0(session, netCode)
	if node == nil || playerUnit == nil || !playerUnit.Class().Has(object.ClassPlayer) {
		return ShopBuyNoItem5100C0
	}
	item := node.Item
	cost, ok := s.shopItemBuyCost50E3D0(session, item)
	if !ok {
		return ShopBuyUnsupported5100C0
	}
	update := (*PlayerUpdateData)(playerUnit.UpdateData)
	if update == nil || update.Player == nil {
		return ShopBuyUnsupported5100C0
	}
	player := update.Player
	if cost > player.GoldVal {
		if runtime.ReportMissingGold != nil {
			runtime.ReportMissingGold(player, uint16(cost-player.GoldVal))
		}
		return ShopBuyMissingGold5100C0
	}
	if result, _ := shopBuyLimitViolation5100C0(playerUnit, item, update, runtime); result != ShopBuyComplete5100C0 {
		return result
	}

	purchased, persistent := runtime.shopPurchaseItem_510258(item)
	if purchased == nil {
		return ShopBuyUnsupported5100C0
	}
	if purchased.Class().HasAny(object.ClassFood|object.ClassInfoBook) || purchased.Pickup.Ptr == nil {
		if runtime.PutInventory == nil {
			return ShopBuyUnsupported5100C0
		}
		runtime.PutInventory(playerUnit, purchased)
		if runtime.PlayPickupSound != nil {
			runtime.PlayPickupSound(playerUnit)
		}
	} else {
		if runtime.CallPickup == nil {
			return ShopBuyUnsupported5100C0
		}
		runtime.CallPickup(playerUnit, purchased)
	}
	s.DecrementShopDefinitionNative510320(session, item)
	if !persistent {
		if !s.detachNativeTradeItem50E7A0(session, node, func(item *Object) {
			if runtime.SendItemRemoved != nil {
				runtime.SendItemRemoved(player, item)
			}
		}) {
			return ShopBuyUnsupported5100C0
		}
	}
	subtractShopGold4FA5D0(playerUnit, cost, runtime.ProtectGold)
	reportShopGold4D8870(update, playerUnit, runtime.ReportGold)
	return ShopBuyComplete5100C0
}

// BuyShopItemsByTypeNative510640 restores the C9/17 bulk-purchase path.
// GAME.EXE snapshots the player's starting gold once, then rescans the shop
// list and applies all limits for every requested item. That allows later
// purchases whose individual cost fits the starting balance even if earlier
// purchases have already reduced the live balance; subtraction still clamps
// the live balance to zero after each item.
func (s *Server) BuyShopItemsByTypeNative510640(
	playerUnit *Object,
	session *TradeSession,
	typeInd uint16,
	count uint8,
	runtime ShopBuyRuntime5100C0,
) int {
	n, _ := s.BuyShopItemsByType510640(playerUnit, session, typeInd, count, runtime)
	return n
}

// BuyShopItemsByType510640 also returns the original entry's result word.
// Only completing the requested count returns that count to the C caller.
func (s *Server) BuyShopItemsByType510640(
	playerUnit *Object,
	session *TradeSession,
	typeInd uint16,
	count uint8,
	runtime ShopBuyRuntime5100C0,
) (int, uintptr) {
	allocation := s.tradeNative.sessions[session]
	if allocation == nil || count == 0 {
		return 0, 0
	}
	player, ok := shopPlayer5108D0(playerUnit)
	if !ok {
		return 0, 0
	}
	update := (*PlayerUpdateData)(playerUnit.UpdateData)
	startingGold := player.GoldVal
	purchasedCount := 0
	// A synchronous report can close the shop and recycle its address.
	for purchasedCount < int(count) && s.tradeNative.sessions[session] == allocation {
		var node *TradeItem
		for it := session.ShopItems; it != nil; it = it.Next {
			if it.Item != nil && it.Item.TypeInd == typeInd {
				node = it
				break
			}
		}
		if node == nil {
			return purchasedCount, 0
		}
		item := node.Item
		cost, ok := s.shopItemBuyCost50E3D0(session, item)
		if !ok {
			return purchasedCount, 0
		}
		if cost > startingGold {
			if runtime.ReportMissingGold != nil {
				if recipient, ok := shopPlayer5108D0(playerUnit); ok {
					status := runtime.ReportMissingGold(recipient, uint16(cost-startingGold))
					return purchasedCount, uintptr(int32(status))
				}
			}
			return purchasedCount, 0
		}
		if status, word := shopBuyLimitViolation5100C0(playerUnit, item, update, runtime); status != ShopBuyComplete5100C0 {
			return purchasedCount, word
		}

		purchased, persistent := runtime.shopPurchaseItem_510258(item)
		if purchased == nil {
			return purchasedCount, 0
		}
		if purchased.Pickup.Ptr != nil {
			if runtime.CallPickup == nil {
				return purchasedCount, 0
			}
			runtime.CallPickup(playerUnit, purchased)
		} else {
			if runtime.PutInventory == nil {
				return purchasedCount, 0
			}
			runtime.PutInventory(playerUnit, purchased)
		}
		if s.tradeNative.sessions[session] != allocation {
			return purchasedCount, 0
		}
		s.DecrementShopDefinitionNative510320(session, item)
		if !persistent {
			if !s.detachNativeTradeItem50E7A0(session, node, func(item *Object) {
				if runtime.SendItemRemoved != nil {
					if recipient := update.Player; recipient != nil {
						runtime.SendItemRemoved(recipient, item)
					}
				}
			}) {
				return purchasedCount, 0
			}
		}
		subtractShopGold4FA5D0(playerUnit, cost, runtime.ProtectGold)
		reportShopGold4D8870(update, playerUnit, runtime.ReportGold)
		purchasedCount++
	}
	if purchasedCount == int(count) {
		return purchasedCount, uintptr(purchasedCount)
	}
	return purchasedCount, 0
}

func (s *Server) findInventoryItemByNetCode5108D0(playerUnit *Object, netCode uint32) *Object {
	if playerUnit == nil {
		return nil
	}
	for item := playerUnit.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.NetCode == netCode {
			return item
		}
	}
	return nil
}

func shopPlayer5108D0(playerUnit *Object) (*Player, bool) {
	if playerUnit == nil || !playerUnit.Class().Has(object.ClassPlayer) || playerUnit.UpdateData == nil {
		return nil, false
	}
	update := (*PlayerUpdateData)(playerUnit.UpdateData)
	if update.Player == nil {
		return nil, false
	}
	return update.Player, true
}

// shopInventoryItemCost50E3D0 binds the complete native price engine to an
// active merchant session. Negative integer-indefinite results are rejected
// before conversion to the unsigned transaction protocol.
func (s *Server) shopInventoryItemCost50E3D0(
	session *TradeSession,
	item *Object,
	mode shopPriceMode50E3D0,
	repairCoefficient float32,
) (uint32, bool) {
	if session == nil || item == nil || session.ShopMode == 0 {
		return 0, false
	}
	cost, ok := shopItemCostNative50E3D0(
		session, item, mode, repairCoefficient, s.shopItemCostRuntime50E3D0(),
	)
	if !ok || cost < 0 {
		return 0, false
	}
	return uint32(cost), true
}

func (s *Server) shopSellCandidate5109C0(
	playerUnit *Object,
	netCode uint32,
	runtime ShopSellRuntime5109C0,
) (*PlayerUpdateData, *Object, ShopSellResult5109C0, uintptr) {
	_, ok := shopPlayer5108D0(playerUnit)
	if !ok {
		return nil, nil, ShopSellUnsupported5109C0, 0
	}
	update := playerUnit.UpdateDataPlayer()
	if playerUnit.InvFirstItem == nil {
		return update, nil, ShopSellNoItem5109C0, uintptr(s.Types.IndByID("Glyph"))
	}
	item := s.findInventoryItemByNetCode5108D0(playerUnit, netCode)
	if item == nil {
		return update, nil, ShopSellNoItem5109C0, uintptr(netCode)
	}
	result := ShopSellQuoted5109C0
	var rejection func(*Object)
	if runtime.ItemIsQuest != nil && runtime.ItemIsQuest(item) {
		result, rejection = ShopSellQuestItem5109C0, runtime.ReportCannotSellQuest
	} else if runtime.ItemIsGlyph != nil && runtime.ItemIsGlyph(item) {
		result, rejection = ShopSellGlyph5109C0, runtime.ReportCannotSellItem
	}
	if result != ShopSellQuoted5109C0 {
		if rejection != nil {
			rejection(playerUnit)
		}
		var word uintptr
		if runtime.PlayRejectSound != nil {
			word = runtime.PlayRejectSound(playerUnit)
		}
		return update, item, result, word
	}
	return update, item, result, 0
}

// QuoteShopSellNative5109C0 restores the C9/1C request and C9/1D response
// half of the original single-item sale.
func (s *Server) QuoteShopSellNative5109C0(
	playerUnit *Object,
	session *TradeSession,
	netCode uint16,
	runtime ShopSellRuntime5109C0,
) ShopSellResult5109C0 {
	result, _ := s.quoteShopSell5109C0(playerUnit, session, uint32(netCode), runtime, true)
	return result
}

// QuoteShopSellByCodeNative5109C0 returns the word from the original C
// entry, whose inventory lookup accepts the full DWORD net code.
func (s *Server) QuoteShopSellByCodeNative5109C0(
	playerUnit *Object, session *TradeSession, netCode uint32, runtime ShopSellRuntime5109C0,
) uintptr {
	_, word := s.quoteShopSell5109C0(playerUnit, session, netCode, runtime, false)
	return word
}

func (s *Server) quoteShopSell5109C0(
	playerUnit *Object, session *TradeSession, netCode uint32, runtime ShopSellRuntime5109C0, requireShop bool,
) (ShopSellResult5109C0, uintptr) {
	if requireShop && !s.IsTradeSessionNative(session) {
		return ShopSellUnsupported5109C0, 0
	}
	update, item, result, word := s.shopSellCandidate5109C0(playerUnit, netCode, runtime)
	if result == ShopSellNoItem5109C0 {
		return result, uintptr(netCode)
	}
	if result != ShopSellQuoted5109C0 {
		return result, word
	}
	if (requireShop && (!s.IsTradeSessionNative(session) || session.ShopMode == 0)) || runtime.SendQuote == nil || update.Player == nil {
		return ShopSellUnsupported5109C0, 0
	}
	price, ok := shopItemCostNative50E3D0(session, item, shopPriceSell50E3D0, 0, s.shopItemCostRuntime50E3D0())
	if !ok || (requireShop && price < 0) {
		return ShopSellUnsupported5109C0, 0
	}
	return ShopSellQuoted5109C0, uintptr(int32(runtime.SendQuote(update.Player, item, uint32(price))))
}

func (s *Server) SendShopSellQuoteNative5109C0(player *Player, item *Object, cost uint32) int {
	packet := BuildShopSellQuotePacket5109C0(item, cost)
	return s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
}

// SellShopItemNative510BE0 restores the C9/18 single-item completion path.
// GAME.EXE detaches and schedules deletion before adding and reporting gold;
// the same observable callback order is preserved here.
func (s *Server) SellShopItemNative510BE0(
	playerUnit *Object,
	session *TradeSession,
	netCode uint16,
	runtime ShopSellRuntime5109C0,
) ShopSellResult5109C0 {
	if !s.IsTradeSessionNative(session) {
		return ShopSellUnsupported5109C0
	}
	result, _ := s.SellShopItem510BE0(playerUnit, session, netCode, runtime)
	return result
}

// SellShopItem510BE0 carries the sound service's result on completion or
// rejection and the original scalar when the inventory lookup ends early.
func (s *Server) SellShopItem510BE0(
	playerUnit *Object,
	session *TradeSession,
	netCode uint16,
	runtime ShopSellRuntime5109C0,
) (ShopSellResult5109C0, uintptr) {
	update, item, result, word := s.shopSellCandidate5109C0(playerUnit, uint32(netCode), runtime)
	if result != ShopSellQuoted5109C0 {
		return result, word
	}
	if !s.IsTradeSessionNative(session) || runtime.DetachInventory == nil || runtime.DelayedDelete == nil {
		return ShopSellUnsupported5109C0, 0
	}
	if !s.settleShopSaleItem_510D5B(playerUnit, update, session, item, runtime) {
		return ShopSellUnsupported5109C0, 0
	}
	if runtime.PlaySellSound != nil {
		return ShopSellComplete5109C0, runtime.PlaySellSound(playerUnit)
	}
	return ShopSellComplete5109C0, 0
}

// GAME.EXE computes the final sale price after detaching and scheduling
// deletion at 00510CB5/00510D5B (PE32 offsets 0x110CB5/0x110D5B).
func (s *Server) settleShopSaleItem_510D5B(playerUnit *Object, reportUpdate *PlayerUpdateData, session *TradeSession, item *Object, runtime ShopSellRuntime5109C0) bool {
	allocation := s.tradeNative.sessions[session]
	cost, ok := s.shopInventoryItemCost50E3D0(session, item, shopPriceSell50E3D0, 0)
	if !ok {
		return false
	}
	// Keep the admitted price if a callback closes or reuses the session.
	// A live session prices the item after the detach and delayed deletion.
	runtime.DetachInventory(playerUnit, item)
	runtime.DelayedDelete(item)
	if allocation != nil && s.tradeNative.sessions[session] == allocation {
		if live, ok := s.shopInventoryItemCost50E3D0(session, item, shopPriceSell50E3D0, 0); ok {
			cost = live
		}
	}
	if player, ok := shopPlayer5108D0(playerUnit); ok {
		player.GoldVal += cost
		if runtime.ProtectGold != nil {
			runtime.ProtectGold(player.ProtPlayerGold, int32(cost))
		}
	}
	reportShopGold4D8870(reportUpdate, playerUnit, runtime.ReportGold)
	return true
}

// SellShopItemsByTypeNative510D10 restores the C9/19 bulk-sale path. GAME.EXE
// rescans the inventory from its head for each item, reports gold after every
// sale, and plays one pickup sound only after the requested count is complete.
// Unlike the single-item path, it does not apply the quest/glyph rejection
// callbacks; the client sends this request only for an already grouped type.
func (s *Server) SellShopItemsByTypeNative510D10(
	playerUnit *Object,
	session *TradeSession,
	typeInd uint16,
	count uint8,
	runtime ShopSellRuntime5109C0,
) int {
	if session == nil || !s.IsTradeSessionNative(session) || count == 0 {
		return 0
	}
	_, ok := shopPlayer5108D0(playerUnit)
	if !ok || runtime.DetachInventory == nil || runtime.DelayedDelete == nil {
		return 0
	}
	reportUpdate := (*PlayerUpdateData)(playerUnit.UpdateData)
	sold := 0
	for sold < int(count) {
		var item *Object
		for it := playerUnit.InvFirstItem; it != nil; it = it.InvNextItem {
			if it.TypeInd == typeInd {
				item = it
				break
			}
		}
		if item == nil || !s.settleShopSaleItem_510D5B(playerUnit, reportUpdate, session, item, runtime) {
			return sold
		}
		sold++
	}
	if runtime.PlaySellSound != nil {
		runtime.PlaySellSound(playerUnit)
	}
	return sold
}

func shopRepairWand5108D0(item *Object) *WandUseData {
	if !item.Class().Has(object.ClassWand) || uint32(item.SubClass())&0x047f0000 == 0 || item.UseData.Ptr == nil {
		return nil
	}
	return item.UseData.AsWand()
}

// QuoteShopRepairNative5108D0 restores the C9/1E request and C9/1F response
// for damaged items and rechargeable wands with missing charges.
func (s *Server) QuoteShopRepairNative5108D0(
	playerUnit *Object,
	session *TradeSession,
	netCode uint16,
	runtime ShopRepairRuntime5108D0,
) ShopRepairResult5108D0 {
	if !s.IsTradeSessionNative(session) {
		return ShopRepairUnsupported5108D0
	}
	result, _ := s.quoteShopRepair5108D0(playerUnit, session, uint32(netCode), runtime, true)
	return result
}

// QuoteShopRepairByCodeNative5108D0 returns the original entry's word.
// A nil session prices the repair without a merchant multiplier.
func (s *Server) QuoteShopRepairByCodeNative5108D0(
	playerUnit *Object, session *TradeSession, netCode uint32, runtime ShopRepairRuntime5108D0,
) uintptr {
	_, word := s.quoteShopRepair5108D0(playerUnit, session, netCode, runtime, false)
	return word
}

func (s *Server) quoteShopRepair5108D0(
	playerUnit *Object, session *TradeSession, netCode uint32, runtime ShopRepairRuntime5108D0, requireShop bool,
) (ShopRepairResult5108D0, uintptr) {
	player, ok := shopPlayer5108D0(playerUnit)
	if !ok {
		return ShopRepairUnsupported5108D0, 0
	}
	item := s.findInventoryItemByNetCode5108D0(playerUnit, netCode)
	if item == nil {
		return ShopRepairNoItem5108D0, 0
	}
	wand := shopRepairWand5108D0(item)
	needsCharge := wand != nil && wand.MaxCharge != 0 && wand.Charge < wand.MaxCharge
	health := item.HealthData
	if !needsCharge && (health == nil || health.Max == 0 || health.Cur == health.Max) {
		if runtime.PlayRejectSound != nil {
			return ShopRepairNotDamaged5108D0, runtime.PlayRejectSound(playerUnit)
		}
		return ShopRepairNotDamaged5108D0, 0
	}
	if (requireShop && session.ShopMode == 0) || runtime.SendQuote == nil {
		return ShopRepairUnsupported5108D0, 0
	}
	price, ok := shopItemCostNative50E3D0(session, item, shopPriceRepair50E3D0, runtime.RepairCoefficient, s.shopItemCostRuntime50E3D0())
	if !ok || (requireShop && price < 0) {
		return ShopRepairUnsupported5108D0, 0
	}
	return ShopRepairQuoted5108D0, uintptr(int32(runtime.SendQuote(player, item, uint32(price))))
}

func (s *Server) SendShopRepairQuoteNative5108D0(player *Player, item *Object, cost uint32) int {
	packet := BuildShopRepairQuotePacket5108D0(item, cost)
	return s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
}

// RepairShopItemNative510AE0 restores the C9/1A single-item completion path
// for durability and wand charges. Like GAME.EXE, it trusts the prior client
// quote for affordability, clamps gold at zero, then repairs and reports.
func (s *Server) RepairShopItemNative510AE0(
	playerUnit *Object,
	session *TradeSession,
	netCode uint16,
	runtime ShopRepairRuntime5108D0,
) ShopRepairResult5108D0 {
	if !s.IsTradeSessionNative(session) {
		return ShopRepairUnsupported5108D0
	}
	result, _ := s.RepairShopItem510AE0(playerUnit, session, netCode, runtime)
	return result
}

// RepairShopItem510AE0 returns the original scalar on an inventory miss
// and the sound service's result after a completed repair.
func (s *Server) RepairShopItem510AE0(
	playerUnit *Object,
	session *TradeSession,
	netCode uint16,
	runtime ShopRepairRuntime5108D0,
) (ShopRepairResult5108D0, uintptr) {
	player, ok := shopPlayer5108D0(playerUnit)
	if !ok {
		return ShopRepairUnsupported5108D0, 0
	}
	if playerUnit.InvFirstItem == nil {
		return ShopRepairNoItem5108D0, uintptr(player.GoldVal)
	}
	item := s.findInventoryItemByNetCode5108D0(playerUnit, uint32(netCode))
	if item == nil {
		return ShopRepairNoItem5108D0, uintptr(netCode)
	}
	if !s.IsTradeSessionNative(session) || item.HealthData == nil || item.HealthData.Max == 0 || runtime.SetHealth == nil {
		return ShopRepairUnsupported5108D0, 0
	}
	update := playerUnit.UpdateDataPlayer()
	cost, ok := s.shopInventoryItemCost50E3D0(session, item, shopPriceRepair50E3D0, runtime.RepairCoefficient)
	if !ok {
		return ShopRepairUnsupported5108D0, 0
	}
	subtractShopGold4FA5D0(playerUnit, cost, runtime.ProtectGold)
	runtime.restoreShopItemCondition_510B44(item, update)
	reportShopGold4D8870(update, playerUnit, runtime.ReportGold)
	if runtime.PlayRepairSound != nil {
		return ShopRepairComplete5108D0, runtime.PlayRepairSound(playerUnit)
	}
	return ShopRepairComplete5108D0, 0
}

// GAME.EXE 00510B44, PE32 file offset 0x110B44. Restore durability and
// recharge eligible wands at this point in the paid repair.
func (runtime *ShopRepairRuntime5108D0) restoreShopItemCondition_510B44(item *Object, update *PlayerUpdateData) {
	if health := item.HealthData; health != nil {
		runtime.SetHealth(item, health.Max)
		if runtime.ReportHealth != nil && update.Player != nil {
			runtime.ReportHealth(update.Player, item)
		}
	}
	if wand := shopRepairWand5108D0(item); wand != nil && ObeliskRechargeItem53C520(item, 100) {
		if runtime.ReportCharges != nil && update.Player != nil {
			runtime.ReportCharges(update.Player, item, wand.Charge, wand.MaxCharge)
		}
	}
}

func (s *Server) shopItemBuyCost50E3D0(session *TradeSession, item *Object) (uint32, bool) {
	if session == nil || item == nil || session.ShopMode == 0 {
		return 0, false
	}
	cost32, ok := shopItemCostNative50E3D0(
		session, item, shopPriceBuy50E3D0, 0, s.shopItemCostRuntime50E3D0(),
	)
	if !ok {
		return 0, false
	}
	return uint32(cost32), true
}

func (s *Server) shopDefinitionModifiers50E970(def *ShopkeeperItemDefinition) ([4]*ModifierEff, bool) {
	var modifiers [4]*ModifierEff
	for i, slot := range def.ModifierSlots {
		id, present, valid := DecodeShopkeeperModifierID(slot)
		if !valid {
			return modifiers, false
		}
		if !present {
			continue
		}
		modifier := s.Modif.ModifierEffectByIndex_413330(id)
		if modifier == nil {
			return modifiers, false
		}
		modifiers[i] = modifier
	}
	return modifiers, true
}

// LoadRegularShopItemsNative50E970 restores the complete regular-game branch
// of 0050E970: fixed map definitions, native modifier pointers, reward-book
// parameters, full pricing, and category sorting. Quest's generated reward
// inventory is restored separately by LoadQuestShopItemsNative50E970.
func (s *Server) LoadRegularShopItemsNative50E970(
	session *TradeSession,
	runtime ShopItemLoadRuntime50E970,
) (loaded int, complete bool) {
	if session == nil || !s.IsTradeSessionNative(session) {
		return 0, false
	}
	merchant := session.FirstTrader
	if merchant != nil && merchant.Class().Has(object.ClassPlayer) {
		merchant = session.SecondTrader
	}
	if merchant == nil || merchant.InitData == nil {
		return 0, false
	}
	idata := merchant.InitDataShopkeeper()
	count := int(idata.Count)
	complete = true
	if count > len(idata.Items) {
		count = len(idata.Items)
		complete = false
	}
	for i := 0; i < count; i++ {
		def := &idata.Items[i]
		for j := 0; j < int(def.Count); j++ {
			item := s.NewObjectByTypeInd(int(def.TypeInd))
			if item == nil {
				complete = false
				continue
			}
			if item.Class().HasAny(shopModifierClassMask50E3D0) {
				modifiers, ok := s.shopDefinitionModifiers50E970(def)
				if !ok {
					s.Objs.FreeObject(item)
					complete = false
					continue
				}
				s.ApplyModifierAttrs4E4990(item, &ModifierInitData{Modifiers: modifiers})
			}
			if runtime.ConfigureParam != nil {
				if !runtime.ConfigureParam(item, def.Param) {
					s.Objs.FreeObject(item)
					complete = false
					continue
				}
			} else if def.Param != 0 {
				s.Objs.FreeObject(item)
				complete = false
				continue
			}
			if s.AddShopItemNative50EE00(session, item) == nil {
				s.Objs.FreeObject(item)
				complete = false
				continue
			}
			loaded++
		}
	}
	return loaded, complete
}

// BuildShopItemPacket50F2B0 constructs the exact 18-byte C9/08 merchant-item
// packet with type, object net code, cost, zero-extended current health and
// four modifier IDs (FF for an empty slot).
func BuildShopItemPacket50F2B0(item *Object, cost uint32) [ShopItemPacketSize50F2B0]byte {
	var packet [ShopItemPacketSize50F2B0]byte
	packet[0] = byte(netmsg.MSG_TRADE)
	packet[1] = 0x08
	if item == nil {
		for i := 14; i < len(packet); i++ {
			packet[i] = 0xff
		}
		return packet
	}
	binary.LittleEndian.PutUint16(packet[2:4], item.TypeInd)
	binary.LittleEndian.PutUint16(packet[4:6], uint16(item.NetCode))
	binary.LittleEndian.PutUint32(packet[6:10], cost)
	if health := item.HealthData; health != nil {
		binary.LittleEndian.PutUint32(packet[10:14], uint32(health.Cur))
	}
	for i := 14; i < len(packet); i++ {
		packet[i] = 0xff
	}
	if item.Class().HasAny(shopModifierClassMask50E3D0) && item.InitData != nil {
		for i, modifier := range item.InitDataModifier().Modifiers {
			if modifier != nil {
				packet[14+i] = byte(modifier.Index())
			}
		}
	}
	return packet
}

func (s *Server) SendShopItemNative50F2B0(recipient *Object, node *TradeItem) int {
	packet := BuildShopItemPacket50F2B0(node.Item, node.Cost)
	update := (*PlayerUpdateData)(recipient.UpdateData)
	return s.QueueSequencedImportantPacket_4E5390(int(update.Player.PlayerInd), packet[:], nil, 1)
}

// SendShopItemsNative50F280 sends the linked stock in order. The original
// returns the session address for empty stock and the last queue result
// otherwise.
func (s *Server) SendShopItemsNative50F280(recipient *Object, session *TradeSession) uintptr {
	result := uintptr(unsafe.Pointer(session))
	owner := s.tradeNative.sessions[session]
	for node := session.ShopItems; node != nil; node = node.Next {
		result = uintptr(uint32(s.SendShopItemNative50F2B0(recipient, node)))
		// Queue pressure can synchronously disconnect a player and release the
		// session. Its allocation may already have been reused.
		if owner != nil && s.tradeNative.sessions[session] != owner {
			break
		}
	}
	return result
}

func BuildShopItemRemovePacket50E820(item *Object) [ShopItemRemovePacketSize50E820]byte {
	var packet [ShopItemRemovePacketSize50E820]byte
	packet[0] = byte(netmsg.MSG_TRADE)
	packet[1] = 0x09
	if item != nil {
		binary.LittleEndian.PutUint16(packet[2:4], uint16(item.NetCode))
	}
	return packet
}

func BuildShopMissingGoldPacket5104F0(amount uint16) [ShopMissingGoldPacketSize5104F0]byte {
	var packet [ShopMissingGoldPacketSize5104F0]byte
	packet[0] = byte(netmsg.MSG_TRADE)
	packet[1] = 0x1b
	binary.LittleEndian.PutUint16(packet[2:4], amount)
	return packet
}

func BuildShopGoldReportPacket4D8870(gold uint32) [ShopGoldReportPacketSize4D8870]byte {
	var packet [ShopGoldReportPacketSize4D8870]byte
	packet[0] = byte(netmsg.MSG_REPORT_GOLD)
	binary.LittleEndian.PutUint32(packet[1:5], gold)
	return packet
}

func BuildShopSellQuotePacket5109C0(item *Object, cost uint32) [ShopSellQuotePacketSize5109C0]byte {
	var packet [ShopSellQuotePacketSize5109C0]byte
	packet[0] = byte(netmsg.MSG_TRADE)
	packet[1] = 0x1d
	if item != nil {
		binary.LittleEndian.PutUint16(packet[2:4], uint16(item.NetCode))
	}
	binary.LittleEndian.PutUint32(packet[4:8], cost)
	return packet
}

func BuildShopRepairQuotePacket5108D0(item *Object, cost uint32) [ShopRepairQuotePacketSize5108D0]byte {
	var packet [ShopRepairQuotePacketSize5108D0]byte
	packet[0] = byte(netmsg.MSG_TRADE)
	packet[1] = 0x1f
	if item != nil {
		binary.LittleEndian.PutUint16(packet[2:4], uint16(item.NetCode))
	}
	binary.LittleEndian.PutUint32(packet[4:8], cost)
	return packet
}

func BuildShopItemHealthPacket4D87A0(item *Object) [ShopItemHealthPacketSize4D87A0]byte {
	var packet [ShopItemHealthPacketSize4D87A0]byte
	packet[0] = byte(netmsg.MSG_REPORT_ITEM_HEALTH)
	if item == nil {
		return packet
	}
	binary.LittleEndian.PutUint16(packet[1:3], uint16(item.NetCode))
	if health := item.HealthData; health != nil {
		binary.LittleEndian.PutUint16(packet[3:5], health.Cur)
		binary.LittleEndian.PutUint16(packet[5:7], health.Max)
	}
	return packet
}

func shopObjectNameKey4E39F0(objectID, typeID string) string {
	id := objectID
	if id == "" {
		id = typeID
	}
	if i := strings.LastIndexByte(id, ':'); i >= 0 {
		id = id[i+1:]
	}
	return "NPC:" + strings.ReplaceAll(id, "_", "")
}

// ShopObjectName4E39F0 reproduces the original object database display-name
// lookup without passing a native-width Object pointer through the PE32 helper.
func (s *Server) ShopObjectName4E39F0(obj *Object) string {
	if obj == nil {
		return ""
	}
	typeID := ""
	if typ := s.Types.ByInd(int(obj.TypeInd)); typ != nil {
		typeID = typ.ID()
	}
	key := shopObjectNameKey4E39F0(obj.ID(), typeID)
	return s.Strings().GetStringInFile(strman.ID(key), "C:\\NoxPost\\src\\Server\\DBase\\objdb.c")
}

func (s *Server) SendShopStartNative50F0F0(session *TradeSession) int {
	merchant, recipient := session.FirstTrader, session.SecondTrader
	if merchant.Class().Has(object.ClassPlayer) {
		merchant, recipient = recipient, merchant
	}
	data := merchant.InitDataShopkeeper()
	packet := BuildShopStartPacket50F0F0(merchant.TypeInd, s.ShopObjectName4E39F0(merchant), data.ShopText[:])
	update := (*PlayerUpdateData)(recipient.UpdateData)
	return s.QueueSequencedImportantPacket_4E5390(int(update.Player.PlayerInd), packet[:], nil, 1)
}

// BuildShopStartPacket50F0F0 constructs the original 86-byte C9/0D packet:
// merchant type, 24 UTF-16LE name code units plus terminator, and a bounded
// 32-byte shop-text C string.
func BuildShopStartPacket50F0F0(typeInd uint16, name string, shopText []byte) [ShopStartPacketSize50F0F0]byte {
	var packet [ShopStartPacketSize50F0F0]byte
	packet[0] = byte(netmsg.MSG_TRADE)
	packet[1] = 0x0d
	binary.LittleEndian.PutUint16(packet[2:4], typeInd)
	name16 := utf16.Encode([]rune(name))
	if len(name16) > 24 {
		name16 = name16[:24]
	}
	for i, ch := range name16 {
		binary.LittleEndian.PutUint16(packet[4+2*i:6+2*i], ch)
	}
	// packet[52:54] remains the explicit UTF-16 terminator.
	for i, ch := range shopText {
		if i >= 31 || ch == 0 {
			break
		}
		packet[54+i] = ch
	}
	return packet
}
