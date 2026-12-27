package server

import (
	"encoding/binary"
	"math"
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
)

type questPlayerStateFixture4D79C0 struct {
	server  *Server
	units   []Object
	updates []PlayerUpdateData
}

func newQuestPlayerStateFixture4D79C0(count int) *questPlayerStateFixture4D79C0 {
	f := &questPlayerStateFixture4D79C0{
		server:  new(Server),
		units:   make([]Object, count),
		updates: make([]PlayerUpdateData, count),
	}
	f.server.Players.list = make([]Player, count)
	for index := 0; index < count; index++ {
		player := &f.server.Players.list[index]
		*player = Player{Active: 1, PlayerInd: uint8(index), QuestParticipation: 1}
		f.updates[index].Player = player
		f.units[index] = Object{
			ObjClass:   object.ClassPlayer,
			TypeInd:    uint16(0x1200 + index),
			NetCode:    uint32(0x3400 + index),
			UpdateData: unsafe.Pointer(&f.updates[index]),
		}
		player.PlayerUnit = &f.units[index]
	}
	return f
}

func assertQuestPlayerStatePointerAbove32Bits4D79C0(t *testing.T, name string, pointer unsafe.Pointer) {
	t.Helper()
	if unsafe.Sizeof(uintptr(0)) > 4 && uintptr(pointer) <= math.MaxUint32 {
		t.Fatalf("%s pointer = %#x, want address above 32-bit range", name, uintptr(pointer))
	}
}

func TestQuestPlayerStateLayout4D79C0(t *testing.T) {
	wantState, wantMarkers := uintptr(324), uintptr(452)
	wantFlagsA, wantFlagsB := uintptr(484), uintptr(516)
	if unsafe.Sizeof(uintptr(0)) > 4 {
		wantState, wantMarkers = 420, 548
		wantFlagsA, wantFlagsB = 580, 612
	}
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"QuestPeerResetWords", unsafe.Offsetof(PlayerUpdateData{}.QuestPeerResetWords), wantState},
		{"ReportedQuestExtraLives", unsafe.Offsetof(PlayerUpdateData{}.ReportedQuestExtraLives), wantMarkers},
		{"ReportedQuestSilverKey", unsafe.Offsetof(PlayerUpdateData{}.ReportedQuestSilverKey), wantFlagsA},
		{"ReportedQuestGoldKey", unsafe.Offsetof(PlayerUpdateData{}.ReportedQuestGoldKey), wantFlagsB},
		{"QuestPeerResetWords size", unsafe.Sizeof(PlayerUpdateData{}.QuestPeerResetWords), 128},
		{"ReportedQuestExtraLives size", unsafe.Sizeof(PlayerUpdateData{}.ReportedQuestExtraLives), 32},
		{"ReportedQuestSilverKey size", unsafe.Sizeof(PlayerUpdateData{}.ReportedQuestSilverKey), 32},
		{"ReportedQuestGoldKey size", unsafe.Sizeof(PlayerUpdateData{}.ReportedQuestGoldKey), 32},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s = %d, want %d", test.name, test.got, test.want)
		}
	}
}

func TestQuestPlayerStateRemove4D79C0PreservesPointersReloadsIndexAndOrder(t *testing.T) {
	f := newQuestPlayerStateFixture4D79C0(2)
	unit := &f.units[0]
	cached := &f.updates[0]
	replacement := &PlayerUpdateData{Player: &f.server.Players.list[0]}
	reloadedPlayer := &Player{PlayerInd: 7}

	assertQuestPlayerStatePointerAbove32Bits4D79C0(t, "unit", unsafe.Pointer(unit))
	assertQuestPlayerStatePointerAbove32Bits4D79C0(t, "cached update", unsafe.Pointer(cached))
	assertQuestPlayerStatePointerAbove32Bits4D79C0(t, "replacement update", unsafe.Pointer(replacement))
	assertQuestPlayerStatePointerAbove32Bits4D79C0(t, "reloaded player", unsafe.Pointer(reloadedPlayer))

	for _, update := range []*PlayerUpdateData{replacement, &f.updates[1]} {
		update.QuestPeerResetWords[3], update.QuestPeerResetWords[7], update.QuestPeerResetWords[8] = 0x33, 0x77, 0x88
		update.ReportedQuestExtraLives[3], update.ReportedQuestExtraLives[7], update.ReportedQuestExtraLives[8] = 0x33, 0x77, 0x88
		update.ReportedQuestSilverKey[3], update.ReportedQuestSilverKey[7], update.ReportedQuestSilverKey[8] = 0x33, 0x77, 0x88
		update.ReportedQuestGoldKey[3], update.ReportedQuestGoldKey[7], update.ReportedQuestGoldKey[8] = 0x33, 0x77, 0x88
	}

	var events []string
	got := f.server.QuestPlayerStateRemove4D79C0(unit, QuestPlayerStateRuntime4D79C0{
		Notify: func(recipient int, gotUnit *Object) int {
			if recipient != 255 || gotUnit != unit {
				t.Fatalf("notify = recipient %d unit %p, want 255/%p", recipient, gotUnit, unit)
			}
			events = append(events, "notify")
			unit.UpdateData = unsafe.Pointer(replacement)
			return 0x55
		},
		Reset: func(gotUnit *Object) {
			if gotUnit != unit {
				t.Fatalf("reset unit = %p, want %p", gotUnit, unit)
			}
			events = append(events, "reset")
			cached.Player = reloadedPlayer
		},
	})
	if got != 0 || !reflect.DeepEqual(events, []string{"notify", "reset"}) {
		t.Fatalf("result/events = %d/%q, want 0/[notify reset]", got, events)
	}
	for index, update := range []*PlayerUpdateData{replacement, &f.updates[1]} {
		if update.QuestPeerResetWords[7] != 0 || update.ReportedQuestExtraLives[7] != 0 ||
			update.ReportedQuestSilverKey[7] != 0 || update.ReportedQuestGoldKey[7] != 0 {
			t.Fatalf("update %d slot 7 was not cleared", index)
		}
		if update.QuestPeerResetWords[3] != 0x33 || update.ReportedQuestExtraLives[3] != 0x33 ||
			update.ReportedQuestSilverKey[3] != 0x33 || update.ReportedQuestGoldKey[3] != 0x33 ||
			update.QuestPeerResetWords[8] != 0x88 || update.ReportedQuestExtraLives[8] != 0x88 ||
			update.ReportedQuestSilverKey[8] != 0x88 || update.ReportedQuestGoldKey[8] != 0x88 {
			t.Fatalf("update %d adjacent slots changed", index)
		}
	}
	runtime.KeepAlive(f)
}

func TestQuestPlayerStateRemove4D79C0EmptyPeerListAfterReset(t *testing.T) {
	world := &Server{}
	update := &PlayerUpdateData{Player: &Player{PlayerInd: 7}}
	departingUnit := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	notified, reset := false, false
	world.QuestPlayerStateRemove4D79C0(departingUnit, QuestPlayerStateRuntime4D79C0{
		Notify: func(recipient int, unit *Object) int {
			notified = recipient == 255 && unit == departingUnit
			return 0
		},
		Reset: func(unit *Object) {
			reset = unit == departingUnit
			update.Player = nil
		},
	})
	if !notified || !reset {
		t.Fatalf("Quest exit notify=%v reset=%v", notified, reset)
	}
}

func TestQuestPlayerStateExpire4D7A80UsesExactQuestStateStrictDeadlineAndUnsignedWrap(t *testing.T) {
	f := newQuestPlayerStateFixture4D79C0(2)
	f.server.SetFrame(4)
	f.server.SetTickRate(2)
	f.server.Players.list[1].QuestParticipation = 2

	var timestamps [questPlayerStateSlots4D79C0]uint32
	timestamps[0] = 123
	timestamps[1] = math.MaxUint32 - 55 // elapsed == 60: strict deadline does not expire.
	timestamps[2] = math.MaxUint32 - 56 // elapsed == 61: expires across wrap.
	for updateIndex := range f.updates {
		update := &f.updates[updateIndex]
		for _, index := range []int{1, 2} {
			update.QuestPeerResetWords[index] = uint32(0x100 + index)
			update.ReportedQuestExtraLives[index] = byte(0x20 + index)
			update.ReportedQuestSilverKey[index] = byte(0x40 + index)
			update.ReportedQuestGoldKey[index] = byte(0x60 + index)
		}
	}

	var loads [questPlayerStateSlots4D79C0]int
	got := f.server.QuestPlayerStateExpire4D7A80(QuestPlayerStateRuntime4D79C0{
		LoadTimestamp: func(index int) uint32 {
			loads[index]++
			return timestamps[index]
		},
		StoreTimestamp: func(index int, value uint32) {
			timestamps[index] = value
		},
	})
	if got != questPlayerStateSlots4D79C0 {
		t.Fatalf("result = %d, want %d", got, questPlayerStateSlots4D79C0)
	}
	if loads[0] != 0 || timestamps[0] != 0 {
		t.Fatalf("active exact-one slot loaded/stored = %d/%#x, want 0/0", loads[0], timestamps[0])
	}
	if timestamps[1] != math.MaxUint32-55 {
		t.Fatalf("equal-deadline timestamp = %#x, want unchanged", timestamps[1])
	}
	if timestamps[2] != 0 {
		t.Fatalf("wrapped expired timestamp = %#x, want 0", timestamps[2])
	}
	for index, update := range f.updates {
		if update.QuestPeerResetWords[1] != 0x101 || update.ReportedQuestExtraLives[1] != 0x21 ||
			update.ReportedQuestSilverKey[1] != 0x41 || update.ReportedQuestGoldKey[1] != 0x61 {
			t.Fatalf("update %d equal-deadline slot = %#x/%#x/%#x/%#x", index,
				update.QuestPeerResetWords[1], update.ReportedQuestExtraLives[1],
				update.ReportedQuestSilverKey[1], update.ReportedQuestGoldKey[1])
		}
		if update.QuestPeerResetWords[2] != 0 || update.ReportedQuestExtraLives[2] != 0 ||
			update.ReportedQuestSilverKey[2] != 0 || update.ReportedQuestGoldKey[2] != 0 {
			t.Fatalf("update %d wrapped expired slot was not cleared", index)
		}
	}
	runtime.KeepAlive(f)
}

func TestQuestPlayerStateExpire4D7A80ReadsTickRatePerMarkedSlot(t *testing.T) {
	s := new(Server)
	s.SetFrame(161)
	s.SetTickRate(2)
	timestamps := [questPlayerStateSlots4D79C0]uint32{2: 100, 3: 100}
	s.QuestPlayerStateExpire4D7A80(QuestPlayerStateRuntime4D79C0{
		LoadTimestamp: func(index int) uint32 {
			if index == 3 {
				s.SetTickRate(3)
			}
			return timestamps[index]
		},
		StoreTimestamp: func(index int, value uint32) {
			timestamps[index] = value
		},
	})
	if timestamps[2] != 0 || timestamps[3] != 100 {
		t.Fatalf("Quest report frames = %v, want slot 2 expired and slot 3 unchanged", timestamps)
	}
}

func TestQuestPlayerStateMarkAndClear4D7A60(t *testing.T) {
	s := new(Server)
	s.SetFrame(0x89abcdef)
	var timestamps [questPlayerStateSlots4D79C0]uint32
	runtimeHooks := QuestPlayerStateRuntime4D79C0{
		StoreTimestamp: func(index int, value uint32) {
			timestamps[index] = value
		},
	}
	if got := s.QuestPlayerStateMark4D7A60(17, runtimeHooks); got != 17 || timestamps[17] != 0x89abcdef {
		t.Fatalf("mark = result %d timestamp %#x", got, timestamps[17])
	}
	for index := range timestamps {
		timestamps[index] = uint32(index + 1)
	}
	if got := s.QuestPlayerStateClear4D7B40(runtimeHooks); got != 0 {
		t.Fatalf("clear result = %d, want 0", got)
	}
	if timestamps != [questPlayerStateSlots4D79C0]uint32{} {
		t.Fatalf("timestamps after clear = %v", timestamps)
	}
}

func TestQuestNotifyPlayer4D9D20PreservesNativePointerAndPacket(t *testing.T) {
	s := new(Server)
	unit := &Object{NetCode: 0x12345678}
	assertQuestPlayerStatePointerAbove32Bits4D79C0(t, "notify unit", unsafe.Pointer(unit))

	var recipient, remove, sequence int
	var packet []byte
	var related *Object
	s.NetSendPacketXxx = func(gotRecipient int, gotPacket []byte, gotRelated *Object, gotRemove, gotSequence int) int {
		recipient, remove, sequence = gotRecipient, gotRemove, gotSequence
		packet = append([]byte(nil), gotPacket...)
		related = gotRelated
		return -77
	}
	if got := s.QuestNotifyPlayer4D9D20(19, unit); got != -77 {
		t.Fatalf("send result = %d, want -77", got)
	}
	if recipient != 19 || !reflect.DeepEqual(packet, []byte{0xf0, 0x01, 0x78, 0x56}) ||
		related != nil || remove != 1 || sequence != 1 {
		t.Fatalf("send = recipient %d packet %v related %p remove %d sequence %d", recipient, packet, related, remove, sequence)
	}
	runtime.KeepAlive(unit)
}

func TestPlayerInterestingReset4D7E50BroadcastsAndResetsState(t *testing.T) {
	f := newQuestPlayerStateFixture4D79C0(2)
	target, update := &f.units[0], &f.updates[0]
	target.TypeInd = 0x4567
	target.NetCode = 0x3456
	update.CampPreviousXBits, update.CampPreviousYBits, update.CampStationaryFrame, update.IsCamping = 1, 2, 3, 1
	f.server.SetFrame(0x89abcdef)

	type sendRecord struct {
		recipient, remove, sequence int
		packet                      []byte
		related                     *Object
	}
	var sends []sendRecord
	f.server.NetSendPacketXxx = func(recipient int, packet []byte, related *Object, remove, sequence int) int {
		sends = append(sends, sendRecord{recipient, remove, sequence, append([]byte(nil), packet...), related})
		return 0
	}
	f.server.ResetPlayerCamping_4D7E50(target)

	if update.CampPreviousXBits != 0 || update.CampPreviousYBits != 0 || update.CampStationaryFrame != 0x89abcdef || update.IsCamping != 0 {
		t.Fatalf("reset state = %d/%d/%#x/%d", update.CampPreviousXBits, update.CampPreviousYBits, update.CampStationaryFrame, update.IsCamping)
	}
	if len(sends) != 2 {
		t.Fatalf("send count = %d, want 2", len(sends))
	}
	wantPacket := make([]byte, 7)
	wantPacket[0] = byte(netmsg.MSG_INTERESTING_ID)
	binary.LittleEndian.PutUint16(wantPacket[1:3], 0x3456)
	binary.LittleEndian.PutUint16(wantPacket[3:5], 0x4567)
	wantPacket[5], wantPacket[6] = 2, 2
	for index, send := range sends {
		if send.recipient != index || !reflect.DeepEqual(send.packet, wantPacket) ||
			send.related != nil || send.remove != 1 || send.sequence != 0 {
			t.Fatalf("send %d = recipient %d packet %v related %p remove %d sequence %d", index, send.recipient, send.packet, send.related, send.remove, send.sequence)
		}
	}
	runtime.KeepAlive(f)
}

func TestPlayersInterestingReset4D7EA0TraversesNativePlayerUnits(t *testing.T) {
	f := newQuestPlayerStateFixture4D79C0(2)
	f.server.SetFrame(77)
	for index := range f.updates {
		f.updates[index].CampPreviousXBits = uint32(index + 1)
		f.updates[index].CampPreviousYBits = uint32(index + 2)
		f.updates[index].CampStationaryFrame = uint32(index + 3)
	}
	f.server.ResetAllPlayerCamping_4D7EA0()
	for index, update := range f.updates {
		if update.CampPreviousXBits != 0 || update.CampPreviousYBits != 0 || update.CampStationaryFrame != 77 || update.IsCamping != 0 {
			t.Fatalf("update %d = %d/%d/%d/%d", index, update.CampPreviousXBits, update.CampPreviousYBits, update.CampStationaryFrame, update.IsCamping)
		}
	}
	runtime.KeepAlive(f)
}
