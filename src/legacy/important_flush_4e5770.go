package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

const importantSequenceHeaderSize_4E599E = 4

func (q *ImportantPacketQueue) flushImportantPackets_4E5770(playerIndex uint8, messageKind int32) {
	rates := &q.rateControls
	if int(playerIndex) >= len(rates) {
		return
	}
	player := q.playerByIndex(ntype.PlayerInd(playerIndex))
	if player != nil && q.isGameHost() && player.StatusFlags&server.PlayerStatusMapReady == 0 {
		return
	}

	rate := &rates[playerIndex]
	clientMask := uint32(1) << playerIndex
	var resent int
	headerPending := true
	var prev *importantPacket
	for packet := q.last; packet != nil; packet = prev {
		prev = packet.prev
		related := packet.relatedObject
		if related != nil && related.Flags().Has(object.FlagDestroyed) {
			setImportantRelatedObject(packet, nil)
			related = nil
		}

		if packet.acknowledgedMask&clientMask != 0 || !packet.targetsPlayer(playerIndex) {
			continue
		}
		if (related != nil && related.KnownPlayerMask&clientMask == 0) ||
			(packet.removeIfDisconnected != 0 && q.RecipientMask_85B404()&clientMask == 0) {
			q.acknowledgeImportantPacket_4E54D0(clientMask, packet, int32(playerIndex))
			return
		}

		if packet.sentMask&clientMask != 0 {
			if packet.retryDelay[playerIndex] != 0 {
				packet.retryDelay[playerIndex]--
				continue
			}
			if resent >= int(rate.resendsPerUpdate) {
				continue
			}
			packet.sentMask &^= clientMask
			packet.resendCount++
			resent++
		}

		if headerPending {
			header := [5]byte{byte(netmsg.MSG_IMPORTANT)}
			length := 1
			if messageKind == int32(netlist.Kind0) || playerIndex == server.HostPlayerIndex {
				binary.LittleEndian.PutUint32(header[1:], q.frame())
				length = len(header)
			}
			if !q.send(playerIndex, int(messageKind), header[:length]) {
				return
			}
			headerPending = false
		}

		size := int(packet.payloadSize)
		payload := packet.payload[:size]
		if packet.sequenceMode != server.ImportantPacketUnsequenced {
			scratch := &q.sequenceBuffer
			scratch[0] = byte(netmsg.MSG_SEQ_IMPORTANT)
			binary.LittleEndian.PutUint16(scratch[1:], packet.sequence[playerIndex])
			scratch[3] = byte(size)
			copy(scratch[importantSequenceHeaderSize_4E599E:], payload)
			payload = scratch[:importantSequenceHeaderSize_4E599E+size]
		}
		if q.send(playerIndex, int(messageKind), payload) {
			packet.sentMask |= clientMask
			updateRate := q.resendUpdateRate()
			interval := uint32(rate.resendInterval)
			packet.retryDelay[playerIndex] = uint8((q.tickRate() * interval) / updateRate)
			packet.lastSendFrame[playerIndex] = q.frame()
			if q.isReplayRead() {
				q.acknowledgeImportantPacket_4E54D0(clientMask, packet, int32(playerIndex))
			}
		}
	}

	if q.isGameHost() {
		frame := q.frame()
		interval := uint32(rate.resendInterval)
		if frame%(q.tickRate()*interval) == 0 {
			q.adjustRateAfterFlush(playerIndex)
		}
	}
}

func flushImportantPackets_4E5770(playerIndex uint8, messageKind int32) {
	importantQueue.flushImportantPackets_4E5770(playerIndex, messageKind)
}
