package legacy

/*
#include "GAME3_3.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func importantListHeadsC() (first, last uint32) {
	return uint32(legacyAddressableWords.dword_5d4594_1565512), uint32(legacyAddressableWords.dword_5d4594_1565516)
}

func setImportantListHeadsC(first, last uint32) {
	legacyAddressableWords.dword_5d4594_1565512 = uint32(first)
	legacyAddressableWords.dword_5d4594_1565516 = uint32(last)
}

func importantPacketSizeC() uintptr {
	return uintptr(C.sizeof_nox_important_packet_t)
}

func importantNativeListC() (first, last unsafe.Pointer) {
	return unsafe.Pointer(importantQueue.first), unsafe.Pointer(importantQueue.last)
}

func setImportantNativeListC(first, last unsafe.Pointer) {
	setImportantFirst((*importantPacketC)(first))
	setImportantLast((*importantPacketC)(last))
}

func importantPacketRelatedObjectC(packet unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*importantPacketC)(packet).related_object)
}

func setImportantPacketRelatedObjectC(packet, object unsafe.Pointer) {
	setImportantRelatedObject((*importantPacketC)(packet), (*server.Object)(object))
}

func importantPacketNextC(packet unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*importantPacketC)(packet).next)
}

func importantPacketPrevC(packet unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*importantPacketC)(packet).prev)
}

func setImportantPacketNextC(packet, next unsafe.Pointer) {
	setImportantNext((*importantPacketC)(packet), (*importantPacketC)(next))
}

func setImportantPacketPrevC(packet, prev unsafe.Pointer) {
	setImportantPrev((*importantPacketC)(packet), (*importantPacketC)(prev))
}

func cleanupImportantPacketsC() int {
	return int(C.sub_4E4F80())
}

func removeImportantPacketC(packet unsafe.Pointer) {
	C.sub_4E4FC0((*C.nox_important_packet_t)(packet))
}

func acknowledgeImportantPacketC(clientMask uint32, packet *importantPacketC, playerIndex int) {
	C.sub_4E54D0(C.uint32_t(clientMask), (*C.nox_important_packet_t)(unsafe.Pointer(packet)), C.int(playerIndex))
}

func acknowledgeImportantFrameC(playerIndex uint8, frame uint32) int {
	return int(C.nox_net_importantACK_4E55A0(C.uint8_t(playerIndex), C.uint32_t(frame)))
}

func cleanupImportantPlayerPacketsC(playerIndex uint8) int {
	return int(C.sub_4E55F0(C.uint8_t(playerIndex)))
}

func Sub_4E5630(playerIndex ntype.PlayerInd) (offset, threshold, resendInterval, resendsPerUpdate uint32) {
	offset = readImportantRateControlC(uint8(playerIndex), &threshold, &resendInterval, &resendsPerUpdate)
	return offset, threshold, resendInterval, resendsPerUpdate
}

func readImportantRateControlC(playerIndex uint8, threshold, interval, resends *uint32) uint32 {
	return uint32(C.sub_4E5630(
		C.uint8_t(playerIndex), (*C.uint32_t)(threshold), (*C.uint32_t)(interval), (*C.uint32_t)(resends),
	))
}

func adjustImportantRateC(playerIndex uint8) uint32 {
	return uint32(C.nox_xxx_importantCheckRate2_4E5670(C.uint8_t(playerIndex)))
}

func sendQueuedImportantC(playerIndex uint8, messageKind int) {
	C.nox_xxx_netImportant_4E5770(C.uint8_t(playerIndex), C.int(messageKind))
}

func importantFreeSlotsC() uint32 {
	return uint32(C.nox_xxx_importantFreeSlots_4E5A90())
}

func importantNoopC(p unsafe.Pointer) {
	C.nox_xxx_noop_4E5AB0(C.nox_important_payload_t(p))
}

func checkImportantRateC() int {
	return int(C.nox_xxx_importantCheckRate_4E52B0())
}

func kickPlayerDueToRateC(playerIndex int) int {
	return int(C.nox_xxx_playerKickDueToRate_4E5360(C.int(playerIndex)))
}

func cloneImportantPayload(payload []byte) (unsafe.Pointer, func()) {
	if len(payload) == 0 {
		return nil, nil
	}
	buf, free := alloc.CloneSlice(payload)
	return unsafe.Pointer(&buf[0]), free
}

func sendImportantPacketC(recipient int, payload []byte, relatedObject unsafe.Pointer, removeIfDisconnected int, sequenceEnabled bool) int {
	data, free := cloneImportantPayload(payload)
	if free != nil {
		defer free()
	}
	var sequence C.char
	if sequenceEnabled {
		sequence = 1
	}
	return int(C.nox_xxx_netSendPacket_4E5030(
		C.int(recipient), C.nox_important_payload_t(data), C.int(len(payload)), (*C.nox_object_t)(relatedObject),
		C.int(removeIfDisconnected), sequence,
	))
}

type importantPacketWrapperKind uint8

const (
	importantPacketSequenceDisabled importantPacketWrapperKind = iota
	importantPacketSequenceEnabled
	importantPacketReplaceExisting
)

func sendImportantPacketWrapperC(recipient int, payload []byte, relatedObject unsafe.Pointer, removeIfDisconnected int, kind importantPacketWrapperKind) int {
	data, free := cloneImportantPayload(payload)
	if free != nil {
		defer free()
	}
	switch kind {
	case importantPacketSequenceEnabled:
		return int(C.nox_xxx_netSendPacket1_4E5390(
			C.int(recipient), C.nox_important_payload_t(data), C.int(len(payload)), (*C.nox_object_t)(relatedObject), C.int(removeIfDisconnected),
		))
	case importantPacketReplaceExisting:
		return int(C.sub_4E5450(
			C.int(recipient), C.nox_important_payload_t(data), C.int(len(payload)), (*C.nox_object_t)(relatedObject), C.int(removeIfDisconnected),
		))
	case importantPacketSequenceDisabled:
		return int(C.nox_xxx_netSendPacket0_4E5420(
			C.int(recipient), C.nox_important_payload_t(data), C.int(len(payload)), (*C.nox_object_t)(relatedObject), C.int(removeIfDisconnected),
		))
	default:
		panic("invalid important-packet wrapper kind")
	}
}

func updateImportantRateControlC(ind int) int32 {
	return int32(C.sub_4E4E50(C.int(ind)))
}

func resetImportantPlayerCounterC(ind int) int {
	return int(C.sub_4E4F30(C.int(ind)))
}
