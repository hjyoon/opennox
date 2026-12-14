package opennox

import (
	"encoding/binary"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// receiveClientTextPacket_48EA70 routes a decoded text packet to its notice,
// centered-message, or chat destination.
func (c *Client) receiveClientTextPacket_48EA70(data []byte) int {
	var p noxnet.MsgText
	n, err := p.Decode(data[1:])
	if err != nil {
		return -1
	}
	netcode := p.NetCode

	text, units, textSource := decodeClientTextMessage_491ABE(&p, c.Strings())
	msz := 1 + n
	if !nox_client_isConnected() {
		return msz
	}
	if gameGetPlayState() != 3 {
		return msz
	}
	if p.Flags.Has(noxnet.TextNotice) { // Notice
		title := c.Strings().GetStringInFile("guiserv.c:Notice", "cdecode.c")
		var body gui.WindowEvent
		if units[0] != 0 {
			body = gui.AsWindowPointerEvent(gui.EventStaticTextSetText, unsafe.Pointer(&units[0]), ^uintptr(0))
		}
		newDialogWindow_449A10(nil, title, body, gui.DialogCloseOnResponse|gui.DialogOKButton, nil, nil)
		return msz
	}
	if netcode == 0 { // From server
		if units[0] != 0 {
			legacy.PrintCenteredMessageUTF16_445490(&units[0], textSource)
		}
		return msz
	}
	pl := c.Server.Players.ByID(int(netcode))
	if pl != nil { // From player
		if !playerChatBlocked_57A160(pl) {
			c.Printf(console.ColorYellow, "%s> %s", pl.Name(), text)
			legacy.CreateChatBubbleUTF16_48D880(data, &units[0])
		}
		return msz
	}
	// From object
	legacy.CreateChatBubbleUTF16_48D880(data, &units[0])
	if dr := c.Objs.ByNetCode(netcode); dr != nil {
		var pname string
		if t := c.Things.TypeByInd(int(dr.TypeIDVal)); t != nil {
			pname = alloc.GoString16(t.PrettyName)
		}
		c.Printf(console.ColorRed, "%s(%d)> %s", pname, netcode, text)
	}
	return msz
}

// decodeClientTextMessage_491ABE keeps the received WCHARs for the HUD, bubble, and notice.
// GAME.EXE PE32 file offset 0x091ABE. Go's narrow chat also carries UTF-8 script output.
func decodeClientTextMessage_491ABE(msg *noxnet.MsgText, stringManager *strman.StringManager) (string, []uint16, strman.ID) {
	if msg.Flags.Has(noxnet.TextLocalized) {
		source := strman.ID(msg.Text())
		text := stringManager.GetStringInFile(source, "cdecode.c")
		return text, append(utf16.Encode([]rune(text)), 0), source
	}
	var teamPrefix string
	if msg.Flags.Has(noxnet.TextTeam) {
		teamPrefix = stringManager.GetStringInFile("Guirank.c:team", "cdecode.c") + ": "
	}
	if msg.Flags.Has(noxnet.TextUTF8) {
		text := teamPrefix + msg.Text()
		return text, append(utf16.Encode([]rune(text)), 0), ""
	}
	units := utf16.Encode([]rune(teamPrefix))
	payload := msg.Data[:min(len(msg.Data), 2*int(msg.Size))]
	for remaining := payload; len(remaining) >= 2; remaining = remaining[2:] {
		value := binary.LittleEndian.Uint16(remaining)
		if value == 0 {
			break
		}
		units = append(units, value)
	}
	text := string(utf16.Decode(units))
	return text, append(units, 0), ""
}
