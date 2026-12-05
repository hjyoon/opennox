package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
)

type scavengerReportResultKind4D8CD0 uint8

const (
	scavengerReportOwnerResult4D8CD0 scavengerReportResultKind4D8CD0 = iota
	scavengerReportSendResult4D8CD0
)

// scavengerReportResult4D8CD0 separates the original mixed EAX domains. The
// non-Player path returns the owner pointer, while the Player path forwards the
// packet-send result.
type scavengerReportResult4D8CD0[O any] struct {
	kind  scavengerReportResultKind4D8CD0
	owner O
	send  int32
}

// scavengerReportHooks4D8CD0 exposes the exact native-pointer field loads and
// callback boundaries in GAME.EXE 004D8CD0. UpdateData is cached before the
// Player gate and its Player pointer is loaded separately for both counters.
type scavengerReportHooks4D8CD0[O, U, P any] struct {
	loadUnitArg       func() O
	loadClassLow      func(O) uint8
	loadUpdate        func(O) U
	unitWireCode      func(O) uint32
	loadPlayer        func(U) P
	loadTreasureCount func(P) uint16
	loadTreasureGoal  func(P) uint16
	sendPacket        func(int32, [TreasureReportSize]byte, O, int32) int32
}

// GAME.EXE 004D8CD0 (PE32 file offset 0xD8CD0) reports the carried treasure
// count and the goal as 16-bit values.
func scavengerReport4D8CD0[O, U, P any](hooks scavengerReportHooks4D8CD0[O, U, P]) scavengerReportResult4D8CD0[O] {
	unit := hooks.loadUnitArg()
	classLow := hooks.loadClassLow(unit)
	update := hooks.loadUpdate(unit)
	if classLow&uint8(object.ClassPlayer) == 0 {
		return scavengerReportResult4D8CD0[O]{
			kind:  scavengerReportOwnerResult4D8CD0,
			owner: unit,
		}
	}

	packet := [TreasureReportSize]byte{byte(netmsg.MSG_REPORT_TREASURE_COUNT)}
	binary.LittleEndian.PutUint16(packet[TreasureReportNetCodeOffset:], uint16(hooks.unitWireCode(unit)))
	player := hooks.loadPlayer(update)
	binary.LittleEndian.PutUint16(packet[TreasureReportCountOffset:], hooks.loadTreasureCount(player))
	player = hooks.loadPlayer(update)
	binary.LittleEndian.PutUint16(packet[TreasureReportGoalOffset:], hooks.loadTreasureGoal(player))
	var related O
	return scavengerReportResult4D8CD0[O]{
		kind: scavengerReportSendResult4D8CD0,
		send: hooks.sendPacket(
			ImportantBroadcastRecipient,
			packet,
			related,
			1,
		),
	}
}
