package opennox

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE VA 0x418C80, PE32 file offset 0x018C80.
func teamMembershipByNetCode_418C80(code int) *server.ObjectTeam {
	if noxflags.HasGame(noxflags.GameHost) {
		p := noxServer.getObjectFromNetCode(code)
		if p != nil {
			return p.TeamPtr()
		}
	} else {
		p := noxClient.Objs.ByNetCodeDynamic(code)
		if p != nil {
			return p.TeamPtr()
		}
	}
	return nil
}

func (s *Server) createCoopTeam() {
	legacy.SetGameFlagsInWorld_40A4D0(s.Server, noxflags.GameModeCoopTeam)
	t := s.Teams.GetOrCreate(1)
	if s == noxServer {
		if localMembership := teamMembershipByNetCode_418C80(legacy.ClientPlayerNetCode()); localMembership != nil {
			legacy.Nox_xxx_createAtImpl_4191D0(t.ID(), localMembership, 0, legacy.ClientPlayerNetCode(), 0)
		}
	}
	if t != nil {
		text := s.Strings().GetStringInFile("COOP", "C:\\NoxPost\\src\\common\\System\\team.c")
		t.SetNameAndMode_418800(text, 0)
	}
	legacy.UnsetGameplayFlagsInWorld_417D70(s.Server, noxflags.GameplayTeamDamage)
}

func (s *Server) TeamRemove(t *server.Team, notifyClients bool) {
	s.RemoveTeam_418F20(t, notifyClients)
}

// RemoveTeam_418F20 retires the team before notifying the roster callback.
func (s *Server) RemoveTeam_418F20(t *server.Team, notifyClients bool) {
	if t == nil || s.Teams.ByID(t.ID()) == nil {
		return
	}
	name := t.Name()
	if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameHost) && notifyClients {
		s.NetTeamRemove(t)
	}
	s.detachPlayersFromRemovedTeam_418F93(t)
	s.Teams.RetireTeam_418FD4(t)
	s.Teams.HookCreateOrRemove()
	if s == noxServer && legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameHost) {
		legacy.RemoveServerRosterTeam_456EA0(name)
	}
}

// GAME.EXE 00418F93–00418FD2 (PE32 0x018F93–0x018FD2) resolves the
// membership of each live player before clearing the team record.
func (s *Server) detachPlayersFromRemovedTeam_418F93(t *server.Team) {
	for pl := s.Players.First(); pl != nil; pl = s.Players.Next(pl) {
		member := legacy.TeamObjectByNetCodeInWorld_418C80(s.Server, pl.NetCodeVal)
		if member != nil && member.ID == t.ID() {
			legacy.DetachTeamMemberInWorld_418E40(s.Server, t, member)
		}
	}
}

// TeamsRemoveActive scans the current slots and then optionally broadcasts
// the reset from GAME.EXE 00419030 (PE32 0x019030).
func (s *Server) TeamsRemoveActive(notifyReset bool) int {
	legacy.UnsetGameplayFlagsInWorld_417D70(s.Server, noxflags.GameplayUseTeams)
	for i := 1; i < len(s.Teams.Arr); i++ {
		t := &s.Teams.Arr[i]
		if t.Active() {
			s.RemoveTeam_418F20(t, false)
		}
	}
	if !notifyReset {
		return 0
	}
	if s == noxServer {
		legacy.ResetServerRosterTeams_456FA0()
	}
	return s.SendTeamPacket(0x07)
}
