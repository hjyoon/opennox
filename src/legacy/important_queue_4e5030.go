package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func sendImportantPacketNative(
	recipient int32, payload unsafe.Pointer, size int32,
	related *server.Object, removeIfDisconnected int32, sequenceEnabled uint8,
) int32 {
	excludesPlayer := recipient != 0xff && recipient&0x80 != 0
	if excludesPlayer && importantRecipientMaskC()&^(1<<(uint32(recipient)&31)) == 0 {
		return 1
	}
	if size < 0 || size > int32(len(importantPacket{}.payload)) || (size != 0 && payload == nil) {
		return 0
	}
	if sequenceEnabled != 0 && recipient != 0xff && !excludesPlayer &&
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
		if checkImportantRate() != 1 {
			return 0
		}
		pool = alloc.AsClassT[importantPacket](importantAllocClassC())
		packet = pool.NewObject()
		if packet == nil {
			return 0
		}
	}

	destination := packet.payload[:size]
	copy(destination, unsafe.Slice((*byte)(payload), int(size)))
	packet.payload_size = uint8(size)
	setImportantRelatedObject(packet, related)
	packet.recipient = int8(recipient)
	packet.remove_if_disconnected = uint32(removeIfDisconnected)
	packet.sequence_enabled = uint8(sequenceEnabled)
	packet.sent_mask = 0
	packet.acknowledged_mask = 0
	packet.send_count = 0
	packet.recipient_mask = uint32(importantRecipientMaskC())
	clear(packet.last_send_frame[:])
	packet.created_frame = uint32(gameFrame())
	clear(packet.sequence[:])

	if packet.sequence_enabled != 0 {
		counters := importantSendCounters_7528E8()
		if recipient != 0xff && !excludesPlayer {
			packet.sequence[recipient] = counters[recipient]
			counters[recipient]++
		} else {
			mask := packet.recipient_mask
			if excludesPlayer && recipient&0x7f < int32(len(packet.sequence)) {
				mask &^= 1 << (recipient & 0x7f)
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

func checkImportantRate() int32 {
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
		if packet.created_frame < oldestFrame {
			oldest, oldestFrame = packet, packet.created_frame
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

func replaceImportantPacket(
	recipient int32, payload unsafe.Pointer, size int32,
	related *server.Object, removeIfDisconnected int32,
) int32 {
	if payload == nil {
		return 0
	}
	kind := *(*uint8)(payload)
	for packet := importantQueue.first; packet != nil; {
		next := packet.next
		if kind == packet.payload[0] {
			if recipient == 0xff || recipient&0x80 != 0 {
				removeImportantPacket(packet)
			} else {
				mask := uint32(1) << (uint32(recipient) & 31)
				acknowledgeImportantPacket(mask, packet, recipient)
			}
		}
		packet = next
	}
	return sendImportantPacketNative(recipient, payload, size, related, removeIfDisconnected, 0)
}

func adjustImportantRate(playerIndex uint8) uint32 {
	rates := importantRateTable_752758()
	if int(playerIndex) >= len(rates) {
		return 0
	}
	clientMask := uint32(1) << playerIndex
	var pending int32
	importantPlayerByIndHook(ntype.PlayerInd(playerIndex))
	for packet := importantQueue.last; packet != nil; packet = packet.prev {
		if packet.acknowledged_mask&clientMask != 0 {
			continue
		}
		recipient := uint8(packet.recipient)
		if recipient == 0xff || (recipient&0x80 == 0 && recipient == uint8(playerIndex)) ||
			(recipient&0x80 != 0 && recipient&0x7f != uint8(playerIndex)) {
			pending++
		}
	}

	rate := &rates[playerIndex]
	if importantRateGetHook() != uint32(rate.update_rate) {
		rate.update_rate = uint8(importantRateGetHook())
	}
	if pending > int32(rate.threshold) {
		rate.resend_interval++
		if rate.resend_interval > 5 {
			if rate.resends_per_update == 2 {
				kickPlayerDueToRate(int32(playerIndex))
			}
			rate.resend_interval = 5
			rate.resends_per_update = 2
		}
		rate.update_rate = uint8(importantRateGetHook())
	} else if lower := int32(rate.lower_threshold); lower > 0 && pending < lower {
		if rate.resends_per_update == 2 {
			rate.resends_per_update = 1
		} else {
			rate.resend_interval--
			if rate.resend_interval < 2 {
				rate.resend_interval = 2
			}
		}
	}
	return uint32(updateImportantRateControl_4E4E50(int32(playerIndex)))
}

func Nox_xxx_netSendPacket_4E5030(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
	return int(sendImportantPacketNative(
		int32(recipient), unsafe.Pointer(unsafe.SliceData(packet)), int32(len(packet)), related, int32(remove), uint8(sequence),
	))
}

func Nox_xxx_netImportant_4E5770(index byte, messageKind int) {
	sendQueuedImportant(index, int32(messageKind))
}
