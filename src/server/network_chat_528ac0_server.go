package server

import (
	"encoding/binary"
	"unicode/utf16"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/internal/netlist"
)

// chatPacket528AC0 encodes the MSG_TEXT_MESSAGE header and UTF-16 or narrow
// payload. GAME.EXE sets the count byte at PE32 file offset 0x128B38.
func (s *Server) chatPacket528AC0(obj *Object, message string, duration uint16, limitLength bool) []byte {
	units := utf16.Encode([]rune(message))
	for i, ch := range units {
		if ch == 0 {
			units = units[:i]
			break
		}
	}
	narrow := true
	for _, ch := range units {
		if ch > 0xff {
			narrow = false
			break
		}
	}
	maxUnits := 254
	width := 1
	flags := byte(2)
	if !narrow {
		maxUnits = 253 // 11-byte header plus 2*(253+1) bytes fits 520.
		width = 2
		flags = 4
	}
	if limitLength && len(units) > maxUnits {
		units = units[:maxUnits]
		if !narrow && len(units) != 0 && units[len(units)-1] >= 0xd800 && units[len(units)-1] <= 0xdbff {
			units = units[:len(units)-1]
		}
	}
	count := uint8(len(units) + 1)
	packet := make([]byte, 11+width*int(count))
	packet[0] = byte(netmsg.MSG_TEXT_MESSAGE)
	binary.LittleEndian.PutUint16(packet[1:3], uint16(s.GetUnitNetCode(obj)))
	packet[3] = flags
	binary.LittleEndian.PutUint16(packet[4:6], uint16(x87TruncSignedQwordLow566DCC(float64(obj.WorldPosition.X))))
	binary.LittleEndian.PutUint16(packet[6:8], uint16(x87TruncSignedQwordLow566DCC(float64(obj.WorldPosition.Y))))
	packet[8] = count
	binary.LittleEndian.PutUint16(packet[9:11], duration)
	for i, ch := range units[:min(len(units), int(count))] {
		if narrow {
			packet[11+i] = byte(ch)
		} else {
			binary.LittleEndian.PutUint16(packet[11+2*i:], ch)
		}
	}
	return packet
}

// NetSendChat528AC0 broadcasts a scripted object's chat message without
// crossing the PE32 C object's int-sized pointer boundary.
func (s *Server) NetSendChat528AC0(obj *Object, message string, duration uint16) {
	packet := s.chatPacket528AC0(obj, message, duration, true)
	for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.Players.NextUnit(playerUnit) {
		s.NetList.AddToMsgListCli(playerUnit.UpdateDataPlayer().Player.PlayerIndex(), netlist.Kind1, packet)
	}
}

// SendClassicObjectChat_528AC0 sends the original byte count and walks the
// active player units through their controlling records. GAME.EXE PE32
// file offset 0x128AC0.
func (s *Server) SendClassicObjectChat_528AC0(obj *Object, message string, duration uint16) {
	packet := s.chatPacket528AC0(obj, message, duration, false)
	queueChatForPlayerUnits(packet, s.OutboundObjectChatRuntime())
}
