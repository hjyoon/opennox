package server

import (
	"encoding/binary"
	"math"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/questwire"
)

const questStatsMaxScore4D6540 = uint32(999999999)

func scaledQuestScore4D66E0(score float64, scale float32) uint32 {
	product := legacycrt.Mul53TowardZero(score, float64(scale))
	return uint32(X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(product)))
}

// QuestScore4D66E0 preserves the binary32 spills and weights of GAME.EXE
// 004D66E0. The stage exponent is the binary64 value from the game image.
func QuestScore4D66E0(generators, secrets, monsters, stage uint32, exponent float64) uint32 {
	const monsterWeight = float32(0.1)
	stageScale := legacycrt.Float32TowardZero(math.Pow(float64(stage), exponent))
	objectives := float64(generators)*10 + float64(secrets)*35
	kills := legacycrt.Mul53TowardZero(float64(monsters), float64(monsterWeight))
	return scaledQuestScore4D66E0(legacycrt.Add53TowardZero(objectives, kills), stageScale)
}

// QuestPlayerScore4D6540 computes the Quest scoreboard value without routing
// Object, PlayerUpdateData, or Player pointers through the retained 32-bit C
// ABI. Unsigned accumulation and binary32 scaling match GAME.EXE 004D6540.
func (s *Server) QuestPlayerScore4D6540(ind ntype.PlayerInd, exponent float64) uint32 {
	playersInQuest := s.questPlayerCount4E3CE0()
	target := s.Players.ByInd(ind)
	if target == nil || target.QuestParticipation == 0 {
		return 0
	}

	var result uint32
	if playersInQuest == 1 {
		result = QuestScore4D66E0(
			target.questGeneratorsDestroyed,
			target.questSecretsFound,
			target.questMonsterKills,
			target.questScoreStage,
			exponent,
		)
	} else {
		var (
			maxBase         uint32
			totalGenerators uint32
			totalSecrets    uint32
			stage           = uint32(1)
		)
		for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
			player := (*PlayerUpdateData)(unit.UpdateData).Player
			if target.QuestParticipation == 0 {
				continue
			}
			base := QuestScore4D66E0(player.questGeneratorsDestroyed, player.questSecretsFound, 0, player.questScoreStage, exponent)
			if base > maxBase {
				maxBase = base
			}
			totalGenerators += player.questGeneratorsDestroyed
			totalSecrets += player.questSecretsFound
			stage = player.questScoreStage
		}
		teamScore := QuestScore4D66E0(totalGenerators, totalSecrets, 0, stage, exponent)
		scale := float32(1)
		if maxBase > 0 {
			scale = legacycrt.Float32TowardZero(legacycrt.Div53TowardZero(float64(teamScore), float64(maxBase)))
		}
		playerScore := QuestScore4D66E0(
			target.questGeneratorsDestroyed,
			target.questSecretsFound,
			target.questMonsterKills,
			target.questScoreStage,
			exponent,
		)
		result = scaledQuestScore4D66E0(float64(playerScore), scale)
	}
	if result > questStatsMaxScore4D6540 {
		return questStatsMaxScore4D6540
	}
	return result
}

// SendQuestStats4D6770 builds the fixed F0/0C Quest scoreboard packet while
// retaining native-width player and unit pointers throughout traversal.
func (s *Server) SendQuestStats4D6770(recipient ntype.PlayerInd, previousRegionCount uint16, exponent float64) int {
	recipientPlayer := s.Players.ByInd(recipient)
	var packet [questwire.ScoreboardSize]byte
	packet[0] = byte(netmsg.MSG_GAUNTLET)
	packet[1] = questwire.Scoreboard
	binary.LittleEndian.PutUint16(packet[questwire.ScoreboardPreviousRegionCountOffset:], previousRegionCount)

	entries := 0
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
		player := (*PlayerUpdateData)(unit.UpdateData).Player
		if player.QuestParticipation != 1 || entries >= questwire.ScoreboardSlots {
			continue
		}
		offset := questwire.ScoreboardRowsOffset + entries*questwire.ScoreboardRowSize
		row := packet[offset : offset+questwire.ScoreboardRowSize]
		binary.LittleEndian.PutUint16(row[questwire.RowNetCodeOffset:], uint16(unit.NetCode))
		binary.LittleEndian.PutUint16(row[questwire.RowGeneratorsOffset:], uint16(player.questGeneratorsDestroyed))
		binary.LittleEndian.PutUint16(row[questwire.RowKillsOffset:], uint16(player.questMonsterKills))
		binary.LittleEndian.PutUint16(row[questwire.RowSecretsOffset:], uint16(player.questSecretsFound))
		binary.LittleEndian.PutUint16(row[questwire.RowCoopSecretsOffset:], uint16(player.questScoreboardSecrets))
		score := s.QuestPlayerScore4D6540(ntype.PlayerInd(player.PlayerInd), exponent)
		binary.LittleEndian.PutUint32(row[questwire.RowScoreOffset:], score)
		entries++
		if recipientPlayer != nil {
			binary.LittleEndian.PutUint16(packet[questwire.ScoreboardStageOffset:], uint16(recipientPlayer.questScoreStage))
		}
	}
	return s.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1)
}

// StoreQuestStageSecrets moves the current stage count to the scoreboard slot.
// GAME.EXE 004D2310–004D2321, PE32 file offset 0xD2310.
func (p *Player) StoreQuestStageSecrets() {
	count := p.questStageSecrets
	p.questStageSecrets = 0
	p.questScoreboardSecrets = count
}

// QuestStatsReportColumns returns the live fields in the stock report order.
// GAME.EXE 00428751 and 00428760 write the stage to both CSTS and HSTS.
func (p *Player) QuestStatsReportColumns() [7]uint32 {
	return [7]uint32{p.questScoreStage, p.questScoreStage, p.questMonsterKills, p.questAnkhsUsed, p.questGeneratorsDestroyed, p.questSecretsFound, p.questBonusPoints}
}
