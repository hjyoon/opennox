package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func lookupScoreReportPlayer(encodedNetCode uint16) *server.Player {
	// GAME.EXE 00578B34 clears the drawable namespace bit before the player lookup.
	return lookupPlayerByNetCode417040(uint32(encodedNetCode & 0x7fff))
}

// GAME.EXE 004909DF (PE32 file offset 0x909DF) receives the score and death count.
func receivePlayerScoreReport_4909DF(packet []byte) {
	settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(0))
	if !Nox_client_isConnected() {
		return
	}
	playerNetCode := binary.LittleEndian.Uint16(packet[server.PlayerScoreReportNetCodeOffset:])
	player := lookupScoreReportPlayer(playerNetCode)
	if player == nil {
		return
	}
	deathCount := binary.LittleEndian.Uint32(packet[server.PlayerScoreReportDeathCountOffset:])
	if !noxflags.HasGame(noxflags.GameHost) {
		player.Score = int32(binary.LittleEndian.Uint32(packet[server.PlayerScoreReportScoreOffset:]))
		player.DeathCount = deathCount
		player.LastScoreReportFrame = gameFrame()
	}
	if noxflags.HasGame(noxflags.GameModeElimination) && int32(deathCount) >= int32(settings.ScoreLimit) {
		var text [256]uint16
		appendScoreReportText(text[:], "Eliminated", &player.NameFinal[0])
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundPlayerEliminated, 100)
		printCenteredText445490(&text[0])
	}
}

// GAME.EXE 00490CED (PE32 file offset 0x90CED) handles the Scavenger report.
func receiveScavengerTreasureReport_490CED(packet []byte) {
	if !Nox_client_isConnected() {
		return
	}
	playerNetCode := binary.LittleEndian.Uint16(packet[server.TreasureReportNetCodeOffset:])
	player := lookupScoreReportPlayer(playerNetCode)
	if player == nil {
		return
	}
	if !noxflags.HasGame(noxflags.GameHost) && gameFrame() > player.LastTreasureReportFrame {
		player.TreasureCount = uint32(binary.LittleEndian.Uint16(packet[server.TreasureReportCountOffset:]))
		player.TreasureGoal = uint32(binary.LittleEndian.Uint16(packet[server.TreasureReportGoalOffset:]))
		player.LastTreasureReportFrame = gameFrame()
	}
	if player.TreasureCount == player.TreasureGoal-1 {
		var text [256]uint16
		appendScoreReportText(text[:], "SH_NearVictory", &player.NameFinal[0])
		printCenteredText445490(&text[0])
	}
}

func appendScoreReportText(resultText []uint16, key string, name *uint16) {
	textEnd := alloc.StrLenS(resultText)
	formatWideStringArgs(resultText[textEnd:], clientDecodeLocalizedText_40F1D0(key), name, nil)
}

const (
	roundEndVictoryOrTieBackground int32 = 0
	roundEndLossBackground         int32 = 1
)

// GAME.EXE 00490FCB (PE32 file offset 0x90FCB) formats the individual result.
func formatPlayerRoundResult_490FCB(text []uint16, encodedWinnerCode uint16, roundEndCause byte) int32 {
	winnerNetCode := encodedWinnerCode & 0x7fff
	winningPlayer := lookupPlayerByNetCode417040(uint32(winnerNetCode))
	if noxflags.HasGame(noxflags.GameModeElimination) {
		if encodedWinnerCode == 0 {
			appendScoreReportText(text, "HL_Tie", nil)
			return roundEndVictoryOrTieBackground
		}
		appendScoreReportText(text, "HL_Header", nil)
		if int(winnerNetCode) == ClientPlayerNetCode() {
			you := clientDecodeLocalizedText_40F1D0("HL_You")
			appendScoreReportText(text, "HL_Victory", you)
			return roundEndVictoryOrTieBackground
		}
		if winningPlayer != nil {
			appendScoreReportText(text, "HL_Victory", &winningPlayer.NameFinal[0])
			if roundEndCause == server.MatchWinnerByScore {
				adjustPlayerStandingsForWinner_4947E0(winningPlayer)
			}
		}
		return roundEndLossBackground
	}
	if encodedWinnerCode == 0 {
		appendScoreReportText(text, "DM_Tie", nil)
		return roundEndVictoryOrTieBackground
	}
	if winningPlayer == nil {
		return roundEndLossBackground
	}
	if roundEndCause == server.MatchWinnerByScore {
		adjustPlayerStandingsForWinner_4947E0(winningPlayer)
	}
	if int(winnerNetCode) != ClientPlayerNetCode() {
		appendScoreReportText(text, "DM_Loss", &winningPlayer.NameFinal[0])
		return roundEndLossBackground
	}
	if winningPlayer.Info().IsFemale() {
		appendScoreReportText(text, "DM_FemaleVictory", nil)
	} else {
		appendScoreReportText(text, "DM_MaleVictory", nil)
	}
	return roundEndVictoryOrTieBackground
}

// GAME.EXE 00490E4F (PE32 file offset 0x90E4F) selects the FlagBall message.
func formatFlagBallRoundResult_490E4F(text []uint16, winningTeam *server.Team, reportedTeamID uint16) int32 {
	localMembership := teamObjectByNetCode418C80(uint32(ClientPlayerNetCode()))
	// 00490E62 reads the low byte for membership. The name comes from the
	// separate 16-bit lookup at 00490DD0.
	if Nox_xxx_teamCompare2_419180(localMembership, server.TeamID(reportedTeamID)) != 0 {
		appendScoreReportText(text, "TeamWon", nil)
		return roundEndVictoryOrTieBackground
	}
	var winningTeamName *uint16
	if winningTeam != nil {
		winningTeamName = winningTeam.NameUTF16()
	}
	var teamLabel [256]uint16
	appendScoreReportText(teamLabel[:], "teamformat", winningTeamName)
	appendScoreReportText(text, "FB_Victory", &teamLabel[0])
	return roundEndLossBackground
}

// GAME.EXE 004915BE (PE32 file offset 0x915BE) selects the capture-the-flag result.
func formatFlagCaptureRoundResult_4915BE(text []uint16, winningTeam *server.Team) int32 {
	localMembership := teamObjectByNetCode418C80(uint32(ClientPlayerNetCode()))
	if winningTeam == nil {
		appendScoreReportText(text, "CTF_Tie", nil)
		return roundEndVictoryOrTieBackground
	}
	appendScoreReportText(text, "CTF_Victory", winningTeam.NameUTF16())
	if Nox_xxx_teamCompare2_419180(localMembership, winningTeam.ID()) != 0 {
		return roundEndVictoryOrTieBackground
	}
	return roundEndLossBackground
}

// GAME.EXE 004912A6 (PE32 file offset 0x912A6) selects the team result.
func formatTeamDeathmatchRoundResult_4912A6(text []uint16, winningTeam *server.Team, roundEndCause byte) int32 {
	localMembership := teamObjectByNetCode418C80(uint32(ClientPlayerNetCode()))
	elimination := noxflags.HasGame(noxflags.GameModeElimination)
	if winningTeam == nil {
		if elimination {
			appendScoreReportText(text, "HL_Tie", nil)
		} else {
			appendScoreReportText(text, "DM_Tie", nil)
		}
		return roundEndVictoryOrTieBackground
	}
	if elimination {
		// The title is formatted at 0049130B before the membership test at 0049132A.
		appendScoreReportText(text, "HL_Header", nil)
	}
	localTeamWon := Nox_xxx_teamCompare2_419180(localMembership, winningTeam.ID()) != 0
	if elimination {
		if localTeamWon {
			yourTeam := clientDecodeLocalizedText_40F1D0("HL_YourTeam")
			appendScoreReportText(text, "HL_Victory", yourTeam)
		} else {
			var victoryTemplate [256]uint16
			teamLabel := clientDecodeLocalizedText_40F1D0("Team")
			appendScoreReportText(victoryTemplate[:], "HL_Victory", teamLabel)
			formatWideStringArgs(text[alloc.StrLenS(text):], &victoryTemplate[0], winningTeam.NameUTF16(), nil)
		}
	} else if localTeamWon {
		appendScoreReportText(text, "DM_TeamVictory", nil)
	} else {
		var teamLabel [256]uint16
		appendScoreReportText(teamLabel[:], "Team", winningTeam.NameUTF16())
		appendScoreReportText(text, "DM_Loss", &teamLabel[0])
	}
	if roundEndCause == server.MatchWinnerByScore {
		adjustTeamStandingsForWinner_4948B0(winningTeam)
	}
	if localTeamWon {
		return roundEndVictoryOrTieBackground
	}
	return roundEndLossBackground
}

// The GAME.EXE dispatcher receives the winner at 00490DCE (FlagBall),
// 00490F20 (individual), 00491205 (team deathmatch), and 0049151D (CTF).
func receiveMatchWinnerReport_490DCE(op netmsg.Op, packet []byte) {
	winnerID := binary.LittleEndian.Uint16(packet[server.MatchWinnerReportIDOffset:server.MatchWinnerReportCauseOffset])
	playerResult := op == netmsg.MSG_REPORT_DEATHMATCH_WINNER
	var winningTeam *server.Team
	if !playerResult {
		winningTeam = GetServer().S().Teams.ByID_418AB0(uint32(winnerID))
	}
	if !Nox_client_isConnected() {
		return
	}
	// All four arms use the unsigned frame comparison (JBE).
	serverFrame := binary.LittleEndian.Uint32(packet[server.MatchWinnerReportFrameOffset:server.MatchWinnerReportSize])
	if serverFrame <= uint32(legacyWords.mapChangeFrame_6F9838) {
		return
	}

	var text [256]uint16
	roundEndCause := packet[server.MatchWinnerReportCauseOffset]
	if op != netmsg.MSG_REPORT_FLAG_BALL_WINNER && roundEndCause == server.MatchWinnerByTimeLimit {
		appendScoreReportText(text[:], "TimeLimitReached", nil)
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundGameOver, 100)
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.SetGame(noxflags.GameRoundEnded)
	}
	if !playerResult {
		resetRoundEndDisplayTimer_435570()
	}
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		ShowRoundEndRankView_470510()
	}
	var backgroundStyle int32
	switch op {
	case netmsg.MSG_REPORT_DEATHMATCH_WINNER:
		resetRoundEndDisplayTimer_435570()
		backgroundStyle = formatPlayerRoundResult_490FCB(text[:], winnerID, roundEndCause)
	case netmsg.MSG_REPORT_FLAG_BALL_WINNER:
		backgroundStyle = formatFlagBallRoundResult_490E4F(text[:], winningTeam, winnerID)
	case netmsg.MSG_REPORT_FLAG_WINNER:
		backgroundStyle = formatFlagCaptureRoundResult_4915BE(text[:], winningTeam)
	case netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER:
		backgroundStyle = formatTeamDeathmatchRoundResult_4912A6(text[:], winningTeam, roundEndCause)
	}
	setRoundEndOverlayText_435700(&text[0], backgroundStyle)
	closeServerOptionsWindow_4597E0(false)
}

func receiveClientScoreOrWinnerPacket(op netmsg.Op, packet []byte) int {
	var size int
	switch op {
	case netmsg.MSG_REPORT_LESSON:
		size = server.PlayerScoreReportSize
	case netmsg.MSG_REPORT_TREASURE_COUNT:
		size = server.TreasureReportSize
	case netmsg.MSG_REPORT_FLAG_BALL_WINNER, netmsg.MSG_REPORT_FLAG_WINNER,
		netmsg.MSG_REPORT_DEATHMATCH_WINNER, netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER:
		size = server.MatchWinnerReportSize
	default:
		return 0
	}
	if len(packet) < size {
		return -1
	}
	switch op {
	case netmsg.MSG_REPORT_LESSON:
		receivePlayerScoreReport_4909DF(packet)
	case netmsg.MSG_REPORT_TREASURE_COUNT:
		receiveScavengerTreasureReport_490CED(packet)
	default:
		receiveMatchWinnerReport_490DCE(op, packet)
	}
	return size
}
