package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// netLineMessagePlayerIndex4D9EB0 preserves the two dependent pointer reads
// performed by GAME.EXE at UpdateData+276 and Player+2064. Reading them after
// formatting preserves the original evaluation order.
func netLineMessagePlayerIndex4D9EB0[U, P any](
	updateData U,
	player func(U) P,
	index func(P) byte,
) byte {
	return index(player(updateData))
}

const lineMessageWideFlag = noxnet.TextFlags(0x4)

// The wire length includes the terminator in a single byte. A 255-unit
// message therefore has a zero size, as in the original packet builder.
func buildLineMessagePacket(dst []byte, text []uint16, narrow bool) int {
	size := uint8(len(text))
	var payload [510]byte
	encoded := payload[:int(size)]
	flags := noxnet.TextUTF8
	if narrow {
		for i, unit := range text[:size] {
			encoded[i] = byte(unit)
		}
	} else {
		flags = lineMessageWideFlag
		encoded = payload[:2*int(size)]
		for i, unit := range text[:size] {
			binary.LittleEndian.PutUint16(encoded[2*i:2*i+2], unit)
		}
	}
	msg := noxnet.MsgText{Flags: flags, Size: size, Data: encoded}
	dst[0] = byte(netmsg.MSG_TEXT_MESSAGE)
	n, err := msg.Encode(dst[1:])
	if err != nil {
		return 0
	}
	return 1 + n
}

func lineMessagePlayerIndexNative(update unsafe.Pointer) byte {
	return netLineMessagePlayerIndex4D9EB0(
		(*server.PlayerUpdateData)(update),
		func(ud *server.PlayerUpdateData) *server.Player { return ud.Player },
		func(player *server.Player) byte { return player.PlayerInd },
	)
}

func sendLineMessageNative(update unsafe.Pointer, text *uint16) uintptr {
	length := legacyWideStringLength(text) + 1
	words := unsafe.Slice(text, length)
	var packet [521]byte
	size := buildLineMessagePacket(packet[:], words, cliCanTalkNative4100F0(text) != 0)
	index := lineMessagePlayerIndexNative(update)
	queued := GetServer().S().NetList.AddToMsgListCli(ntype.PlayerInd(index), netlist.Kind1, packet[:size])
	return uintptr(bool2int(queued))
}

func sendFormattedLineMessageNative(player *server.Object, format *uint16, args formatArguments) uintptr {
	if !player.Class().Has(object.ClassPlayer) {
		return uintptr(unsafe.Pointer(player))
	}

	// Cache update data before the formatter reads any arguments. Keep the
	// final zero-initialized word for the terminator of a truncated message.
	update := player.UpdateData
	var text [256]uint16
	formatWithArgs(&text[0], uintptr(len(text)-1), format, args)
	return sendLineMessageNative(update, &text[0])
}

func sendNumberedWideLineMessage(player *server.Object, format *uint16, value uint32) {
	values := [...]formatValue{{number: int32(value)}}
	sendFormattedLineMessageNative(player, format, formatArguments{values: values[:]})
}

func Nox_xxx_pickupGoldSendLine_4F3A60(owner *server.Object, message string, amount uint32) {
	sendNumberedLineMessageNative(owner, message, amount)
}

func sendNumberedLineMessageNative(player *server.Object, format string, value uint32) {
	text, free := alloc.CString16(format)
	defer free()
	sendNumberedWideLineMessage(player, text, value)
}

func Nox_xxx_netSendLineMessage_4D9EB0(unit *server.Object, message string) bool {
	if unit == nil {
		return false
	}
	if !unit.Class().Has(object.ClassPlayer) {
		return true
	}
	var text [256]uint16
	alloc.StrCopyZero16(text[:], message)
	return sendLineMessageNative(unit.UpdateData, &text[0]) != 0
}
