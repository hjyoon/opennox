package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

const (
	importantSequenceHeaderSize_4E599E    = 4
	importantSequenceScratchOffset_7526B8 = 0x7526B8 - 0x5D4594 // GAME.EXE 004E5950 starts the sequenced payload here.
)

func flushImportantPackets_4E5770(playerIndex uint8, messageKind int32) {
	rates := importantRateTable_752758()
	if int(playerIndex) >= len(rates) {
		return
	}
	player := importantPlayerByIndHook(ntype.PlayerInd(playerIndex))
	if player != nil && importantGameHostHook() && player.StatusFlags&server.PlayerStatusMapReady == 0 {
		return
	}

	rate := &rates[playerIndex]
	clientMask := uint32(1) << playerIndex
	var resent int
	headerPending := true
	var prev *importantPacket
	for packet := importantQueue.last; packet != nil; packet = prev {
		prev = packet.prev
		related := packet.relatedObject
		if related != nil && related.Flags().Has(object.FlagDestroyed) {
			setImportantRelatedObject(packet, nil)
			related = nil
		}

		if packet.acknowledgedMask&clientMask != 0 {
			continue
		}
		recipient := uint8(packet.recipient)
		if (recipient&server.ImportantExcludeRecipient == 0 && recipient != playerIndex) ||
			(recipient != server.ImportantBroadcastRecipient && recipient&server.ImportantExcludeRecipient != 0 &&
				recipient&server.ImportantExcludedIndexMask == playerIndex) {
			continue
		}
		if (related != nil && related.KnownPlayerMask&uint32(clientMask) == 0) ||
			(packet.removeIfDisconnected != 0 && importantRecipientMaskC()&uint32(clientMask) == 0) {
			acknowledgeImportantPacket(clientMask, packet, int32(playerIndex))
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
				binary.LittleEndian.PutUint32(header[1:], gameFrame())
				length = len(header)
			}
			if !importantNetSendHook(playerIndex, int(messageKind), header[:length]) {
				return
			}
			headerPending = false
		}

		size := int(packet.payloadSize)
		payload := packet.payload[:size]
		if packet.sequenceMode != server.ImportantPacketUnsequenced {
			scratch := memmap.PtrT[[importantSequenceHeaderSize_4E599E + importantPacketPayloadLimit_4E505E]byte](0x5D4594, importantSequenceScratchOffset_7526B8)
			scratch[0] = byte(netmsg.MSG_SEQ_IMPORTANT)
			binary.LittleEndian.PutUint16(scratch[1:], packet.sequence[playerIndex])
			scratch[3] = byte(size)
			copy(scratch[importantSequenceHeaderSize_4E599E:], payload)
			payload = scratch[:importantSequenceHeaderSize_4E599E+size]
		}
		if importantNetSendHook(playerIndex, int(messageKind), payload) {
			packet.sentMask |= clientMask
			updateRate := importantRateGetHook()
			interval := uint32(rate.resendInterval)
			packet.retryDelay[playerIndex] = uint8((gameFPS() * interval) / updateRate)
			packet.lastSendFrame[playerIndex] = gameFrame()
			if importantReplayReadHook() {
				acknowledgeImportantPacket(clientMask, packet, int32(playerIndex))
			}
		}
	}

	if importantGameHostHook() {
		frame := gameFrame()
		interval := uint32(rate.resendInterval)
		if frame%(gameFPS()*interval) == 0 {
			importantRateAdjustHook(playerIndex)
		}
	}
}
