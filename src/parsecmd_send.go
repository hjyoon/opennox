package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE VA 0x440950, PE32 file offset 0x040950.
func sendServerConsoleCommand_440950(action byte, command string) {
	packet := consoleServerCommandPacket(action, uint16(legacy.ClientPlayerNetCode()), command)
	queueImportantGamePacket_4E53C0(server.HostPlayerIndex, packet, nil, 1)
}

// GAME.EXE VA 0x443E90, PE32 file offset 0x043E90.
func handleRemoteConsoleCommand_443E90(player *server.Player, action byte, command string) {
	legacy.Nox_xxx_serverHandleClientConsole_443E90(player, action, command)
}

// GAME.EXE VA 0x46A4B0, PE32 file offset 0x06A4B0.
func sendChatMessage_46A4B0(text string, teamOnly int) {
	legacy.Nox_xxx_cmdSayDo_46A4B0(text, teamOnly)
}

func nox_console_sendSysOpPass_4409D0(pass string) {
	buf := make([]byte, 21)
	buf[0] = byte(netmsg.MSG_SYSOP_PW)
	alloc.StrCopy16B(buf[1:17], pass)
	binary.LittleEndian.PutUint16(buf[17:], 0)
	binary.LittleEndian.PutUint16(buf[19:], uint16(legacy.ClientPlayerNetCode()))
	queueImportantGamePacket_4E53C0(server.HostPlayerIndex, buf, nil, 1)
}
