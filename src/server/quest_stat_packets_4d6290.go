package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/internal/questwire"
)

// These are explicit legacy senders. The normal results path uses only
// SendQuestStats4D6770. No caller for these seven was found in GAME.EXE.
func (s *Server) sendQuestStatSummary_4D6290(unit *Object) int {
	if unit == nil {
		return 0
	}
	p := unit.PlayerSlotUpdateData().Player
	packet := [questwire.StatSummarySize]byte{byte(netmsg.MSG_GAUNTLET), questwire.StatSummary}
	for i, value := range [...]uint32{
		p.questStagesCleared, p.questReportReservedWord, p.questAnkhsUsed,
		p.questMonsterKills, p.questGeneratorsDestroyed, p.questSecretsFound, p.questBonusPoints,
	} {
		binary.LittleEndian.PutUint16(packet[2+i*2:], uint16(value))
	}
	return s.QueueUnsequencedImportantPacket_4E5420(p.Index(), packet[:], nil, 1)
}

func (s *Server) sendQuestStat(p *Player, subtype byte, value uint32) int {
	packet := [questwire.StatSize]byte{byte(netmsg.MSG_GAUNTLET), subtype}
	binary.LittleEndian.PutUint16(packet[2:], uint16(value))
	return s.QueueUnsequencedImportantPacket_4E5420(p.Index(), packet[:], nil, 1)
}

func (s *Server) sendQuestStagesCleared_4D6360(unit *Object) int {
	if unit == nil {
		return 0
	}
	p := unit.PlayerSlotUpdateData().Player
	return s.sendQuestStat(p, questwire.StagesCleared, p.questStagesCleared)
}

func (s *Server) sendQuestAnkhsUsed_4D63B0(unit *Object) int {
	if unit == nil {
		return 0
	}
	p := unit.PlayerSlotUpdateData().Player
	return s.sendQuestStat(p, questwire.AnkhsUsed, p.questAnkhsUsed)
}

func (s *Server) sendQuestMonsterKills_4D6400(unit *Object) int {
	if unit == nil {
		return 0
	}
	p := unit.PlayerSlotUpdateData().Player
	return s.sendQuestStat(p, questwire.MonsterKills, p.questMonsterKills)
}

func (s *Server) sendQuestGeneratorsDestroyed_4D6450(unit *Object) int {
	if unit == nil {
		return 0
	}
	p := unit.PlayerSlotUpdateData().Player
	return s.sendQuestStat(p, questwire.GeneratorsDestroyed, p.questGeneratorsDestroyed)
}

func (s *Server) sendQuestSecretsFound_4D64A0(unit *Object) int {
	if unit == nil {
		return 0
	}
	p := unit.PlayerSlotUpdateData().Player
	return s.sendQuestStat(p, questwire.SecretsFound, p.questSecretsFound)
}

func (s *Server) sendQuestBonusPoints_4D64F0(unit *Object) int {
	if unit == nil {
		return 0
	}
	p := unit.PlayerSlotUpdateData().Player
	return s.sendQuestStat(p, questwire.BonusPoints, p.questBonusPoints)
}

// sendQuestPlayerDetails_4D9DB0 uses the low word of the pool code at
// unit +0x24. The recipient is independent of the unit being described.
// No automatic send site was found for this standalone report.
func (s *Server) sendQuestPlayerDetails_4D9DB0(recipient int, unit *Object, details uint32) int {
	packet := [questwire.PlayerDetailsSize]byte{byte(netmsg.MSG_GAUNTLET), questwire.PlayerDetails}
	binary.LittleEndian.PutUint32(packet[2:6], details)
	binary.LittleEndian.PutUint16(packet[6:], uint16(unit.NetCode))
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, packet[:], nil, 1)
}
