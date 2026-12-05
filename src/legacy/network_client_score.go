package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func lookupScoreReportPlayer(encodedNetCode uint16) *server.Player {
	// GAME.EXE 00578B34 clears the static-object bit before the player lookup.
	return lookupPlayerByNetCode417040(uint32(encodedNetCode & 0x7fff))
}

// GAME.EXE 004909DF (PE32 file offset 0x909DF) receives the score and death count.
func receivePlayerScoreReport_4909DF(packet []byte) {
	settings := (*server.Settings2)(gameSettingsRecordPointer_416590(0))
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
		clientAppendScoreFormat(text[:], "Eliminated", &player.NameFinal[0])
		Nox_xxx_clientPlaySoundSpecial_452D80(312, 100)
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
		clientAppendScoreFormat(text[:], "SH_NearVictory", &player.NameFinal[0])
		printCenteredText445490(&text[0])
	}
}

func clientAppendScoreFormat(out []uint16, key string, arg *uint16) {
	end := alloc.StrLenS(out)
	formatWideStringArgs(out[end:], loadLocalizedString(key, clientDecodeStringsFile), arg, nil)
}

func clientAppendScoreText(out []uint16, text *uint16) {
	end := alloc.StrLenS(out)
	length := alloc.StrLen(text)
	n := copy(out[end:len(out)-1], unsafe.Slice(text, length))
	out[end+n] = 0
}

func clientMatchTimeLimit(op netmsg.Op, roundEndCause byte, text []uint16) {
	if roundEndCause != server.MatchWinnerByTimeLimit {
		return
	}
	switch op {
	case netmsg.MSG_REPORT_FLAG_WINNER:
		clientAppendScoreFormat(text, "TimeLimitReached", nil)
	case netmsg.MSG_REPORT_DEATHMATCH_WINNER:
		clientAppendScoreFormat(text, "TimeLimitReached", nil)
	case netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER:
		clientAppendScoreFormat(text, "TimeLimitReached", nil)
	}
}

func clientMatchPlayerText(text []uint16, rawCode uint16, roundEndCause byte) int32 {
	code := int32(rawCode & 0x7fff)
	player := lookupPlayerByNetCode417040(uint32(code))
	self := int(code) == ClientPlayerNetCode()
	if noxflags.HasGame(noxflags.GameModeElimination) {
		if rawCode == 0 {
			clientAppendScoreFormat(text, "HL_Tie", nil)
			return 0
		}
		clientAppendScoreFormat(text, "HL_Header", nil)
		if self {
			you := loadLocalizedString("HL_You", clientDecodeStringsFile)
			clientAppendScoreFormat(text, "HL_Victory", you)
			return 0
		}
		if player != nil {
			clientAppendScoreFormat(text, "HL_Victory", &player.NameFinal[0])
			if roundEndCause == server.MatchWinnerByScore {
				applyPlayerRoundResult_4947E0(player)
			}
		}
		return 1
	}
	if rawCode == 0 {
		clientAppendScoreFormat(text, "DM_Tie", nil)
		return 0
	}
	if player == nil {
		return 1
	}
	if roundEndCause == server.MatchWinnerByScore {
		applyPlayerRoundResult_4947E0(player)
	}
	if !self {
		clientAppendScoreFormat(text, "DM_Loss", &player.NameFinal[0])
		return 1
	}
	if !player.Info().IsFemale() {
		clientAppendScoreFormat(text, "DM_MaleVictory", nil)
	} else {
		clientAppendScoreFormat(text, "DM_FemaleVictory", nil)
	}
	return 0
}

func clientMatchTeamText(op netmsg.Op, text []uint16, team *server.Team, rawCode uint16, roundEndCause byte) int32 {
	local := teamObjectByNetCode418C80(uint32(ClientPlayerNetCode()))
	var name *uint16
	var member bool
	if team != nil {
		name = team.NameUTF16()
		member = Nox_xxx_teamCompare2_419180(local, team.IDVal) != 0
	}
	switch op {
	case netmsg.MSG_REPORT_FLAG_BALL_WINNER:
		if Nox_xxx_teamCompare2_419180(local, server.TeamID(rawCode)) != 0 {
			clientAppendScoreFormat(text, "TeamWon", nil)
			return 0
		}
		var teamText [256]uint16
		clientAppendScoreFormat(teamText[:], "teamformat", name)
		clientAppendScoreFormat(text, "FB_Victory", &teamText[0])
		return 1
	case netmsg.MSG_REPORT_FLAG_WINNER:
		if team == nil {
			clientAppendScoreFormat(text, "CTF_Tie", nil)
			return 0
		}
		clientAppendScoreFormat(text, "CTF_Victory", name)
		return int32(bool2int(!member))
	}

	elimination := noxflags.HasGame(noxflags.GameModeElimination)
	if team == nil {
		if elimination {
			clientAppendScoreFormat(text, "HL_Tie", nil)
		} else {
			clientAppendScoreFormat(text, "DM_Tie", nil)
		}
		return 0
	}
	if elimination {
		clientAppendScoreFormat(text, "HL_Header", nil)
		if member {
			yourTeam := loadLocalizedString("HL_YourTeam", clientDecodeStringsFile)
			clientAppendScoreFormat(text, "HL_Victory", yourTeam)
		} else {
			var format, named [256]uint16
			teamLabel := loadLocalizedString("Team", clientDecodeStringsFile)
			clientAppendScoreFormat(format[:], "HL_Victory", teamLabel)
			formatWideStringArgs(named[:], &format[0], name, nil)
			clientAppendScoreText(text, &named[0])
		}
	} else if member {
		clientAppendScoreFormat(text, "DM_TeamVictory", nil)
	} else {
		var teamText [256]uint16
		clientAppendScoreFormat(teamText[:], "Team", name)
		clientAppendScoreFormat(text, "DM_Loss", &teamText[0])
	}
	if roundEndCause == server.MatchWinnerByScore {
		applyTeamRoundResult_4948B0(team)
	}
	return int32(bool2int(!member))
}

// The GAME.EXE packet switch receives the winner at 00490DCE (FlagBall),
// 00490F20 (player), 00491205 (team) and 0049151D (flag team).
func clientMatchWinnerPacket(op netmsg.Op, data []byte) {
	winnerID := binary.LittleEndian.Uint16(data[server.MatchWinnerReportIDOffset:server.MatchWinnerReportCauseOffset])
	var team *server.Team
	if op != netmsg.MSG_REPORT_DEATHMATCH_WINNER {
		team = GetServer().S().Teams.ByID(server.TeamID(winnerID))
	}
	if !Nox_client_isConnected() {
		return
	}
	serverFrame := binary.LittleEndian.Uint32(data[server.MatchWinnerReportFrameOffset:server.MatchWinnerReportSize])
	mapChangeFrame := uint32(legacyWords.mapChangeFrame_6F9838)
	signedFrame := op == netmsg.MSG_REPORT_FLAG_BALL_WINNER || op == netmsg.MSG_REPORT_DEATHMATCH_WINNER
	if signedFrame && int32(serverFrame) <= int32(mapChangeFrame) || !signedFrame && serverFrame <= mapChangeFrame {
		return
	}

	var text [256]uint16
	roundEndCause := data[server.MatchWinnerReportCauseOffset]
	clientMatchTimeLimit(op, roundEndCause, text[:])
	Nox_xxx_clientPlaySoundSpecial_452D80(309, 100)
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.SetGame(noxflags.GameRoundEnded)
	}
	if op != netmsg.MSG_REPORT_DEATHMATCH_WINNER {
		resetRoundEndDisplayTimer_435570()
	}
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		ShowRoundEndRankView_470510()
	}
	var backgroundStyle int32
	if op == netmsg.MSG_REPORT_DEATHMATCH_WINNER {
		resetRoundEndDisplayTimer_435570()
		backgroundStyle = clientMatchPlayerText(text[:], winnerID, roundEndCause)
	} else {
		backgroundStyle = clientMatchTeamText(op, text[:], team, winnerID, roundEndCause)
	}
	setRoundEndOverlayText_435700(&text[0], backgroundStyle)
	closeServerOptionsWindow_4597E0(false)
}

func clientScorePacket(op netmsg.Op, data []byte) int {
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
	if len(data) < size {
		return -1
	}
	switch op {
	case netmsg.MSG_REPORT_LESSON:
		receivePlayerScoreReport_4909DF(data)
	case netmsg.MSG_REPORT_TREASURE_COUNT:
		receiveScavengerTreasureReport_490CED(data)
	default:
		clientMatchWinnerPacket(op, data)
	}
	return size
}
