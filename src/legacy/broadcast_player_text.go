package legacy

import (
	"encoding/binary"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// BroadcastLineMessage_4D9FD0 queues the already formatted text in active
// player slots. GAME.EXE PE32 file offset 0x0D9FD0.
func BroadcastLineMessage_4D9FD0(text string) {
	words := append(utf16.Encode([]rune(text)), 0)
	broadcastPlayerText(0, &words[0])
}

func broadcastFormattedPlayerText(tag byte, format *uint16, args formatArguments) {
	var text [256]uint16
	formatWithArgs(&text[0], uintptr(len(text)-1), format, args)
	text[len(text)-1] = 0
	broadcastPlayerText(tag, &text[0])
}

func broadcastPlayerText(tag byte, text *uint16) {
	var buffer [11 + 2*255]byte
	packet := broadcastPlayerTextPacket4D9FD0(&buffer, tag, text)
	world := GetServer().S()
	for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
		if update := (*server.PlayerUpdateData)(unit.UpdateData); update != nil && update.Player != nil {
			world.NetList.AddToMsgListCli(update.Player.PlayerIndex(), netlist.Kind1, packet)
		}
	}
}

func broadcastPlayerTextPacket4D9FD0(buffer *[11 + 2*255]byte, tag byte, text *uint16) []byte {
	buffer[0] = byte(netmsg.MSG_TEXT_MESSAGE)
	if cliCanTalkNative4100F0(text) != 0 {
		tag |= 2
	} else {
		tag |= 4
	}
	buffer[3] = tag
	count := byte(alloc.StrLen(text) + 1)
	buffer[8] = count
	words := unsafe.Slice(text, int(count))
	if tag&4 != 0 {
		for i, word := range words {
			binary.LittleEndian.PutUint16(buffer[11+2*i:], word)
		}
		return buffer[:11+2*int(count)]
	}
	for i, word := range words {
		buffer[11+i] = byte(word)
	}
	return buffer[:11+int(count)]
}
