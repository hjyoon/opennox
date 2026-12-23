package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func importantRecipientExclusion_4E5035(recipient int32) (excludesPlayer, noRecipients bool) {
	excludesPlayer = recipient != server.ImportantBroadcastRecipient && recipient&server.ImportantExcludeRecipient != 0
	return excludesPlayer, excludesPlayer && importantRecipientMaskC()&^(1<<(uint32(recipient)&31)) == 0
}

func enqueueImportantPacket_4E5030(
	recipient int32, payload []byte,
	relatedObject *server.Object, removeIfDisconnected int32, sequenceMode uint8,
) int32 {
	excludesPlayer, noRecipients := importantRecipientExclusion_4E5035(recipient)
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

	pool := alloc.AsClassT[importantPacket](importantAllocClassC())
	if pool.Class == nil {
		capacity := 256
		if noxflags.HasGame(noxflags.GameModeCoop) {
			capacity = 512
		} else if noxflags.HasGame(noxflags.GameHost) {
			capacity = 3072
		}
		setImportantCapacityC(uint32(capacity))
		if noxflags.HasGame(noxflags.GameModeCoop) {
			pool = alloc.NewDynamicClassT("importantClass", importantPacket{}, capacity)
		} else {
			pool = alloc.NewClassT("importantClass", importantPacket{}, capacity)
		}
		setImportantAllocClassC(pool.UPtr())
	}
	packet := pool.NewObject()
	if packet == nil {
		if recoverImportantPacketQueueSpace_4E52B0() != 1 {
			return 0
		}
		pool = alloc.AsClassT[importantPacket](importantAllocClassC())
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
	packet.recipientMask = uint32(importantRecipientMaskC())
	clear(packet.lastSendFrame[:])
	packet.createdFrame = uint32(gameFrame())
	clear(packet.sequence[:])

	if packet.sequenceMode != server.ImportantPacketUnsequenced {
		counters := importantSendCounters_7528E8()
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

	first := importantQueue.first
	setImportantPrev(packet, nil)
	setImportantNext(packet, first)
	if first == nil {
		setImportantLast(packet)
	} else {
		setImportantPrev(first, packet)
	}
	setImportantFirst(packet)
	return 1
}

func recoverImportantPacketQueueSpace_4E52B0() int32 {
	var oldest *importantPacket
	oldestFrame := uint32(999999999)
	var playerCounts [len(importantPacket{}.sequence)]uint16
	kickIndex := -1
	var mostPackets uint16
	for packet := importantQueue.first; packet != nil; packet = packet.next {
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
		kickPlayerDueToRate(int32(kickIndex))
	}
	if oldest == nil {
		return 0
	}
	// The kick can acknowledge and free the same packet selected for eviction.
	if pool := alloc.AsClass(importantAllocClassC()); pool.HasActiveObject(unsafe.Pointer(oldest)) {
		removeImportantPacket(oldest)
	}
	return 1
}

func replaceQueuedImportantPacket_4E5450(
	recipient int32, payload []byte,
	related *server.Object, removeIfDisconnected int32,
) int32 {
	if len(payload) == 0 {
		return 0
	}
	supersedeImportantPackets_4E5460(recipient, payload[0])
	return enqueueImportantPacket_4E5030(recipient, payload, related, removeIfDisconnected, server.ImportantPacketUnsequenced)
}

func supersedeImportantPackets_4E5460(recipient int32, opcode byte) {
	for packet := importantQueue.first; packet != nil; {
		next := packet.next
		if opcode == packet.payload[0] {
			if recipient == server.ImportantBroadcastRecipient || recipient&server.ImportantExcludeRecipient != 0 {
				removeImportantPacket(packet)
			} else {
				mask := uint32(1) << (uint32(recipient) & 31)
				acknowledgeImportantPacket(mask, packet, recipient)
			}
		}
		packet = next
	}
}

func adjustImportantResendRate_4E5670(playerIndex uint8) uint32 {
	rates := importantRateTable_752758()
	if int(playerIndex) >= len(rates) {
		return 0
	}
	clientMask := uint32(1) << playerIndex
	var pending int32
	importantPlayerByIndHook(ntype.PlayerInd(playerIndex))
	for packet := importantQueue.last; packet != nil; packet = packet.prev {
		if packet.acknowledgedMask&clientMask != 0 {
			continue
		}
		recipient := uint8(packet.recipient)
		if recipient == server.ImportantBroadcastRecipient || (recipient&server.ImportantExcludeRecipient == 0 && recipient == uint8(playerIndex)) ||
			(recipient&server.ImportantExcludeRecipient != 0 && recipient&server.ImportantExcludedIndexMask != uint8(playerIndex)) {
			pending++
		}
	}

	rate := &rates[playerIndex]
	if importantRateGetHook() != uint32(rate.updateRate) {
		rate.updateRate = uint8(importantRateGetHook())
	}
	if pending > int32(rate.threshold) {
		rate.resendInterval++
		if rate.resendInterval > 5 {
			if rate.resendsPerUpdate == 2 {
				kickPlayerDueToRate(int32(playerIndex))
			}
			rate.resendInterval = 5
			rate.resendsPerUpdate = 2
		}
		rate.updateRate = uint8(importantRateGetHook())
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
	return uint32(updateImportantRateControl_4E4E50(int32(playerIndex)))
}

func QueueImportantPacket_4E5030(recipient int, packet []byte, relatedObject *server.Object, removeIfDisconnected, sequenceMode int) int {
	return int(enqueueImportantPacket_4E5030(
		int32(recipient), packet, relatedObject, int32(removeIfDisconnected), uint8(sequenceMode),
	))
}

// Deprecated: Use QueueImportantPacket_4E5030.
func Nox_xxx_netSendPacket_4E5030(recipient int, packet []byte, relatedObject *server.Object, removeIfDisconnected, sequenceMode int) int {
	return QueueImportantPacket_4E5030(recipient, packet, relatedObject, removeIfDisconnected, sequenceMode)
}

func FlushImportantPackets_4E5770(playerIndex byte, messageKind int) {
	flushImportantPackets_4E5770(playerIndex, int32(messageKind))
}

// Deprecated: Use FlushImportantPackets_4E5770.
func Nox_xxx_netImportant_4E5770(playerIndex byte, messageKind int) {
	FlushImportantPackets_4E5770(playerIndex, messageKind)
}
