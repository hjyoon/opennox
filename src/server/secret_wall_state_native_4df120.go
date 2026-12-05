package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
)

// BroadcastSecretWallOpenState_4DF120 sends the wall ID to the live player units.
// GAME.EXE opens at 004DF120 and closes at 004DF180 (PE32 0x0DF120, 0x0DF180).
func (wall *Wall) BroadcastSecretWallOpenState_4DF120(open bool, runtime SecretWallPacketRuntime4DF120) int {
	opcode := netmsg.MSG_CLOSE_WALL
	if open {
		opcode = netmsg.MSG_OPEN_WALL
	}
	var packet [3]byte
	packet[0] = byte(opcode)
	binary.LittleEndian.PutUint16(packet[1:], wall.ReplicationID)
	return int(sendWallPacketToPlayersNative4DF0A0(packet[:], runtime))
}
