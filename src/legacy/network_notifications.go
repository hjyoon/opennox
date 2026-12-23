package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_netClientSend2_4E53C0(recipient int, buf []byte, related *server.Object, removeIfDisconnected int) int {
	index := int32(recipient)
	if noxflags.HasGame(noxflags.GameHost) {
		GetServer().S().NetList.AddToMsgListCli(ntype.PlayerInd(index), netlist.Kind(0), buf)
		return 1
	}
	if index == 0xff || index&0x80 != 0 {
		return 0
	}
	return int(enqueueImportantPacket_4E5030(index, buf, related, int32(removeIfDisconnected), server.ImportantPacketUnsequenced))
}

func Nox_net_importantACK_4E55A0(playerIndex ntype.PlayerInd, frame uint32) {
	acknowledgeImportantFrame(uint8(playerIndex), frame)
}

func ClearImportantPacketRecipient_4E55F0(playerIndex ntype.PlayerInd) {
	clearImportantPacketRecipient_4E55F0(uint8(playerIndex))
}

func Nox_xxx_playerResetImportantCtr_4E4F40(playerIndex ntype.PlayerInd) int {
	return int(resetImportantPlayerRate_4E4F40(int32(playerIndex)))
}

// ResetImportantPlayerCounter_4E4F30 starts the player slot's sequence at zero.
func ResetImportantPlayerCounter_4E4F30(playerIndex ntype.PlayerInd) {
	resetImportantPlayerCounter_4E4F30(int32(playerIndex))
}

func Nox_xxx_netReportPlayerStatus_417630(player *server.Player) {
	netReportStatusNative417630(player)
}

func sendFadeBeginPlayer(recipient int32, direction, flag bool) int32 {
	packet := [3]byte{0xe4, byte(bool2int(direction)), byte(bool2int(flag))}
	return enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

func Nox_xxx_netMsgFadeBeginPlayer(recipient, direction, flag int) {
	sendFadeBeginPlayer(int32(recipient), int32(direction) != 0, int32(flag) != 0)
}

func sendObjectFriend(recipient int32, unit *server.Object, add bool) int32 {
	code := uint16(GetServer().S().GetUnitNetCode(unit))
	op := byte(53)
	if add {
		op = 52
	}
	packet := [3]byte{op, byte(code), byte(code >> 8)}
	return enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

func Nox_xxx_netReportDestroyObject_5289D0(obj *server.Object) {
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		index := int32(player.PlayerInd)
		if obj.KnownPlayerMask&(uint32(1)<<player.PlayerInd) != 0 {
			code := uint16(GetServer().S().GetUnitNetCode(obj))
			packet := [3]byte{0x31 | byte(obj.XStatusFlags)>>6, byte(code), byte(code >> 8)}
			enqueueImportantPacket_4E5030(index, packet[:], nil, 1, server.ImportantPacketUnsequenced)
		}
		if obj.Class().HasAny(object.ClassMonster | object.ClassPlayer) {
			sendObjectFriend(index, obj, false)
		}
	}
}
func netReportHealthDelta4D8760(recipient int, code uint16, delta int16) int16 {
	if delta >= 0 {
		return delta
	}
	packet := [5]byte{byte(netmsg.MSG_REPORT_HEALTH_DELTA)}
	binary.LittleEndian.PutUint16(packet[1:3], code)
	binary.LittleEndian.PutUint16(packet[3:5], uint16(delta))
	return int16(enqueueImportantPacket_4E5030(int32(recipient), packet[:], nil, 1, server.ImportantPacketUnsequenced))
}
func RequestPlayerSave_41CE00() {
	packet := [3]byte{byte(netmsg.MSG_REQUEST_SAVE_PLAYER)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(clientPlayerNetCode))
	Nox_xxx_netClientSend2_4E53C0(server.HostPlayerIndex, packet[:], nil, 1)
}
