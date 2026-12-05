package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func acknowledgeImportantPacket(clientMask uint32, packet *importantPacket, playerIndex int32) {
	if related := packet.relatedObject; related != nil {
		opcode := netmsg.Op(packet.payload[0])
		if opcode >= netmsg.MSG_DESTROY_OBJECT && opcode <= netmsg.MSG_OBJECT_IN_SHADOWS {
			related.KnownPlayerMask &^= uint32(clientMask)
		}
	}
	active := uint32(importantRecipientMaskC()) & packet.recipientMask
	recipient := uint8(packet.recipient)
	if recipient&server.ImportantExcludeRecipient == 0 {
		if int32(recipient) == playerIndex {
			removeImportantPacket(packet)
		}
		return
	}
	if recipient != server.ImportantBroadcastRecipient {
		active &^= 1 << (recipient & 31)
	}
	packet.acknowledgedMask |= clientMask
	if active&packet.acknowledgedMask == active {
		removeImportantPacket(packet)
	}
}

func acknowledgeImportantFrame(playerIndex uint8, frame uint32) int32 {
	if int(playerIndex) >= len(importantPacket{}.lastSendFrame) {
		return 0
	}
	mask := uint32(1) << (playerIndex & 31)
	for packet := importantQueue.first; packet != nil; {
		matches := packet.lastSendFrame[playerIndex] == frame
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
	*interval = uint32(rate.resendInterval)
	*resends = uint32(rate.resendsPerUpdate)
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
