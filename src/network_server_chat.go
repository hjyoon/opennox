package opennox

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"

	"github.com/opennox/libs/noxnet"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// handleChatPacket_51C337 receives MSG_TEXT_MESSAGE. GAME.EXE PE32 file
// offset 0x11C337. Advance by the received length even after a script rewrite.
func (s *Server) handleChatPacket_51C337(data []byte, player *server.Player) (int, bool) {
	var message noxnet.MsgText
	length, err := message.Decode(data[1:])
	if err != nil {
		return 0, false
	}
	text := message.Text()
	packetSize := 1 + length
	if player != nil && player.StatusFlags&server.PlayerStatusServerMuted != 0 {
		return packetSize, true
	}
	var playerUnit *server.Object
	if player != nil {
		playerUnit = player.PlayerUnit
	}
	var team *server.Team
	if message.Flags.Has(noxnet.TextTeam) {
		membership := teamMembershipByNetCode_418C80(int(message.NetCode))
		if membership == nil || !membership.Has() {
			return packetSize, true
		}
		team = s.Teams.ByID(membership.ID)
		if team == nil {
			return packetSize, true
		}
	}
	processedText := s.CallOnChat(team, player, playerUnit, text)
	if processedText == "" {
		return packetSize, true
	}
	if processedText != text {
		setScriptChatText(&message, processedText)
	}
	for recipient := s.Players.First(); recipient != nil; recipient = s.Players.Next(recipient) {
		if team == nil {
			if noxflags.HasGame(noxflags.GameClient) && recipient.Index() == server.HostPlayerIndex {
				noxClient.HandleMessage(server.HostPlayerIndex, &message)
				continue
			}
		} else {
			unit := recipient.PlayerUnit
			if unit == nil || legacy.Nox_xxx_teamCompare2_419180(unit.TeamPtr(), team.ID()) == 0 {
				continue
			}
			if noxflags.HasGame(noxflags.GameClient) && int(unit.NetCode) == legacy.ClientPlayerNetCode() {
				noxClient.HandleMessage(recipient.PlayerIndex(), &message)
				continue
			}
		}
		conn := s.NetStr.ByPlayer(recipient)
		conn.SendUnreliableMsg(&message, false)
		conn.Flush()
	}
	return packetSize, true
}

// setScriptChatText sends rewritten text using the wide message format that
// GAME.EXE also reads at 00491B4B. The count includes the final zero word.
func setScriptChatText(msg *noxnet.MsgText, text string) {
	text, _, _ = strings.Cut(text, "\x00")
	units := utf16.Encode([]rune(text))
	const maxUnits = 254
	if len(units) > maxUnits {
		units = units[:maxUnits]
		if last := units[len(units)-1]; last >= 0xd800 && last <= 0xdbff {
			units = units[:len(units)-1]
		}
	}
	msg.Flags = noxnet.TextUTF16 | msg.Flags&noxnet.TextTeam
	msg.Size = byte(len(units) + 1)
	msg.Data = make([]byte, 2*int(msg.Size))
	for i, unit := range units {
		binary.LittleEndian.PutUint16(msg.Data[2*i:], unit)
	}
}

// handleTeamPacket_51C7D1 receives MSG_TEAM_MSG. GAME.EXE PE32 file offset
// 0x11C7D1. The change request moves the unit before looking up the team.
func (s *Server) handleTeamPacket_51C7D1(data []byte) (int, bool) {
	const packetSize = 10
	if len(data) < packetSize {
		return 0, false
	}
	switch data[1] {
	case 10:
		team := s.Teams.ByID_418AB0(binary.LittleEndian.Uint32(data[2:]))
		if team == nil {
			return packetSize, true
		}
		netCode := uint32(binary.LittleEndian.Uint16(data[6:]))
		unit := s.ObjectFromNetCode4ECCB0(netCode)
		legacy.CreateTeamAtInWorld_4191D0(s.Server, team.ID(), unit.TeamPtr(), 1, netCode, 1)
		return packetSize, true
	case 11:
		netCode := uint32(binary.LittleEndian.Uint16(data[6:]))
		unit := s.ObjectFromNetCode4ECCB0(netCode)
		if unit == nil {
			return packetSize, true
		}
		if !legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeChat) {
			position := s.findPlayerStartPosition_4F7AB0(unit)
			asObjectS(unit).SetPos(position)
		}
		team := s.Teams.ByID_418AB0(binary.LittleEndian.Uint32(data[2:]))
		if team == nil {
			return packetSize, true
		}
		legacy.ChangeTeamMembershipInWorld_4196D0(s.Server, unit.TeamPtr(), team, netCode, 1)
		return packetSize, true
	default:
		return 0, false
	}
}
