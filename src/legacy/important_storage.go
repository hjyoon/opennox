package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

const (
	importantPacketPayloadLimit_4E505E = 150
	importantLegacyPointerWords        = 3 * (unsafe.Sizeof(uintptr(0))/4 - 1)
	importantPacketPoolOffset_7528D8   = 0x7528D8 - 0x5D4594 // GAME.EXE 004E50F5 stores the class.
)

// GAME.EXE 004E50CB allocates a 0x1A0-byte PE32 record.
type importantPacket struct {
	createdFrame         uint32     // PE32 +0x000, saved at 004E51AE.
	lastSendFrame        [32]uint32 // PE32 +0x004, updated at 004E5A03.
	retryDelay           [32]uint8  // PE32 +0x084, set at 004E59F7.
	resendCount          uint8      // PE32 +0x0A4, cleared at 004E5184.
	paddingA5            [3]byte
	acknowledgedMask     uint32 // PE32 +0x0A8, tested at 004E5812.
	sentMask             uint32 // PE32 +0x0AC, updated at 004E59D3.
	recipientMask        uint32 // PE32 +0x0B0, snapshot of connected recipients at 004E5190.
	removeIfDisconnected uint32 // PE32 +0x0B4, stored at 004E516C.
	sequenceMode         uint8  // PE32 +0x0B8, tested at 004E5939.
	paddingB9            byte
	sequence             [32]uint16                               // PE32 +0x0BA, assigned at 004E51EA.
	recipient            int8                                     // PE32 +0x0FA, stored at 004E5166.
	payload              [importantPacketPayloadLimit_4E505E]byte // PE32 +0x0FB, destination at 004E513A.
	payloadSize          uint8                                    // PE32 +0x191, written at 004E5152.
	padding192           [2]byte
	pe32PointerSlots     [importantLegacyPointerWords]uint32 // PE32 pointer positions in the widened record.
	relatedObject        *server.Object                      // PE32 +0x194, set at 004E515C.
	next, prev           *importantPacket                    // PE32 +0x198 and +0x19C, linked at 004E5260.
}

func (p *importantPacket) targetsPlayer(index uint8) bool {
	recipient := uint8(p.recipient)
	if recipient == server.ImportantBroadcastRecipient {
		return true
	}
	if recipient&server.ImportantExcludeRecipient != 0 {
		return recipient&server.ImportantExcludedIndexMask != index
	}
	return recipient == index
}

// The C-facing test helpers exercise the same records through the typed ABI.
type importantPacketC = importantPacket

type importantRateEntry struct {
	resendsPerUpdate uint8 // PE32 +0x00, the retry limit used by 004E5770.
	resendInterval   uint8 // PE32 +0x01, read at 004E59E5.
	updateRate       uint8 // PE32 +0x02, refreshed by 004E5670.
	padding03        byte
	threshold        uint32 // PE32 +0x04, calculated by 004E4E50.
	lowerThreshold   uint32 // PE32 +0x08, calculated by 004E4E50.
}

type importantRateControls [32]importantRateEntry
type importantCounters [32]uint16

// ImportantPacketQueue owns pending messages, sequence numbers, and resend
// state for one server. The active game's queue also publishes the PE32 slots.
type ImportantPacketQueue struct {
	world          *server.Server
	recipientMask  uint32
	pool           unsafe.Pointer
	first, last    *importantPacket
	capacity       uint32
	sendCounters   importantCounters                                                             // GAME.EXE 007528E8 stores the next WORD for each player.
	rateControls   importantRateControls                                                         // GAME.EXE 00752758 stores one 12-byte record per player.
	sequenceBuffer [importantSequenceHeaderSize_4E599E + importantPacketPayloadLimit_4E505E]byte // GAME.EXE 007526B8 holds one outgoing sequence envelope.
}

var importantQueue ImportantPacketQueue

// ImportantPacketsForWorld returns the active ABI queue or binds the caller's
// queue to its server on first use.
func ImportantPacketsForWorld(world *server.Server, owned *ImportantPacketQueue) *ImportantPacketQueue {
	if usesSharedMapState(world) {
		return &importantQueue
	}
	if owned.world == nil {
		owned.world = world
		owned.initializeImportantRates4E4EF0()
	}
	return owned
}

var (
	importantPlayerByIndHook = func(ind ntype.PlayerInd) *server.Player {
		return GetServer().S().Players.ByInd(ind)
	}
	importantRateGetHook             = ServerUpdateRate_40A6C0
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
		adjustImportantResendRate_4E5670(ind)
	}
	importantNetSendHook = func(playerIndex uint8, messageKind int, data []byte) bool {
		return queueImportantBytes(GetServer().S().NetList, playerIndex, messageKind, data)
	}
)

func queueImportantBytes(queue *netlist.List, playerIndex uint8, messageKind int, data []byte) bool {
	ind, kind := ntype.PlayerInd(playerIndex), netlist.Kind(messageKind)
	if playerIndex == server.HostPlayerIndex {
		return queue.AddToMsgListCli(ind, kind, data)
	}
	return queue.QueueAfterServerUpdate_40ECA0(ind, kind, data)
}

func (q *ImportantPacketQueue) frame() uint32 {
	if q.world != nil {
		return q.world.Frame()
	}
	return gameFrame()
}

func (q *ImportantPacketQueue) tickRate() uint32 {
	if q.world != nil {
		return q.world.TickRate()
	}
	return gameFPS()
}

func (q *ImportantPacketQueue) playerByIndex(index ntype.PlayerInd) *server.Player {
	if q.world != nil {
		return q.world.Players.ByInd(index)
	}
	return importantPlayerByIndHook(index)
}

func (q *ImportantPacketQueue) isGameHost() bool {
	if q.world != nil {
		return q.world.NetStr.IsListening()
	}
	return importantGameHostHook()
}

func (q *ImportantPacketQueue) isReplayRead() bool {
	if q.world != nil {
		return noxflags.HasEngine(noxflags.EngineReplayRead)
	}
	return importantReplayReadHook()
}

func (q *ImportantPacketQueue) resendUpdateRate() uint32 {
	if q.world != nil {
		return ServerUpdateRateInWorld_40A6C0(q.world)
	}
	return importantRateGetHook()
}

func (q *ImportantPacketQueue) send(playerIndex uint8, messageKind int, data []byte) bool {
	if q.world != nil {
		return queueImportantBytes(q.world.NetList, playerIndex, messageKind, data)
	}
	return importantNetSendHook(playerIndex, messageKind, data)
}

func (q *ImportantPacketQueue) adjustRateAfterFlush(playerIndex uint8) {
	if q.world != nil {
		q.adjustImportantResendRate_4E5670(playerIndex)
	} else {
		importantRateAdjustHook(playerIndex)
	}
}

func importantAllocClassC() unsafe.Pointer { return importantQueue.pool }

func setImportantAllocClassC(p unsafe.Pointer) {
	importantQueue.setPool(p)
}

func (q *ImportantPacketQueue) setPool(p unsafe.Pointer) {
	q.pool = p
	if q.world == nil {
		writeImportantABISlot(memmap.PtrUint32(0x5D4594, importantPacketPoolOffset_7528D8), p)
	}
}

func writeImportantABISlot(slot *uint32, pointer unsafe.Pointer) {
	if unsafe.Sizeof(pointer) == 4 {
		*(*unsafe.Pointer)(unsafe.Pointer(slot)) = pointer
	} else {
		*slot = 0
	}
}

func setImportantFirst(packet *importantPacket) {
	importantQueue.setFirst(packet)
}

func (q *ImportantPacketQueue) setFirst(packet *importantPacket) {
	q.first = packet
	if q.world == nil {
		writeImportantABISlot(&legacyAddressableWords.importantQueueHeadSlot_7528DC, unsafe.Pointer(packet))
	}
}

func setImportantLast(packet *importantPacket) {
	importantQueue.setLast(packet)
}

func (q *ImportantPacketQueue) setLast(packet *importantPacket) {
	q.last = packet
	if q.world == nil {
		writeImportantABISlot(&legacyAddressableWords.importantQueueTailSlot_7528E0, unsafe.Pointer(packet))
	}
}

func clearImportantPE32PointerSlot(packet *importantPacket, index int) {
	if len(packet.pe32PointerSlots) != 0 {
		packet.pe32PointerSlots[index] = 0
	}
}

func setImportantRelatedObject(packet *importantPacket, object *server.Object) {
	clearImportantPE32PointerSlot(packet, 0)
	packet.relatedObject = object
}

func setImportantNext(packet, next *importantPacket) {
	clearImportantPE32PointerSlot(packet, 1)
	packet.next = next
}

func setImportantPrev(packet, prev *importantPacket) {
	clearImportantPE32PointerSlot(packet, 2)
	packet.prev = prev
}

func importantRecipientMaskC() uint32 {
	return legacyAddressableWords.importantRecipientMask_85B404
}

func setImportantRecipientMaskC(mask uint32) {
	legacyAddressableWords.importantRecipientMask_85B404 = mask
}

func (q *ImportantPacketQueue) RecipientMask_85B404() uint32 {
	if q.world == nil {
		return importantRecipientMaskC()
	}
	return q.recipientMask
}

func (q *ImportantPacketQueue) SetRecipientMask_85B404(mask uint32) {
	if q.world == nil {
		setImportantRecipientMaskC(mask)
	} else {
		q.recipientMask = mask
	}
}

func importantCapacityC() uint32 { return importantQueue.capacity }

func setImportantCapacityC(capacity uint32) { importantQueue.capacity = capacity }

func kickPlayerDueToRate(playerIndex int32) int32 {
	return importantQueue.kickPlayerDueToRate(playerIndex)
}

func (q *ImportantPacketQueue) kickPlayerDueToRate(playerIndex int32) int32 {
	ind := ntype.PlayerInd(playerIndex)
	player := q.playerByIndex(ind)
	if player == nil {
		return 0
	}
	if q.world == nil {
		importantPlayerPacketCleanupHook(uint8(playerIndex))
	} else {
		q.clearImportantPacketRecipient_4E55F0(uint8(playerIndex))
	}
	player.StatusFlags |= server.PlayerStatusKickPending
	// The original calls 0x004174F0 with 0x80. That mask cannot enter its
	// 0x423 reporting branch, so its exact return is the GameHost check.
	return int32(bool2int(q.isGameHost()))
}
