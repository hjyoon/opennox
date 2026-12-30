package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func (q *ImportantPacketQueue) importantRecipientExclusion_4E5035(recipient int32) (excludesPlayer, noRecipients bool) {
	excludesPlayer = recipient != server.ImportantBroadcastRecipient && recipient&server.ImportantExcludeRecipient != 0
	return excludesPlayer, excludesPlayer && q.RecipientMask_85B404()&^(1<<(uint32(recipient)&31)) == 0
}

func (q *ImportantPacketQueue) enqueueImportantPacket_4E5030(
	recipient int32, payload []byte,
	relatedObject *server.Object, removeIfDisconnected int32, sequenceMode uint8,
) int32 {
	excludesPlayer, noRecipients := q.importantRecipientExclusion_4E5035(recipient)
	if noRecipients {
		return 1
	}
	if len(payload) > importantPacketPayloadLimit_4E505E {
		return 0
	}
	if sequenceMode != server.ImportantPacketUnsequenced && recipient != server.ImportantBroadcastRecipient && !excludesPlayer &&
		(recipient < 0 || int(recipient) >= len(importantPacket{}.sequence)) {
		return 0
	}

	pool := alloc.AsClassT[importantPacket](q.pool)
	if pool.Class == nil {
		capacity := 256
		if GameFlagsInWorld_40A5B0(q.world).Has(noxflags.GameModeCoop) {
			capacity = 512
		} else if GameFlagsInWorld_40A5B0(q.world).Has(noxflags.GameHost) {
			capacity = 3072
		}
		q.capacity = uint32(capacity)
		// GAME.EXE 004E50B8 rechecks Coop before choosing the allocator.
		if GameFlagsInWorld_40A5B0(q.world).Has(noxflags.GameModeCoop) {
			pool = alloc.NewDynamicClassT("importantClass", importantPacket{}, capacity)
		} else {
			pool = alloc.NewClassT("importantClass", importantPacket{}, capacity)
		}
		q.setPool(pool.UPtr())
	}
	packet := pool.NewObject()
	if packet == nil {
		if q.recoverImportantPacketQueueSpace_4E52B0() != 1 {
			return 0
		}
		pool = alloc.AsClassT[importantPacket](q.pool)
		packet = pool.NewObject()
		if packet == nil {
			return 0
		}
	}

	copy(packet.payload[:], payload)
	packet.payloadSize = uint8(len(payload))
	setImportantRelatedObject(packet, relatedObject)
	packet.recipient = int8(recipient)
	packet.removeIfDisconnected = uint32(removeIfDisconnected)
	packet.sequenceMode = sequenceMode
	packet.sentMask = 0
	packet.acknowledgedMask = 0
	packet.resendCount = 0
	packet.recipientMask = q.RecipientMask_85B404()
	clear(packet.lastSendFrame[:])
	packet.createdFrame = q.frame()
	clear(packet.sequence[:])

	if packet.sequenceMode != server.ImportantPacketUnsequenced {
		counters := &q.sendCounters
		if recipient != server.ImportantBroadcastRecipient && !excludesPlayer {
			packet.sequence[recipient] = counters[recipient]
			counters[recipient]++
		} else {
			mask := packet.recipientMask
			if excludesPlayer && recipient&server.ImportantExcludedIndexMask < int32(len(packet.sequence)) {
				mask &^= 1 << (recipient & server.ImportantExcludedIndexMask)
			}
			for index := range packet.sequence {
				if mask&(1<<index) != 0 {
					packet.sequence[index] = counters[index]
					counters[index]++
				}
			}
		}
	}

	first := q.first
	setImportantPrev(packet, nil)
	setImportantNext(packet, first)
	if first == nil {
		q.setLast(packet)
	} else {
		setImportantPrev(first, packet)
	}
	q.setFirst(packet)
	return 1
}

func (q *ImportantPacketQueue) recoverImportantPacketQueueSpace_4E52B0() int32 {
	var oldest *importantPacket
	oldestFrame := uint32(999999999)
	var playerCounts [len(importantPacket{}.sequence)]uint16
	kickIndex := -1
	var mostPackets uint16
	for packet := q.first; packet != nil; packet = packet.next {
		if index := uint8(packet.recipient); index < uint8(len(playerCounts)-1) {
			playerCounts[index]++
			if playerCounts[index] > mostPackets {
				kickIndex, mostPackets = int(index), playerCounts[index]
			}
		}
		if packet.createdFrame < oldestFrame {
			oldest, oldestFrame = packet, packet.createdFrame
		}
	}
	if kickIndex != -1 {
		q.kickPlayerDueToRate(int32(kickIndex))
	}
	if oldest == nil {
		return 0
	}
	// The kick can acknowledge and free the same packet selected for eviction.
	if pool := alloc.AsClass(q.pool); pool.HasActiveObject(unsafe.Pointer(oldest)) {
		q.removeImportantPacket_4E4FC0(oldest)
	}
	return 1
}

func (q *ImportantPacketQueue) replaceQueuedImportantPacket_4E5450(
	recipient int32, payload []byte,
	related *server.Object, removeIfDisconnected int32,
) int32 {
	if len(payload) == 0 {
		return 0
	}
	q.supersedeImportantPackets_4E5460(recipient, payload[0])
	return q.enqueueImportantPacket_4E5030(recipient, payload, related, removeIfDisconnected, server.ImportantPacketUnsequenced)
}

func (q *ImportantPacketQueue) supersedeImportantPackets_4E5460(recipient int32, opcode byte) {
	for packet := q.first; packet != nil; {
		next := packet.next
		if opcode == packet.payload[0] {
			if recipient == server.ImportantBroadcastRecipient || recipient&server.ImportantExcludeRecipient != 0 {
				q.removeImportantPacket_4E4FC0(packet)
			} else {
				mask := uint32(1) << (uint32(recipient) & 31)
				q.acknowledgeImportantPacket_4E54D0(mask, packet, recipient)
			}
		}
		packet = next
	}
}

func (q *ImportantPacketQueue) adjustImportantResendRate_4E5670(playerIndex uint8) uint32 {
	rates := &q.rateControls
	if int(playerIndex) >= len(rates) {
		return 0
	}
	clientMask := uint32(1) << playerIndex
	var pending int32
	q.playerByIndex(ntype.PlayerInd(playerIndex))
	for packet := q.last; packet != nil; packet = packet.prev {
		if packet.acknowledgedMask&clientMask == 0 && packet.targetsPlayer(playerIndex) {
			pending++
		}
	}

	rate := &rates[playerIndex]
	if q.resendUpdateRate() != uint32(rate.updateRate) {
		rate.updateRate = uint8(q.resendUpdateRate())
	}
	if pending > int32(rate.threshold) {
		rate.resendInterval++
		if rate.resendInterval > 5 {
			if rate.resendsPerUpdate == 2 {
				q.kickPlayerDueToRate(int32(playerIndex))
			}
			rate.resendInterval = 5
			rate.resendsPerUpdate = 2
		}
		rate.updateRate = uint8(q.resendUpdateRate())
	} else if lower := int32(rate.lowerThreshold); lower > 0 && pending < lower {
		if rate.resendsPerUpdate == 2 {
			rate.resendsPerUpdate = 1
		} else {
			rate.resendInterval--
			if rate.resendInterval < 2 {
				rate.resendInterval = 2
			}
		}
	}
	return uint32(q.updateImportantRateControl_4E4E50(int32(playerIndex)))
}

func importantRecipientExclusion_4E5035(recipient int32) (bool, bool) {
	return importantQueue.importantRecipientExclusion_4E5035(recipient)
}

func enqueueImportantPacket_4E5030(recipient int32, payload []byte, related *server.Object, removeIfDisconnected int32, sequenceMode uint8) int32 {
	return importantQueue.enqueueImportantPacket_4E5030(recipient, payload, related, removeIfDisconnected, sequenceMode)
}

func recoverImportantPacketQueueSpace_4E52B0() int32 {
	return importantQueue.recoverImportantPacketQueueSpace_4E52B0()
}

func (q *ImportantPacketQueue) Replace_4E5450(recipient int, payload []byte, related *server.Object, removeIfDisconnected int) int {
	return int(q.replaceQueuedImportantPacket_4E5450(int32(recipient), payload, related, int32(removeIfDisconnected)))
}

func replaceQueuedImportantPacket_4E5450(recipient int32, payload []byte, related *server.Object, removeIfDisconnected int32) int32 {
	return importantQueue.replaceQueuedImportantPacket_4E5450(recipient, payload, related, removeIfDisconnected)
}

func supersedeImportantPackets_4E5460(recipient int32, opcode byte) {
	importantQueue.supersedeImportantPackets_4E5460(recipient, opcode)
}

func adjustImportantResendRate_4E5670(playerIndex uint8) uint32 {
	return importantQueue.adjustImportantResendRate_4E5670(playerIndex)
}

func QueueImportantPacket_4E5030(recipient int, packet []byte, relatedObject *server.Object, removeIfDisconnected, sequenceMode int) int {
	return importantQueue.Queue_4E5030(recipient, packet, relatedObject, removeIfDisconnected, sequenceMode)
}

func (q *ImportantPacketQueue) Queue_4E5030(recipient int, packet []byte, relatedObject *server.Object, removeIfDisconnected, sequenceMode int) int {
	return int(q.enqueueImportantPacket_4E5030(
		int32(recipient), packet, relatedObject, int32(removeIfDisconnected), uint8(sequenceMode),
	))
}

// Deprecated: Use QueueImportantPacket_4E5030.
func Nox_xxx_netSendPacket_4E5030(recipient int, packet []byte, relatedObject *server.Object, removeIfDisconnected, sequenceMode int) int {
	return QueueImportantPacket_4E5030(recipient, packet, relatedObject, removeIfDisconnected, sequenceMode)
}

func FlushImportantPackets_4E5770(playerIndex byte, messageKind int) {
	importantQueue.Flush_4E5770(playerIndex, messageKind)
}

func (q *ImportantPacketQueue) Flush_4E5770(playerIndex byte, messageKind int) {
	q.flushImportantPackets_4E5770(playerIndex, int32(messageKind))
}

// Deprecated: Use FlushImportantPackets_4E5770.
func Nox_xxx_netImportant_4E5770(playerIndex byte, messageKind int) {
	FlushImportantPackets_4E5770(playerIndex, messageKind)
}
