package server

import (
	"encoding/binary"
	"slices"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
)

const (
	TradeP2PStartPacketSize50F1A0   = 52
	TradeP2PClosePacketSize50F450   = 2
	TradeP2PStatusPacketSize50F720  = 3
	TradeP2PBalancePacketSize50FA00 = 14
	TradeP2PItemPacketSize50FAE0    = 15
	TradeP2PRemovePacketSize50FF90  = 4
)

type TradeP2PStartResult50EF10 uint8

func (s *Server) SendTradeStartNative50F1A0(recipient *Object, session *TradeSession) int {
	packet := s.tradeStartPacket50F1A0(recipient, session)
	update := (*PlayerUpdateData)(recipient.UpdateData)
	return s.QueueSequencedImportantPacket_4E5390(int(update.Player.PlayerInd), packet[:], nil, 1)
}

func (s *Server) tradeStartPacket50F1A0(recipient *Object, session *TradeSession) [TradeP2PStartPacketSize50F1A0]byte {
	other := session.SecondTrader
	if recipient != session.FirstTrader {
		other = session.FirstTrader
	}
	var name string
	if other.Class().Has(object.ClassPlayer) {
		name = other.UpdateDataPlayer().Player.Name()
	} else {
		// Both original object-name branches resolve the second participant.
		name = s.LocalizedObjectDisplayName_4E39F0(session.SecondTrader)
	}
	return BuildTradeP2PStartPacket50F1A0(name)
}

const (
	TradeP2PStartInvalid50EF10 TradeP2PStartResult50EF10 = iota
	TradeP2PStartStarterBusy50EF10
	TradeP2PStartOtherBusy50EF10
	TradeP2PStartComplete50EF10
	TradeP2PStartSamePartner50EF10
)

// TradeP2PRuntime50F3A0 contains the object-bearing services around the
// native player-to-player transaction. The session and list nodes themselves
// remain owned by Server's native-width trade registry.
type TradeP2PRuntime50F3A0 struct {
	Send         func(*Player, []byte)
	SendClose    func(*Player, []byte)
	PutInventory func(player, item *Object)
	AddGold      func(player *Object, amount uint32)
}

// BuildTradeP2PStartPacket50F1A0 constructs the original C9/0C packet. The
// peer name occupies 24 UTF-16LE code units followed by the fixed terminator.
func BuildTradeP2PStartPacket50F1A0(name string) [TradeP2PStartPacketSize50F1A0]byte {
	var packet [TradeP2PStartPacketSize50F1A0]byte
	packet[0] = byte(netmsg.MSG_TRADE)
	packet[1] = 0x0c
	name16 := utf16.Encode([]rune(name))
	if len(name16) > 24 {
		name16 = name16[:24]
	}
	for i, ch := range name16 {
		binary.LittleEndian.PutUint16(packet[2+2*i:4+2*i], ch)
	}
	return packet
}

func BuildTradeP2PClosePacket50F450() [TradeP2PClosePacketSize50F450]byte {
	return [TradeP2PClosePacketSize50F450]byte{byte(netmsg.MSG_TRADE), 0x01}
}

func BuildTradeContinuePacket50F6E0() [2]byte {
	return [2]byte{byte(netmsg.MSG_TRADE), 0x07}
}

func BuildTradeP2PStatusPacket50F720(session *TradeSession, recipient *Object) [TradeP2PStatusPacketSize50F720]byte {
	packet := [TradeP2PStatusPacketSize50F720]byte{byte(netmsg.MSG_TRADE), 0x03, 0}
	if session == nil {
		return packet
	}
	if session.FirstAccepted != 0 {
		packet[2] = 1
		if session.FirstTrader != recipient {
			packet[2] = 2
		}
	}
	if session.SecondAccepted != 0 {
		if session.SecondTrader == recipient {
			packet[2] |= 1
		} else {
			packet[2] |= 2
		}
	}
	return packet
}

func tradeP2PGoldAmount50FA00(obj *Object) uint32 {
	if obj == nil || obj.InitData == nil {
		return 0
	}
	return obj.InitDataGold().Amount
}

func BuildTradeP2PBalancePacket50FA00(session *TradeSession, recipient *Object) [TradeP2PBalancePacketSize50FA00]byte {
	packet := [TradeP2PBalancePacketSize50FA00]byte{byte(netmsg.MSG_TRADE), 0x06}
	if session == nil {
		return packet
	}
	if session.FirstTrader == recipient {
		binary.LittleEndian.PutUint32(packet[2:6], tradeP2PGoldAmount50FA00(session.FirstGoldOffer))
		if !session.SecondTrader.Class().Has(object.ClassPlayer) {
			binary.LittleEndian.PutUint32(packet[6:10], session.SecondOfferTotal-session.FirstOfferTotal)
		}
		binary.LittleEndian.PutUint32(packet[10:14], tradeP2PGoldAmount50FA00(session.SecondGoldOffer))
	} else if session.SecondTrader == recipient {
		binary.LittleEndian.PutUint32(packet[2:6], tradeP2PGoldAmount50FA00(session.SecondGoldOffer))
		if !session.FirstTrader.Class().Has(object.ClassPlayer) {
			binary.LittleEndian.PutUint32(packet[6:10], session.FirstOfferTotal-session.SecondOfferTotal)
		}
		binary.LittleEndian.PutUint32(packet[10:14], tradeP2PGoldAmount50FA00(session.FirstGoldOffer))
	}
	return packet
}

func BuildTradeP2PItemPacket50FAE0(recipient, offeringPlayer, item *Object, cost uint32) [TradeP2PItemPacketSize50FAE0]byte {
	packet := [TradeP2PItemPacketSize50FAE0]byte{byte(netmsg.MSG_TRADE), 0x04}
	if recipient == offeringPlayer {
		packet[2] = 1
	}
	for i := 11; i < len(packet); i++ {
		packet[i] = 0xff
	}
	if item == nil {
		return packet
	}
	binary.LittleEndian.PutUint16(packet[3:5], item.TypeInd)
	binary.LittleEndian.PutUint16(packet[5:7], uint16(item.NetCode))
	binary.LittleEndian.PutUint32(packet[7:11], cost)
	if item.Class().HasAny(shopModifierClassMask50E3D0) && item.InitData != nil {
		for i, modifier := range item.InitDataModifier().Modifiers {
			if modifier != nil {
				packet[11+i] = byte(modifier.Index())
			}
		}
	}
	return packet
}

func BuildTradeP2PRemovePacket50FF90(item *Object) [TradeP2PRemovePacketSize50FF90]byte {
	packet := [TradeP2PRemovePacketSize50FF90]byte{byte(netmsg.MSG_TRADE), 0x05}
	if item != nil {
		binary.LittleEndian.PutUint16(packet[2:4], uint16(item.NetCode))
	}
	return packet
}

func tradeP2PPlayer50EF10(unit *Object) (*PlayerUpdateData, *Player, bool) {
	if unit == nil || !unit.Class().Has(object.ClassPlayer) || unit.UpdateData == nil {
		return nil, nil, false
	}
	update := (*PlayerUpdateData)(unit.UpdateData)
	if update.Player == nil {
		return nil, nil, false
	}
	return update, update.Player, true
}

// StartP2PTradeNative50EF10 restores the player/player branch of 0050EF10.
// It records native Object pointers in both PlayerUpdateData records and sends
// each participant the other player's approved name.
func (s *Server) StartP2PTradeNative50EF10(
	starter, other *Object,
	frame uint32,
	send func(*Player, []byte),
) (*TradeSession, TradeP2PStartResult50EF10) {
	if starter == other || !starter.Class().Has(object.ClassPlayer) || !other.Class().Has(object.ClassPlayer) {
		return nil, TradeP2PStartInvalid50EF10
	}
	var sendStart func(*Object, *TradeSession)
	if send != nil {
		sendStart = func(recipient *Object, session *TradeSession) {
			packet := s.tradeStartPacket50F1A0(recipient, session)
			send(recipient.UpdateDataPlayer().Player, packet[:])
		}
	}
	return s.startTradeNative50EF10(starter, other, frame, nil, sendStart)
}

// StartTradeNative50EF10 starts the selected shop or trade, queues its stock,
// and applies the caller's movement rule after the packets have been sent.
func (s *Server) StartTradeNative50EF10(
	starter, other *Object,
	frame uint32,
	openShop func(player, merchant *Object) *TradeSession,
	freezeShopPlayer func(*Object),
) (*TradeSession, TradeP2PStartResult50EF10) {
	session, result := s.startTradeNative50EF10(starter, other, frame, openShop, func(recipient *Object, session *TradeSession) {
		if session.ShopMode != 0 {
			s.SendShopStartNative50F0F0(session)
		} else {
			s.SendTradeStartNative50F1A0(recipient, session)
		}
	})
	if session == nil || session.ShopMode == 0 {
		return session, result
	}
	owner := s.tradeNative.sessions[session]
	player := session.FirstTrader
	if !player.Class().Has(object.ClassPlayer) {
		player = session.SecondTrader
	}
	s.SendShopItemsNative50F280(player, session)
	if s.tradeNative.sessions[session] != owner {
		return nil, result
	}
	if session.ShopMode != 0 && freezeShopPlayer != nil {
		freezeShopPlayer(player)
		if s.tradeNative.sessions[session] != owner {
			return nil, result
		}
	}
	return session, result
}

func (s *Server) startTradeNative50EF10(
	starter, other *Object,
	frame uint32,
	openShop func(player, merchant *Object) *TradeSession,
	sendStart func(*Object, *TradeSession),
) (*TradeSession, TradeP2PStartResult50EF10) {
	if starter == nil || other == nil {
		return nil, TradeP2PStartInvalid50EF10
	}
	starterPlayer, otherPlayer := starter.Class().Has(object.ClassPlayer), other.Class().Has(object.ClassPlayer)
	starterUpdate, _, _ := tradeP2PPlayer50EF10(starter)
	otherUpdate, _, _ := tradeP2PPlayer50EF10(other)
	if starterPlayer && starterUpdate == nil || otherPlayer && otherUpdate == nil {
		return nil, TradeP2PStartInvalid50EF10
	}
	if starterUpdate != nil && starterUpdate.TradeSession != nil {
		active := starterUpdate.TradeSession
		// The original start routine quietly ignores another request for the
		// participant already attached to this session. Only a different
		// target produces StarterAlreadyTrading feedback.
		// On PE32, an existing slot can also refer to a legacy pool session.
		if (s.IsTradeSessionNative(active) || unsafe.Sizeof(uintptr(0)) == 4) && active.SecondTrader == other {
			return nil, TradeP2PStartSamePartner50EF10
		}
		return nil, TradeP2PStartStarterBusy50EF10
	}
	if otherUpdate != nil && otherUpdate.TradeSession != nil {
		return nil, TradeP2PStartOtherBusy50EF10
	}

	var session *TradeSession
	if starterPlayer != otherPlayer {
		if openShop == nil {
			return nil, TradeP2PStartInvalid50EF10
		}
		player, merchant := starter, other
		if otherPlayer {
			player, merchant = other, starter
		}
		session = openShop(player, merchant)
	} else {
		session = s.NewTradeSessionNative50E870()
		session.FirstTrader, session.SecondTrader = starter, other
	}
	owner := s.tradeNative.sessions[session]
	if owner == nil {
		return nil, TradeP2PStartInvalid50EF10
	}
	session.Active = 1
	session.StartFrame = frame
	if starterUpdate != nil {
		starterUpdate.TradeSession = session
	}
	if otherUpdate != nil {
		otherUpdate.TradeSession = session
	}
	if sendStart != nil {
		for _, unit := range [...]*Object{starter, other} {
			if !unit.Class().Has(object.ClassPlayer) {
				continue
			}
			sendStart(unit, session)
			if s.tradeNative.sessions[session] != owner {
				return nil, TradeP2PStartComplete50EF10
			}
		}
	}
	return session, TradeP2PStartComplete50EF10
}

func (s *Server) nativeP2PSession50F3A0(session *TradeSession) (*nativeTradeSessionAllocation, bool) {
	if session == nil || s.tradeNative.sessions == nil {
		return nil, false
	}
	state, ok := s.tradeNative.sessions[session]
	if !ok || session.ShopMode != 0 {
		return nil, false
	}
	return state, true
}

func tradeP2PSend50F3A0(runtime TradeP2PRuntime50F3A0, unit *Object, packet []byte) {
	if runtime.Send == nil {
		return
	}
	_, player, ok := tradeP2PPlayer50EF10(unit)
	if ok {
		runtime.Send(player, packet)
	}
}

func tradeP2PSendClose50F450(runtime TradeP2PRuntime50F3A0, unit *Object, packet []byte) {
	if runtime.SendClose == nil {
		return
	}
	_, player, ok := tradeP2PPlayer50EF10(unit)
	if ok {
		runtime.SendClose(player, packet)
	}
}

func tradeP2PClearPlayer50F490(session *TradeSession, unit *Object) {
	if update, _, ok := tradeP2PPlayer50EF10(unit); ok && update.TradeSession == session {
		update.TradeSession = nil
	}
}

func tradeP2PReturnList50F3A0(owner *Object, head *TradeItem, runtime TradeP2PRuntime50F3A0) {
	if runtime.PutInventory == nil {
		return
	}
	for node := head; node != nil; node = node.Next {
		if node.Item != nil {
			runtime.PutInventory(owner, node.Item)
		}
	}
}

func tradeP2PAddGold50F3A0(owner, gold *Object, runtime TradeP2PRuntime50F3A0) {
	amount := tradeP2PGoldAmount50FA00(gold)
	if amount != 0 && runtime.AddGold != nil {
		runtime.AddGold(owner, amount)
	}
}

// CancelP2PTradeNative50F3A0 returns both offer lists, restores any private
// Gold amounts, clears both player links, emits C9/01, and releases the native
// session. Ownership is checked before any session field is dereferenced.
func (s *Server) CancelP2PTradeNative50F3A0(session *TradeSession, runtime TradeP2PRuntime50F3A0) bool {
	state, ok := s.nativeP2PSession50F3A0(session)
	if !ok {
		return false
	}
	tradeP2PReturnList50F3A0(session.FirstTrader, session.FirstOffer, runtime)
	tradeP2PAddGold50F3A0(session.FirstTrader, session.FirstGoldOffer, runtime)
	tradeP2PReturnList50F3A0(session.SecondTrader, session.SecondOffer, runtime)
	tradeP2PAddGold50F3A0(session.SecondTrader, session.SecondGoldOffer, runtime)
	return s.closeTradeNative50F3A0(session, state, runtime)
}

func (s *Server) closeTradeNative50F3A0(session *TradeSession, state *nativeTradeSessionAllocation, runtime TradeP2PRuntime50F3A0) bool {
	if s.tradeNative.sessions[session] != state {
		return false
	}
	closePacket := BuildTradeP2PClosePacket50F450()
	for _, participant := range [...]*Object{session.FirstTrader, session.SecondTrader} {
		tradeP2PSendClose50F450(runtime, participant, closePacket[:])
		if s.tradeNative.sessions[session] != state {
			return false
		}
	}
	tradeP2PClearPlayer50F490(session, session.FirstTrader)
	tradeP2PClearPlayer50F490(session, session.SecondTrader)
	session.Active = 0
	return s.ReleaseTradeSessionNative510000(session)
}

// TradeOfferItemAllowed50FD60 applies the four-type offer limit. A plain
// item may reuse an existing type even when all four slots are occupied.
func TradeOfferItemAllowed50FD60(head *TradeItem, item *Object) bool {
	if item == nil {
		return false
	}
	var types [4]uint16
	unique := 0
	for node := head; node != nil; node = node.Next {
		if node.Item == nil || node.Item.TypeInd == 0 {
			continue
		}
		typeInd := node.Item.TypeInd
		if slices.Contains(types[:unique], typeInd) {
			continue
		}
		if unique == len(types) {
			return false
		}
		types[unique] = typeInd
		unique++
	}
	return unique < len(types) ||
		(slices.Contains(types[:], item.TypeInd) && !item.Class().HasAny(shopModifierClassMask50E3D0))
}

func resetTradeOfferApproval(session *TradeSession) {
	session.FirstAccepted, session.SecondAccepted = 0, 0
	firstPlayer := session.FirstTrader.Class().Has(object.ClassPlayer)
	if !firstPlayer && session.FirstOfferTotal <= session.SecondOfferTotal {
		session.FirstAccepted = 1
	}
	if firstPlayer && !session.SecondTrader.Class().Has(object.ClassPlayer) && session.SecondOfferTotal <= session.FirstOfferTotal {
		session.SecondAccepted = 1
	}
}

func (s *Server) notifyTradeOfferChange(session *TradeSession, state *nativeTradeSessionAllocation, runtime TradeP2PRuntime50F3A0, update func(*Object) []byte) bool {
	for _, recipient := range [...]*Object{session.FirstTrader, session.SecondTrader} {
		balance := BuildTradeP2PBalancePacket50FA00(session, recipient)
		tradeP2PSend50F3A0(runtime, recipient, balance[:])
		if s.tradeNative.sessions[session] != state {
			return false
		}
		tradeP2PSend50F3A0(runtime, recipient, update(recipient))
		if s.tradeNative.sessions[session] != state {
			return false
		}
		status := BuildTradeP2PStatusPacket50F720(session, recipient)
		tradeP2PSend50F3A0(runtime, recipient, status[:])
		if s.tradeNative.sessions[session] != state {
			return false
		}
	}
	return true
}

// AddP2PTradeOfferNative50F820 links an inventory Object into the correct
// native P2P offer list. The decoder detaches the item after a successful add.
func (s *Server) AddP2PTradeOfferNative50F820(
	session *TradeSession,
	offeringPlayer, item *Object,
	runtime TradeP2PRuntime50F3A0,
) bool {
	if _, ok := s.nativeP2PSession50F3A0(session); !ok {
		return false
	}
	return s.AddTradeOfferNative50F820(session, offeringPlayer, item, runtime, nil)
}

// AddTradeOfferNative50F820 adds the offered Object, updates approval after
// pricing, and queues the balance, item and status packets for each player.
func (s *Server) AddTradeOfferNative50F820(
	session *TradeSession,
	offeringPlayer, item *Object,
	runtime TradeP2PRuntime50F3A0,
	reprice func(*TradeSession),
) bool {
	state := s.tradeNative.sessions[session]
	if state == nil || offeringPlayer == nil || item == nil {
		return false
	}
	var head **TradeItem
	switch offeringPlayer {
	case session.FirstTrader:
		head = &session.FirstOffer
	case session.SecondTrader:
		head = &session.SecondOffer
	default:
		return false
	}
	if !TradeOfferItemAllowed50FD60(*head, item) {
		return false
	}
	price, ok := shopItemCostNative50E3D0(session, item, shopPriceBuy50E3D0, 0, s.shopItemCostRuntime50E3D0())
	if !ok {
		return false
	}
	cost := uint32(price)
	node, freeNode := serverNativeNew(s.tradeNative.highAddresses, TradeItem{})
	node.Item, node.Cost, node.Next = item, cost, *head
	if node.Next != nil {
		node.Next.Prev = node
	}
	*head = node
	state.items[node] = nativeTradeItemAllocation{freeNode: freeNode}
	if reprice != nil {
		reprice(session)
		if s.tradeNative.sessions[session] != state {
			return false
		}
	}
	resetTradeOfferApproval(session)
	return s.notifyTradeOfferChange(session, state, runtime, func(recipient *Object) []byte {
		packet := BuildTradeP2PItemPacket50FAE0(recipient, offeringPlayer, item, cost)
		return packet[:]
	})
}

func tradeP2PFindOffer50FFE0(head *TradeItem, netCode uint32) *TradeItem {
	for node := head; node != nil; node = node.Next {
		if node.Item != nil && node.Item.NetCode == netCode {
			return node
		}
	}
	return nil
}

// RemoveP2PTradeOfferNative50FE20 returns the selected Object to its original
// participant and broadcasts the exact balance/remove/status packet sequence.
func (s *Server) RemoveP2PTradeOfferNative50FE20(
	session *TradeSession,
	netCode uint32,
	runtime TradeP2PRuntime50F3A0,
) bool {
	if _, ok := s.nativeP2PSession50F3A0(session); !ok {
		return false
	}
	return s.RemoveTradeOfferNative50FE20(session, netCode, runtime, nil)
}

// RemoveTradeOfferNative50FE20 returns the first matching offer to inventory
// or stock. It reprices the remaining offers before sending the removal.
func (s *Server) RemoveTradeOfferNative50FE20(session *TradeSession, netCode uint32, runtime TradeP2PRuntime50F3A0, reprice func(*TradeSession)) bool {
	state := s.tradeNative.sessions[session]
	if state == nil {
		return false
	}
	head, owner := &session.FirstOffer, session.FirstTrader
	node := tradeP2PFindOffer50FFE0(*head, netCode)
	if node == nil {
		head, owner = &session.SecondOffer, session.SecondTrader
		node = tradeP2PFindOffer50FFE0(*head, netCode)
	}
	if _, live := state.items[node]; !live || owner == nil {
		return false
	}
	item := node.Item
	s.transferTradeItem50F790(session, owner, item, runtime)
	if s.tradeNative.sessions[session] != state {
		return false
	}
	allocation, live := state.items[node]
	if !live {
		return false
	}
	if node.Next != nil {
		node.Next.Prev = node.Prev
	}
	if node.Prev != nil {
		node.Prev.Next = node.Next
	}
	if *head == node {
		*head = node.Next
	}
	// The node stays allocated through the removal notifications. If a
	// callback releases the session, its allocation owns the cleanup.
	defer func() {
		if s.tradeNative.sessions[session] == state {
			delete(state.items, node)
			allocation.release(false)
		}
	}()
	if reprice != nil {
		reprice(session)
		if s.tradeNative.sessions[session] != state {
			return false
		}
	}
	resetTradeOfferApproval(session)
	return s.notifyTradeOfferChange(session, state, runtime, func(*Object) []byte {
		packet := BuildTradeP2PRemovePacket50FF90(item)
		return packet[:]
	})
}

func (s *Server) transferTradeItem50F790(session *TradeSession, recipient, item *Object, runtime TradeP2PRuntime50F3A0) {
	if recipient.Class().Has(object.ClassPlayer) {
		if runtime.PutInventory != nil && item != nil {
			runtime.PutInventory(recipient, item)
		}
		return
	}
	if stock := s.AddShopItemNative50EE00(session, item); stock != nil {
		player := session.FirstTrader
		if !player.Class().Has(object.ClassPlayer) {
			player = session.SecondTrader
		}
		if _, _, ok := tradeP2PPlayer50EF10(player); ok {
			s.SendShopItemNative50F2B0(player, stock)
		}
	}
}

// TransferTradeOfferNative50F790 moves the items while retaining the offer
// nodes. The accepting transaction releases both chains after paying Gold.
func (s *Server) TransferTradeOfferNative50F790(session *TradeSession, recipient *Object, head *TradeItem, runtime TradeP2PRuntime50F3A0) bool {
	state := s.tradeNative.sessions[session]
	if state == nil || recipient == nil {
		return false
	}
	for node := head; node != nil; node = node.Next {
		if _, live := state.items[node]; !live {
			return false
		}
		s.transferTradeItem50F790(session, recipient, node.Item, runtime)
		// Inventory and packet callbacks can release the session or this node.
		if s.tradeNative.sessions[session] != state {
			return false
		}
		if _, live := state.items[node]; !live {
			return false
		}
	}
	return true
}

// AcceptP2PTradeNative50F5A0 accepts a request from an attached P2P player.
func (s *Server) AcceptP2PTradeNative50F5A0(
	session *TradeSession,
	acceptingPlayer *Object,
	runtime TradeP2PRuntime50F3A0,
) bool {
	if _, ok := s.nativeP2PSession50F3A0(session); !ok {
		return false
	}
	if acceptingPlayer != session.FirstTrader && acceptingPlayer != session.SecondTrader {
		return false
	}
	return s.AcceptTradeNative50F5A0(session, acceptingPlayer, runtime)
}

// AcceptTradeNative50F5A0 reports both flags, settles each side's offer,
// and refreshes the shop or closes the transaction after settlement.
func (s *Server) AcceptTradeNative50F5A0(session *TradeSession, acceptingPlayer *Object, runtime TradeP2PRuntime50F3A0) bool {
	state := s.tradeNative.sessions[session]
	if state == nil || acceptingPlayer == nil {
		return false
	}
	if session.FirstTrader == acceptingPlayer {
		session.FirstAccepted = 1
	} else if session.SecondTrader == acceptingPlayer {
		session.SecondAccepted = 1
	}
	for _, recipient := range [...]*Object{session.FirstTrader, session.SecondTrader} {
		status := BuildTradeP2PStatusPacket50F720(session, recipient)
		tradeP2PSend50F3A0(runtime, recipient, status[:])
		if s.tradeNative.sessions[session] != state {
			return false
		}
	}
	if session.FirstAccepted != 1 || session.SecondAccepted != 1 {
		return true
	}
	if !s.TransferTradeOfferNative50F790(session, session.SecondTrader, session.FirstOffer, runtime) ||
		!s.TransferTradeOfferNative50F790(session, session.FirstTrader, session.SecondOffer, runtime) {
		return false
	}
	for _, offer := range [...]struct {
		recipient *Object
		gold      *Object
	}{{session.SecondTrader, session.FirstGoldOffer}, {session.FirstTrader, session.SecondGoldOffer}} {
		if runtime.AddGold != nil && offer.recipient.Class().Has(object.ClassPlayer) && offer.gold != nil && offer.gold.InitData != nil {
			runtime.AddGold(offer.recipient, offer.gold.InitDataGold().Amount)
			if s.tradeNative.sessions[session] != state {
				return false
			}
		}
	}
	state.releaseItemList(session.FirstOffer, false)
	session.FirstOffer = nil
	state.releaseItemList(session.SecondOffer, false)
	session.SecondOffer = nil
	if session.FirstGoldOffer != nil && session.FirstGoldOffer.InitData != nil {
		session.FirstGoldOffer.InitDataGold().Amount = 0
	}
	if session.SecondGoldOffer != nil && session.SecondGoldOffer.InitData != nil {
		session.SecondGoldOffer.InitDataGold().Amount = 0
	}
	session.FirstOfferTotal = 0
	session.SecondOfferTotal = 0
	if session.ShopMode == 1 {
		player := session.FirstTrader
		if !player.Class().Has(object.ClassPlayer) {
			player = session.SecondTrader
		}
		packet := BuildTradeContinuePacket50F6E0()
		tradeP2PSend50F3A0(runtime, player, packet[:])
		return s.tradeNative.sessions[session] == state
	}
	return s.closeTradeNative50F3A0(session, state, runtime)
}
