package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	MatchWinnerReportSize        = 8
	MatchWinnerReportIDOffset    = 1 // GAME.EXE 004D8C67 writes the team ID, 004D8BAF writes a player net code.
	MatchWinnerReportCauseOffset = 3 // GAME.EXE 004D8CBD writes the reason for ending the round.
	MatchWinnerReportFrameOffset = 4 // GAME.EXE 004D8CC1 writes the server frame.

	MatchWinnerByScore     = 0
	MatchWinnerByTimeLimit = 1
	FlagWinnerNoTeamID     = 0xFFFF // GAME.EXE 004D8C90 encodes a tie for the flag report.
)

func matchWinnerTeamID(team *Team, noWinnerID uint16) uint16 {
	if team == nil {
		return noWinnerID
	}
	return uint16(uint8(team.ID()))
}

// GAME.EXE 004D8B90, 004D8BF0, 004D8C40 and 004D8C80 share the report layout.
func encodeMatchWinnerReport(op netmsg.Op, winnerID uint16, roundEndCause uint8, serverFrame uint32) [MatchWinnerReportSize]byte {
	packet := [MatchWinnerReportSize]byte{byte(op)}
	binary.LittleEndian.PutUint16(packet[MatchWinnerReportIDOffset:], winnerID)
	packet[MatchWinnerReportCauseOffset] = roundEndCause
	binary.LittleEndian.PutUint32(packet[MatchWinnerReportFrameOffset:], serverFrame)
	return packet
}

// SendMatchWinner publishes the original eight-byte reliable winner report.
func (s *Server) SendMatchWinner(op netmsg.Op, winnerID uint16, roundEndCause uint8, serverFrame uint32) int32 {
	packet := encodeMatchWinnerReport(op, winnerID, roundEndCause, serverFrame)
	return int32(s.QueueSequencedImportantPacket_4E5390(ImportantBroadcastRecipient, packet[:], nil, 1))
}

// SendFlagBallWinner_4D8C40 reports the winning team after a FlagBall goal.
// GAME.EXE 004D8C40 (PE32 file offset 0xD8C40) reads the team byte at +0x39.
func (s *Server) SendFlagBallWinner_4D8C40(winningTeam *Team) int32 {
	return s.SendMatchWinner(netmsg.MSG_REPORT_FLAG_BALL_WINNER, uint16(winningTeam.ID()), MatchWinnerByScore, s.Frame())
}

// SendFlagWinner_4D8C80 reports a flag-mode round result, including a tie.
// GAME.EXE 004D8C80 is at PE32 file offset 0xD8C80.
func (s *Server) SendFlagWinner_4D8C80(winningTeam *Team, roundEndCause uint8) int32 {
	return s.SendMatchWinner(netmsg.MSG_REPORT_FLAG_WINNER, matchWinnerTeamID(winningTeam, FlagWinnerNoTeamID), roundEndCause, s.Frame())
}

func (s *Server) sendFlagBallTimeLimitWinner_5099B0(winningTeam *Team) int32 {
	return s.SendMatchWinner(netmsg.MSG_REPORT_FLAG_BALL_WINNER, matchWinnerTeamID(winningTeam, 0), MatchWinnerByScore, s.Frame())
}

func teamHighScoreWinnerNative5099B0(
	firstTeam func() *Team,
	nextTeam func(*Team) *Team,
	sendFlagBall func(*Team) int32,
	sendFlagWinner func(*Team, uint8) int32,
	gameFlags func() noxflags.GameFlag,
	setGameFlags func(noxflags.GameFlag),
) int32 {
	return teamHighScoreWinner5099B0(teamHighScoreWinnerHooks5099B0[*Team]{
		firstTeam: firstTeam,
		nextTeam:  nextTeam,
		loadTeamScore: func(team *Team) int32 {
			return team.Score
		},
		setGameFlags: func(flags uint32) {
			setGameFlags(noxflags.GameFlag(flags))
		},
		hasGameFlags: func(flags uint32) bool {
			return gameFlags().Has(noxflags.GameFlag(flags))
		},
		sendFlagBall:   sendFlagBall,
		sendFlagWinner: sendFlagWinner,
	})
}

// TeamHighScoreWinner5099B0 binds GAME.EXE 005099B0 to native Team pointers
// and emits the winner packet without passing a Team address through C int.
func (s *Server) TeamHighScoreWinner5099B0() int32 {
	return s.TeamHighScoreWinnerWithGameFlags5099B0(noxflags.GetGame, noxflags.SetGame)
}

// TeamHighScoreWinnerWithGameFlags5099B0 reads mode after setting round ended.
func (s *Server) TeamHighScoreWinnerWithGameFlags5099B0(gameFlags func() noxflags.GameFlag, setGameFlags func(noxflags.GameFlag)) int32 {
	return teamHighScoreWinnerNative5099B0(
		s.Teams.First,
		s.Teams.Next,
		s.sendFlagBallTimeLimitWinner_5099B0,
		s.SendFlagWinner_4D8C80,
		gameFlags,
		setGameFlags,
	)
}
