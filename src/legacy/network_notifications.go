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
	return importantQueue.QueueClientPacket_4E53C0(recipient, buf, related, removeIfDisconnected)
}

func (q *ImportantPacketQueue) QueueClientPacket_4E53C0(recipient int, buf []byte, related *server.Object, removeIfDisconnected int) int {
	index := int32(recipient)
	if noxflags.HasGame(noxflags.GameHost) {
		world := q.world
		if world == nil {
			world = GetServer().S()
		}
		world.NetList.AddToMsgListCli(ntype.PlayerInd(index), netlist.Kind0, buf)
		return 1
	}
	if index == 0xff || index&0x80 != 0 {
		return 0
	}
	return int(q.enqueueImportantPacket_4E5030(index, buf, related, int32(removeIfDisconnected), server.ImportantPacketUnsequenced))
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
	return importantQueue.SendFadeBeginPlayer(recipient, direction, flag)
}

func (q *ImportantPacketQueue) SendFadeBeginPlayer(recipient int32, direction, flag bool) int32 {
	packet := [3]byte{0xe4, byte(bool2int(direction)), byte(bool2int(flag))}
	return q.enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

func Nox_xxx_netMsgFadeBeginPlayer(recipient, direction, flag int) {
	sendFadeBeginPlayer(int32(recipient), int32(direction) != 0, int32(flag) != 0)
}

func sendObjectFriend(recipient int32, unit *server.Object, add bool) int32 {
	return importantQueue.sendObjectFriend(recipient, uint16(GetServer().S().GetUnitNetCode(unit)), add)
}

func (q *ImportantPacketQueue) sendObjectFriend(recipient int32, code uint16, add bool) int32 {
	op := byte(53)
	if add {
		op = 52
	}
	packet := [3]byte{op, byte(code), byte(code >> 8)}
	return q.enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

func Nox_xxx_netReportDestroyObject_5289D0(obj *server.Object) {
	importantQueue.ReportDestroyObject_5289D0(GetServer().S(), obj)
}

func (q *ImportantPacketQueue) ReportDestroyObject_5289D0(world *server.Server, obj *server.Object) {
	players := &world.Players
	for player := players.First(); player != nil; player = players.Next(player) {
		index := int32(player.PlayerInd)
		if obj.KnownPlayerMask&(uint32(1)<<player.PlayerInd) != 0 {
			code := uint16(world.GetUnitNetCode(obj))
			packet := [3]byte{0x31 | byte(obj.XStatusFlags)>>6, byte(code), byte(code >> 8)}
			q.enqueueImportantPacket_4E5030(index, packet[:], nil, 1, server.ImportantPacketUnsequenced)
		}
		if obj.Class().HasAny(object.ClassMonster | object.ClassPlayer) {
			q.sendObjectFriend(index, uint16(world.GetUnitNetCode(obj)), false)
		}
	}
}
func netReportHealthDelta4D8760(recipient int, code uint16, delta int16) int16 {
	return importantQueue.ReportHealthDelta_4D8760(recipient, code, delta)
}

func (q *ImportantPacketQueue) ReportHealthDelta_4D8760(recipient int, code uint16, delta int16) int16 {
	if delta >= 0 {
		return delta
	}
	packet := [5]byte{byte(netmsg.MSG_REPORT_HEALTH_DELTA)}
	binary.LittleEndian.PutUint16(packet[1:3], code)
	binary.LittleEndian.PutUint16(packet[3:5], uint16(delta))
	return int16(q.enqueueImportantPacket_4E5030(int32(recipient), packet[:], nil, 1, server.ImportantPacketUnsequenced))
}
func RequestPlayerSave_41CE00() {
	packet := [3]byte{byte(netmsg.MSG_REQUEST_SAVE_PLAYER)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(clientPlayerNetCode))
	Nox_xxx_netClientSend2_4E53C0(server.HostPlayerIndex, packet[:], nil, 1)
}
