package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func clientScorePlayer(data []byte) *server.Player {
	code := binary.LittleEndian.Uint16(data[1:3]) & 0x7fff
	return lookupPlayerByNetCode417040(uint32(code))
}

func clientScoreLesson(data []byte) {
	settings := (*server.Settings2)(gameSettingsRecordPointer_416590(0))
	if !Nox_client_isConnected() {
		return
	}
	player := clientScorePlayer(data)
	if player == nil {
		return
	}
	deaths := binary.LittleEndian.Uint32(data[7:11])
	if !noxflags.HasGame(noxflags.GameHost) {
		player.Lessons = int32(binary.LittleEndian.Uint32(data[3:7]))
		player.DeathCount = deaths
		player.ScoreReportFrame = gameFrame()
	}
	if noxflags.HasGame(noxflags.GameModeElimination) && int32(deaths) >= int32(settings.ScoreLimit) {
		var text [256]uint16
		clientAppendScoreFormat(text[:], "Eliminated", &player.NameFinal[0])
		Nox_xxx_clientPlaySoundSpecial_452D80(312, 100)
		printCenteredText445490(&text[0])
	}
}

func clientScoreTreasure(data []byte) {
	if !Nox_client_isConnected() {
		return
	}
	player := clientScorePlayer(data)
	if player == nil {
		return
	}
	if !noxflags.HasGame(noxflags.GameHost) && gameFrame() > player.TreasureReportFrame {
		player.TreasureCount = uint32(binary.LittleEndian.Uint16(data[3:5]))
		player.TreasureGoal = uint32(binary.LittleEndian.Uint16(data[5:7]))
		player.TreasureReportFrame = gameFrame()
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

func clientMatchTimeLimit(op netmsg.Op, reason byte, text []uint16) {
	if reason != 1 {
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

func clientMatchPlayerText(text []uint16, rawCode uint16, reason byte) int32 {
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
			if reason == 0 {
				applyPlayerMatchWinner(player)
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
	if reason == 0 {
		applyPlayerMatchWinner(player)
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

func clientMatchTeamText(op netmsg.Op, text []uint16, team *server.Team, rawCode uint16, reason byte) int32 {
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
	if reason == 0 {
		applyTeamMatchWinner(team)
	}
	return int32(bool2int(!member))
}

func clientMatchWinnerPacket(op netmsg.Op, data []byte) {
	code := binary.LittleEndian.Uint16(data[1:3])
	var team *server.Team
	if op != netmsg.MSG_REPORT_DEATHMATCH_WINNER {
		team = GetServer().S().Teams.ByID(server.TeamID(code))
	}
	if !Nox_client_isConnected() {
		return
	}
	frame := binary.LittleEndian.Uint32(data[4:8])
	last := uint32(legacyWords.mapChangeFrame_6F9838)
	signedFrame := op == netmsg.MSG_REPORT_FLAG_BALL_WINNER || op == netmsg.MSG_REPORT_DEATHMATCH_WINNER
	if signedFrame && int32(frame) <= int32(last) || !signedFrame && frame <= last {
		return
	}

	var text [256]uint16
	reason := data[3]
	clientMatchTimeLimit(op, reason, text[:])
	Nox_xxx_clientPlaySoundSpecial_452D80(309, 100)
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.SetGame(noxflags.GameRoundEnded)
	}
	if op != netmsg.MSG_REPORT_DEATHMATCH_WINNER {
		initClientGameTime()
	}
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		ShowRoundEndRankView_470510()
	}
	var style int32
	if op == netmsg.MSG_REPORT_DEATHMATCH_WINNER {
		initClientGameTime()
		style = clientMatchPlayerText(text[:], code, reason)
	} else {
		style = clientMatchTeamText(op, text[:], team, code, reason)
	}
	setClientResultText(&text[0], style)
	closeServerOptionsWindow_4597E0(false)
}

func clientScorePacket(op netmsg.Op, data []byte) int {
	var size int
	switch op {
	case netmsg.MSG_REPORT_LESSON:
		size = 11
	case netmsg.MSG_REPORT_TREASURE_COUNT:
		size = 7
	case netmsg.MSG_REPORT_FLAG_BALL_WINNER, netmsg.MSG_REPORT_FLAG_WINNER,
		netmsg.MSG_REPORT_DEATHMATCH_WINNER, netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER:
		size = 8
	default:
		return 0
	}
	if len(data) < size {
		return -1
	}
	switch op {
	case netmsg.MSG_REPORT_LESSON:
		clientScoreLesson(data)
	case netmsg.MSG_REPORT_TREASURE_COUNT:
		clientScoreTreasure(data)
	default:
		clientMatchWinnerPacket(op, data)
	}
	return size
}
