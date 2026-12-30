package legacy

/*
#include "GAME3_3.h"
*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func sendImportantPacketBytes(recipient C.int, packet []byte, removeIfDisconnected, sequenced bool) C.int {
	return C.int(enqueueImportantPacket_4E5030(int32(recipient), packet, nil,
		int32(bool2int(removeIfDisconnected)), uint8(bool2int(sequenced))))
}

//export nox_xxx_netSendPacket1_4E5390
func nox_xxx_netSendPacket1_4E5390(
	recipient C.int, payload C.nox_important_payload_t, size C.int,
	related *C.nox_object_t, removeIfDisconnected C.int,
) C.int {
	return nox_xxx_netSendPacket_4E5030(recipient, payload, size, related, removeIfDisconnected, server.ImportantPacketSequenced)
}

//export nox_xxx_netClientSend2_4E53C0
func nox_xxx_netClientSend2_4E53C0(
	recipient C.int, payload C.nox_important_payload_t, size C.int,
	related *C.nox_object_t, removeIfDisconnected C.int,
) C.int {
	if noxflags.HasGame(noxflags.GameHost) {
		nox_netlist_addToMsgListCli_40EBC0(int32(recipient), 0, (*C.uchar)(unsafe.Pointer(payload)), int32(size))
		return 1
	}
	if recipient == server.ImportantBroadcastRecipient || recipient&server.ImportantExcludeRecipient != 0 {
		return 0
	}
	return nox_xxx_netSendPacket0_4E5420(recipient, payload, size, related, removeIfDisconnected)
}

//export nox_xxx_netSendPacket0_4E5420
func nox_xxx_netSendPacket0_4E5420(
	recipient C.int, payload C.nox_important_payload_t, size C.int,
	related *C.nox_object_t, removeIfDisconnected C.int,
) C.int {
	return nox_xxx_netSendPacket_4E5030(recipient, payload, size, related, removeIfDisconnected, server.ImportantPacketUnsequenced)
}

var (
	_ [C.sizeof_nox_important_packet_t - unsafe.Sizeof(importantPacket{})]struct{}
	_ [unsafe.Sizeof(importantPacket{}) - C.sizeof_nox_important_packet_t]struct{}
	_ [C.sizeof_nox_important_rate_control_t - unsafe.Sizeof(importantRateEntry{})]struct{}
	_ [unsafe.Sizeof(importantRateEntry{}) - C.sizeof_nox_important_rate_control_t]struct{}
)

//export nox_xxx_netSendPacket_4E5030
func nox_xxx_netSendPacket_4E5030(recipient C.int, payload C.nox_important_payload_t, size C.int,
	related *C.nox_object_t, removeIfDisconnected C.int, sequenceMode C.char,
) C.int {
	if size < 0 || size > importantPacketPayloadLimit_4E505E || (size != 0 && payload == nil) {
		// GAME.EXE 004E5058 skips an empty exclusion before checking the payload.
		_, noRecipients := importantRecipientExclusion_4E5035(int32(recipient))
		return C.int(bool2int(noRecipients))
	}
	packet := unsafe.Slice((*byte)(unsafe.Pointer(payload)), int(size))
	return C.int(enqueueImportantPacket_4E5030(int32(recipient), packet,
		asObjectS(related), int32(removeIfDisconnected), uint8(sequenceMode)))
}

//export sub_4E5450
func sub_4E5450(recipient C.int, payload C.nox_important_payload_t, size C.int, related *C.nox_object_t, remove C.int) C.int {
	if payload == nil {
		return 0
	}
	// GAME.EXE 004E545A reads the opcode before 004E54C2 submits the replacement.
	supersedeImportantPackets_4E5460(int32(recipient), *(*byte)(unsafe.Pointer(payload)))
	return nox_xxx_netSendPacket0_4E5420(recipient, payload, size, related, remove)
}

//export sub_4E54D0
func sub_4E54D0(mask C.uint32_t, packet *C.nox_important_packet_t, index C.int) {
	acknowledgeImportantPacket_4E54D0(uint32(mask), (*importantPacket)(unsafe.Pointer(packet)), int32(index))
}

//export nox_net_importantACK_4E55A0
func nox_net_importantACK_4E55A0(index C.uint8_t, frame C.uint32_t) C.int {
	return C.int(acknowledgeImportantFrame(uint8(index), uint32(frame)))
}

//export sub_4E55F0
func sub_4E55F0(playerIndex C.uint8_t) C.int {
	return C.int(clearImportantPacketRecipient_4E55F0(uint8(playerIndex)))
}

//export sub_4E5630
func sub_4E5630(index C.uint8_t, threshold, interval, resends *C.uint32_t) C.uint32_t {
	return C.uint32_t(readImportantRateControl_4E5630(uint8(index),
		(*uint32)(unsafe.Pointer(threshold)), (*uint32)(unsafe.Pointer(interval)), (*uint32)(unsafe.Pointer(resends))))
}

//export nox_xxx_importantFreeSlots_4E5A90
func nox_xxx_importantFreeSlots_4E5A90() C.uint32_t { return C.uint32_t(importantFreeSlots()) }

//export sub_4E4DE0
func sub_4E4DE0() C.int { return C.int(resetImportantPacketQueue_4E4DE0()) }

//export sub_4E4E50
func sub_4E4E50(index C.int) C.int { return C.int(updateImportantRateControl_4E4E50(int32(index))) }

//export sub_4E4ED0
func sub_4E4ED0() C.int { return C.int(resetImportantSendCounters_4E4ED0()) }

//export sub_4E4EF0
func sub_4E4EF0() C.int { return C.int(resetImportantRateControls_4E4EF0()) }

//export sub_4E4F30
func sub_4E4F30(index C.int) C.int { return C.int(resetImportantPlayerCounter_4E4F30(int32(index))) }

//export nox_xxx_playerResetImportantCtr_4E4F40
func nox_xxx_playerResetImportantCtr_4E4F40(index C.int) C.int {
	return C.int(resetImportantPlayerRate_4E4F40(int32(index)))
}

//export sub_4E4F80
func sub_4E4F80() C.int { return C.int(purgeImportantObjectPackets_4E4F80()) }

//export sub_4E4FC0
func sub_4E4FC0(packet *C.nox_important_packet_t) {
	removeImportantPacket_4E4FC0((*importantPacket)(unsafe.Pointer(packet)))
}

//export nox_xxx_netImportant_4E5770
func nox_xxx_netImportant_4E5770(index C.uint8_t, kind C.int) {
	flushImportantPackets_4E5770(uint8(index), int32(kind))
}

//export nox_xxx_importantCheckRate_4E52B0
func nox_xxx_importantCheckRate_4E52B0() C.int {
	return C.int(recoverImportantPacketQueueSpace_4E52B0())
}

//export nox_xxx_playerKickDueToRate_4E5360
func nox_xxx_playerKickDueToRate_4E5360(index C.int) C.int {
	return C.int(kickPlayerDueToRate(int32(index)))
}

//export nox_xxx_importantCheckRate2_4E5670
func nox_xxx_importantCheckRate2_4E5670(index C.uint8_t) C.uint32_t {
	return C.uint32_t(adjustImportantResendRate_4E5670(uint8(index)))
}
