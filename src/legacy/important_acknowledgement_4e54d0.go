package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func (q *ImportantPacketQueue) acknowledgeImportantPacket_4E54D0(clientMask uint32, packet *importantPacket, playerIndex int32) {
	if related := packet.relatedObject; related != nil {
		opcode := netmsg.Op(packet.payload[0])
		if opcode >= netmsg.MSG_DESTROY_OBJECT && opcode <= netmsg.MSG_OBJECT_IN_SHADOWS {
			related.KnownPlayerMask &^= uint32(clientMask)
		}
	}
	active := q.RecipientMask_85B404() & packet.recipientMask
	recipient := uint8(packet.recipient)
	if recipient&server.ImportantExcludeRecipient == 0 {
		if int32(recipient) == playerIndex {
			q.removeImportantPacket_4E4FC0(packet)
		}
		return
	}
	if recipient != server.ImportantBroadcastRecipient {
		active &^= 1 << (recipient & 31)
	}
	packet.acknowledgedMask |= clientMask
	if active&packet.acknowledgedMask == active {
		q.removeImportantPacket_4E4FC0(packet)
	}
}

func (q *ImportantPacketQueue) acknowledgeImportantFrame(playerIndex uint8, frame uint32) int32 {
	if int(playerIndex) >= len(importantPacket{}.lastSendFrame) {
		return 0
	}
	mask := uint32(1) << (playerIndex & 31)
	for packet := q.first; packet != nil; {
		matches := packet.lastSendFrame[playerIndex] == frame
		next := packet.next
		if matches {
			q.acknowledgeImportantPacket_4E54D0(mask, packet, int32(playerIndex))
		}
		packet = next
	}
	return 0
}

func (q *ImportantPacketQueue) clearImportantPacketRecipient_4E55F0(playerIndex uint8) int32 {
	mask := uint32(1) << (playerIndex & 31)
	for packet := q.first; packet != nil; {
		next := packet.next
		q.acknowledgeImportantPacket_4E54D0(mask, packet, int32(playerIndex))
		packet = next
	}
	return 0
}

func (q *ImportantPacketQueue) readImportantRateControl_4E5630(playerIndex uint8, threshold, interval, resends *uint32) uint32 {
	rate := &q.rateControls[playerIndex]
	*threshold = rate.threshold
	*interval = uint32(rate.resendInterval)
	*resends = uint32(rate.resendsPerUpdate)
	return 12 * uint32(playerIndex)
}

func (q *ImportantPacketQueue) importantFreeSlots() uint32 {
	var count uint32
	for packet := q.first; packet != nil; packet = packet.next {
		count++
	}
	return uint32(q.capacity - count)
}

func (q *ImportantPacketQueue) ReadRateControl_4E5630(playerIndex ntype.PlayerInd) (offset, threshold, resendInterval, resendsPerUpdate uint32) {
	offset = q.readImportantRateControl_4E5630(uint8(playerIndex), &threshold, &resendInterval, &resendsPerUpdate)
	return offset, threshold, resendInterval, resendsPerUpdate
}

func (q *ImportantPacketQueue) AcknowledgeFrame_4E55A0(playerIndex ntype.PlayerInd, frame uint32) {
	q.acknowledgeImportantFrame(uint8(playerIndex), frame)
}

func (q *ImportantPacketQueue) ClearRecipient_4E55F0(playerIndex ntype.PlayerInd) {
	q.clearImportantPacketRecipient_4E55F0(uint8(playerIndex))
}

func acknowledgeImportantPacket_4E54D0(clientMask uint32, packet *importantPacket, playerIndex int32) {
	importantQueue.acknowledgeImportantPacket_4E54D0(clientMask, packet, playerIndex)
}

func acknowledgeImportantFrame(playerIndex uint8, frame uint32) int32 {
	return importantQueue.acknowledgeImportantFrame(playerIndex, frame)
}

func clearImportantPacketRecipient_4E55F0(playerIndex uint8) int32 {
	return importantQueue.clearImportantPacketRecipient_4E55F0(playerIndex)
}

func readImportantRateControl_4E5630(playerIndex uint8, threshold, interval, resends *uint32) uint32 {
	return importantQueue.readImportantRateControl_4E5630(playerIndex, threshold, interval, resends)
}

func importantFreeSlots() uint32 {
	return importantQueue.importantFreeSlots()
}

func ReadImportantRateControl_4E5630(playerIndex ntype.PlayerInd) (offset, threshold, resendInterval, resendsPerUpdate uint32) {
	return importantQueue.ReadRateControl_4E5630(playerIndex)
}
