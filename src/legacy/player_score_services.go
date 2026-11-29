package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_playerUpdateScoreNative54D980(victim, killer, assist *server.Object, tracking uint32) {
	server.PlayerUpdateScore54D980(victim, killer, assist, tracking, playerUpdateScoreRuntime54D980(GetServer()))
}

func Nox_xxx_playerHandleKotrDeathNative54DC40(victim, killer *server.Object) {
	server.PlayerHandleKotrDeath54DC40(victim, killer, playerHandleKotrDeathRuntime54DC40(GetServer()))
}

func Nox_xxx_playerHandleElimDeathNative54D7A0(victim, killer *server.Object) {
	server.PlayerHandleElimDeath54D7A0(victim, killer, playerUpdateScoreRuntime54D980(GetServer()))
}

func playerHandleKotrDeathRuntime54DC40(srv Server) server.PlayerHandleKotrDeathRuntime54DC40 {
	s := srv.S()
	return server.PlayerHandleKotrDeathRuntime54DC40{
		PlayerUpdateScoreRuntime54D980: playerUpdateScoreRuntime54D980(srv),
		IsCrown:                        unitHasCrown,
		BalanceFloat:                   s.Balance.Float,
		FloatToInt:                     server.PlayerKotrPoints54DC40,
		GameplayFlag: func(mask uint32) bool {
			return noxflags.HasGamePlay(noxflags.GameplayFlag(mask))
		},
		DropCrowns: func(owner, target *server.Object) {
			s.DropOwnedCrowns4ED050(owner, target, dropOwnedCrownsRuntime4ED050(s))
		},
	}
}

func playerUpdateScoreRuntime54D980(srv Server) server.PlayerUpdateScoreRuntime54D980 {
	s := srv.S()
	return server.PlayerUpdateScoreRuntime54D980{
		HasTeam:  func(team *server.ObjectTeam) bool { return team.Has() },
		TeamByID: func(id uint8) *server.Team { return s.Teams.ByID(server.TeamID(id)) },
		AddScore: func(unit *server.Object, value uint32) {
			server.PlayerScoreAdd4D8E90(unit, value)
		},
		SubtractScore: func(unit *server.Object, value uint32) {
			server.PlayerScoreSubtract4D8EC0(unit, value)
		},
		ReportLesson:       s.Nox_xxx_netReportLesson_4D8EF0,
		IncrementElimDeath: srv.PlayerIncrementElimDeath4D8D40,
		TeamChangeLessons: func(team *server.Team, value int32) {
			s.TeamChangeLessons(team, int(value))
		},
		ObserverMode:   func() uint32 { return uint32(Get_dword_5d4594_2650652()) },
		ObserverUpdate: flagPickupObserverUpdate425CA0,
	}
}
