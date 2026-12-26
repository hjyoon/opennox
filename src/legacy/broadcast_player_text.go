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

const mapErrorSourceFile = `C:\NoxPost\src\Server\System\server.c`

// BroadcastLineMessage_4D9FD0 queues the already formatted text in active
// player slots. GAME.EXE PE32 file offset 0x0D9FD0.
func BroadcastLineMessage_4D9FD0(text string) {
	words := append(utf16.Encode([]rune(text)), 0)
	broadcastPlayerText(0, &words[0])
}

// ReportMapAccessFailureInWorld_4D2932 preserves the lookup and broadcast
// order in GAME.EXE 004D2932–004D298F.
func ReportMapAccessFailureInWorld_4D2932(world *server.Server, mapName string) {
	formatText := world.OriginalLocalizedText_40F1D0("MapAccessError", mapErrorSourceFile)
	format := append(utf16.Encode([]rune(formatText)), 0)
	name := append([]byte(mapName), 0) // The wide format's %S reads a narrow name.
	broadcastFormattedPlayerTextInWorld(world, 0, &format[0], formatArguments{
		values: []formatValue{{text: unsafe.Pointer(&name[0])}},
	})
	// The original looks up both strings before calling 004514E0, which returns immediately.
	world.OriginalLocalizedText_40F1D0("Error", mapErrorSourceFile)
	world.OriginalLocalizedText_40F1D0("MapCorrupt", mapErrorSourceFile)
}

// ReportMapStartFailureInWorld_4D1C81 localizes the first failed
// marker check and broadcasts it to that match's player units.
func ReportMapStartFailureInWorld_4D1C81(world *server.Server, key string) {
	message := world.OriginalLocalizedText_40F1D0(key, mapErrorSourceFile)
	format := append(utf16.Encode([]rune(message)), 0)
	broadcastFormattedPlayerTextInWorld(world, 0, &format[0], formatArguments{})
}

func broadcastFormattedPlayerText(tag byte, format *uint16, args formatArguments) {
	broadcastFormattedPlayerTextInWorld(GetServer().S(), tag, format, args)
}

func broadcastFormattedPlayerTextInWorld(world *server.Server, tag byte, format *uint16, args formatArguments) {
	var text [256]uint16
	formatWithArgs(&text[0], uintptr(len(text)-1), format, args)
	text[len(text)-1] = 0
	broadcastPlayerTextInWorld(world, tag, &text[0])
}

func broadcastPlayerText(tag byte, text *uint16) {
	broadcastPlayerTextInWorld(GetServer().S(), tag, text)
}

func broadcastPlayerTextInWorld(world *server.Server, tag byte, text *uint16) {
	var buffer [11 + 2*255]byte
	packet := broadcastPlayerTextPacket4D9FD0(&buffer, tag, text)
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
