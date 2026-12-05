package legacy

import "github.com/opennox/opennox/v1/common/ntype"

func acknowledgeImportantPacket(clientMask uint32, packet *importantPacket, playerIndex int32) {
	if related := packet.related_object; related != nil {
		kind := packet.payload[0]
		if kind >= 0x31 && kind <= 0x33 {
			related.KnownPlayerMask &^= uint32(clientMask)
		}
	}
	active := uint32(importantRecipientMaskC()) & packet.recipient_mask
	recipient := uint8(packet.recipient)
	if recipient&0x80 == 0 {
		if int32(recipient) == playerIndex {
			removeImportantPacket(packet)
		}
		return
	}
	if recipient != 0xff {
		active &^= 1 << (recipient & 31)
	}
	packet.acknowledged_mask |= clientMask
	if active&packet.acknowledged_mask == active {
		removeImportantPacket(packet)
	}
}

func acknowledgeImportantFrame(playerIndex uint8, frame uint32) int32 {
	if int(playerIndex) >= len(importantPacket{}.last_send_frame) {
		return 0
	}
	mask := uint32(1) << (playerIndex & 31)
	for packet := importantQueue.first; packet != nil; {
		matches := packet.last_send_frame[playerIndex] == frame
		next := packet.next
		if matches {
			acknowledgeImportantPacket(mask, packet, int32(playerIndex))
		}
		packet = next
	}
	return 0
}

func clearImportantPacketRecipient_4E55F0(playerIndex uint8) int32 {
	mask := uint32(1) << (playerIndex & 31)
	for packet := importantQueue.first; packet != nil; {
		next := packet.next
		acknowledgeImportantPacket(mask, packet, int32(playerIndex))
		packet = next
	}
	return 0
}

func readImportantRateControl_4E5630(playerIndex uint8, threshold, interval, resends *uint32) uint32 {
	rate := &importantRateTable_752758()[playerIndex]
	*threshold = rate.threshold
	*interval = uint32(rate.resend_interval)
	*resends = uint32(rate.resends_per_update)
	return 12 * uint32(playerIndex)
}

func importantFreeSlots() uint32 {
	var count uint32
	for packet := importantQueue.first; packet != nil; packet = packet.next {
		count++
	}
	return uint32(importantCapacityC() - count)
}

func ReadImportantRateControl_4E5630(playerIndex ntype.PlayerInd) (offset, threshold, resendInterval, resendsPerUpdate uint32) {
	offset = readImportantRateControl_4E5630(uint8(playerIndex), &threshold, &resendInterval, &resendsPerUpdate)
	return offset, threshold, resendInterval, resendsPerUpdate
}
