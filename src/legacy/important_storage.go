package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

const importantLegacyPointerWords = 3 * (unsafe.Sizeof(uintptr(0))/4 - 1)

type importantPacket struct {
	created_frame          uint32
	last_send_frame        [32]uint32
	retry_delay            [32]uint8
	send_count             uint8
	reserved_165           [3]byte
	acknowledged_mask      uint32
	sent_mask              uint32
	recipient_mask         uint32
	remove_if_disconnected uint32
	sequence_enabled       uint8
	reserved_185           byte
	sequence               [32]uint16
	recipient              int8
	payload                [150]byte
	payload_size           uint8
	reserved_402           [2]byte
	legacy                 [importantLegacyPointerWords]uint32
	related_object         *server.Object
	next, prev             *importantPacket
}

// The C-facing test helpers exercise the same records through the typed ABI.
type importantPacketC = importantPacket

type importantRateEntry struct {
	resends_per_update uint8
	resend_interval    uint8
	update_rate        uint8
	reserved_3         byte
	threshold          uint32
	lower_threshold    uint32
}

type importantRateControls [32]importantRateEntry
type importantCounters [32]uint16

var importantQueue struct {
	pool        unsafe.Pointer
	first, last *importantPacket
	capacity    uint32
}

var (
	importantPlayerByIndHook = func(ind ntype.PlayerInd) *server.Player {
		return GetServer().S().Players.ByInd(ind)
	}
	importantRateGetHook = func() uint32 {
		return memmap.Uint32(0x587000, 4728)
	}
	importantPlayerPacketCleanupHook = func(ind uint8) {
		clearImportantPacketRecipient_4E55F0(ind)
	}
	importantGameHostHook = func() bool {
		return noxflags.HasGame(noxflags.GameHost)
	}
	importantReplayReadHook = func() bool {
		return noxflags.HasEngine(noxflags.EngineReplayRead)
	}
	importantRateAdjustHook = func(ind uint8) {
		adjustImportantRate(ind)
	}
	GetServerUpdateBytesWritten_4DFB20 func() int
	importantNetSendHook               = func(playerIndex uint8, messageKind int, data []byte) bool {
		ind := ntype.PlayerInd(playerIndex)
		kind := netlist.Kind(messageKind)
		if playerIndex == 31 {
			return GetServer().S().NetList.AddToMsgListCli(ind, kind, data)
		}
		return GetServer().S().NetList.ClientSend0(ind, kind, data, GetServerUpdateBytesWritten_4DFB20())
	}
)

func importantAllocClassC() unsafe.Pointer { return importantQueue.pool }

func setImportantAllocClassC(p unsafe.Pointer) {
	importantQueue.pool = p
	writeImportantABISlot(memmap.PtrUint32(0x5D4594, 1565508), p)
}

func writeImportantABISlot(slot *uint32, pointer unsafe.Pointer) {
	if unsafe.Sizeof(pointer) == 4 {
		*(*unsafe.Pointer)(unsafe.Pointer(slot)) = pointer
	} else {
		*slot = 0
	}
}

func setImportantFirst(packet *importantPacket) {
	importantQueue.first = packet
	writeImportantABISlot(&legacyAddressableWords.importantQueueHeadSlot_7528DC, unsafe.Pointer(packet))
}

func setImportantLast(packet *importantPacket) {
	importantQueue.last = packet
	writeImportantABISlot(&legacyAddressableWords.importantQueueTailSlot_7528E0, unsafe.Pointer(packet))
}

func clearImportantLegacySlot(packet *importantPacket, index int) {
	if len(packet.legacy) != 0 {
		packet.legacy[index] = 0
	}
}

func setImportantRelatedObject(packet *importantPacket, object *server.Object) {
	clearImportantLegacySlot(packet, 0)
	packet.related_object = object
}

func setImportantNext(packet, next *importantPacket) {
	clearImportantLegacySlot(packet, 1)
	packet.next = next
}

func setImportantPrev(packet, prev *importantPacket) {
	clearImportantLegacySlot(packet, 2)
	packet.prev = prev
}

func importantRecipientMaskC() uint32 {
	return legacyAddressableWords.importantRecipientMask_85B404
}

func setImportantRecipientMaskC(mask uint32) {
	legacyAddressableWords.importantRecipientMask_85B404 = mask
}

func importantCapacityC() uint32 { return importantQueue.capacity }

func setImportantCapacityC(capacity uint32) { importantQueue.capacity = capacity }

const importantRateKickStatus = uint32(0x80)

func kickPlayerDueToRate(playerIndex int32) int32 {
	ind := ntype.PlayerInd(playerIndex)
	player := importantPlayerByIndHook(ind)
	if player == nil {
		return 0
	}
	importantPlayerPacketCleanupHook(uint8(playerIndex))
	player.StatusFlags |= importantRateKickStatus
	// The original calls 0x004174F0 with 0x80. That mask cannot enter its
	// 0x423 reporting branch, so its exact return is the GameHost check.
	return int32(bool2int(importantGameHostHook()))
}
