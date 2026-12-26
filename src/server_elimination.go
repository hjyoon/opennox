package opennox

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// updateEliminationMatch_4D2E28 applies the grace-period rules and considers
// sudden death after the first positive death count. GAME.EXE PE32 0x0D2E28.
func (s *Server) updateEliminationMatch_4D2E28() {
	world := s.Server
	if legacy.EliminationGraceElapsedInWorld_40AA00(world) == 0 {
		s.eliminationObserverRulesApplied_74E734 = false
	} else if !s.eliminationObserverRulesApplied_74E734 {
		s.applyEliminationObserverRules_4D2FF0()
	}
	if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameSuddenDeath) || s.MatchCountdownOverrideActive_40A300() {
		return
	}
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		// 004D2E82 uses JG on the signed PE32 death count.
		if int32(player.DeathCount) <= 0 {
			continue
		}
		if legacy.EliminationGraceElapsedInWorld_40AA00(world) != 0 {
			s.maybeStartEliminationCountdown_4D2EA3()
		}
		return
	}
}

// GAME.EXE 004D2EA3 and 004D8DF4 apply the same team and individual
// countdown rules (PE32 0x0D2EA3 and 0x0D8DF4).
func (s *Server) maybeStartEliminationCountdown_4D2EA3() {
	world := s.Server
	if !legacy.GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayUseTeams) {
		if legacy.CountRoundParticipantsInWorld_40A770(world) < legacy.SuddenDeathPlayerThresholdInWorld_40AA40(world) {
			s.startEliminationCountdown_4D2F19()
		}
		return
	}
	if int(uint8(s.Teams.Count())) >= legacy.SuddenDeathPlayerThresholdInWorld_40AA40(world) {
		return
	}
	for team := s.Teams.First(); team != nil; team = s.Teams.Next(team) {
		if legacy.CountNonEliminatedPlayersInTeamInWorld_40A830(world, team) == 1 {
			s.startEliminationCountdown_4D2F19()
			return
		}
	}
}

// Both original branches store the balance value as binary32 before the
// signed DWORD conversion at 00419A70. The store is at PE32 0x0D2F1E.
func (s *Server) startEliminationCountdown_4D2F19() {
	flags := legacy.GameFlagsInWorld_40A5B0(s.Server)
	seconds := server.EliminationCountdownSeconds(s.Balance.FloatForGameFlags("SuddenDeathCountdown", flags))
	s.StartMatchCountdownOverride_40A2A0(seconds, "Settings.c:SuddenDeathImminent")
}

// applyEliminationObserverRules_4D2FF0 marks observers after the grace period.
// GAME.EXE 004D2FF0 starts at PE32 file offset 0x0D2FF0.
func (s *Server) applyEliminationObserverRules_4D2FF0() {
	world := s.Server
	if legacy.CheckRoundEntryEligibilityInWorld_40AA70(world) != 0 {
		s.eliminationObserverRulesApplied_74E734 = true
		return
	}
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		if player.StatusFlags&server.PlayerStatusObserver != 0 {
			legacy.SetPlayerStatusInWorld_4174F0(world, player, server.PlayerStatusRoundEntryRestricted)
		}
	}
	s.eliminationObserverRulesApplied_74E734 = true
}
