package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
*/
import "C"

import (
	"encoding/binary"
	"unsafe"
)

//export nox_xxx_netSendFlagStatus_4D95A0
func nox_xxx_netSendFlagStatus_4D95A0(recipient C.int, id, state, flagIndex C.char, carrier C.short) C.int {
	packet := [6]byte{0xd8, byte(state), byte(id), byte(flagIndex)}
	binary.LittleEndian.PutUint16(packet[4:], uint16(carrier))
	return sendImportantPacketBytes(recipient, packet[:], true, true)
}

//export nox_xxx_netSendBallStatus_4D95F0
func nox_xxx_netSendBallStatus_4D95F0(recipient C.int, state C.char, code C.short) C.int {
	packet := [4]byte{0xd9, byte(state)}
	binary.LittleEndian.PutUint16(packet[2:], uint16(code))
	return sendImportantPacketBytes(recipient, packet[:], true, true)
}

//export nox_xxx_netReportSpellStat_4D9630
func nox_xxx_netReportSpellStat_4D9630(recipient, spell C.int, status C.char) C.int {
	packet := [6]byte{0: 0xdf, 5: byte(status)}
	binary.LittleEndian.PutUint32(packet[1:5], uint32(spell))
	return sendImportantPacketBytes(recipient, packet[:], true, false)
}

//export nox_xxx_netSendSecondaryWeapon_4D9670
func nox_xxx_netSendSecondaryWeapon_4D9670(recipient C.int, unit *C.uint32_t, status C.char) C.int {
	return C.int(sendSavedSecondaryWeapon(int32(recipient), AsObjectP(unsafe.Pointer(unit)), byte(status)))
}

//export nox_xxx_netMsgLastQuiver_4D96B0
func nox_xxx_netMsgLastQuiver_4D96B0(recipient C.int, unit *C.uint32_t) C.int {
	return C.int(sendSavedQuiver(int32(recipient), AsObjectP(unsafe.Pointer(unit))))
}

//export nox_xxx_netMsgInventoryLoaded_4D96E0
func nox_xxx_netMsgInventoryLoaded_4D96E0(recipient C.int) C.int {
	return C.int(sendInventoryLoaded(int32(recipient)))
}

//export nox_xxx_netFriendAddRemove_4D97A0
func nox_xxx_netFriendAddRemove_4D97A0(recipient C.int, unit *nox_object_t, add C.int) C.int {
	return C.int(sendObjectFriend(int32(recipient), asObjectS(unit), add == 1))
}

//export sub_4D97E0
func sub_4D97E0(recipient C.int) C.int {
	return sendImportantPacketBytes(recipient, []byte{54}, true, true)
}

//export nox_xxx_netMsgFadeBeginPlayer
func nox_xxx_netMsgFadeBeginPlayer(recipient, direction, flag C.int) C.int {
	return C.int(sendFadeBeginPlayer(int32(recipient), direction != 0, flag != 0))
}

//export nox_xxx_netReportDestroyObject_5289D0
func nox_xxx_netReportDestroyObject_5289D0(unit *nox_object_t) {
	Nox_xxx_netReportDestroyObject_5289D0(asObjectS(unit))
}
