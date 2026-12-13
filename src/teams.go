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
	noxflags.SetGame(noxflags.GameModeCoopTeam)
	t := s.Teams.GetOrCreate(1)
	if localMembership := teamMembershipByNetCode_418C80(legacy.ClientPlayerNetCode()); localMembership != nil {
		legacy.Nox_xxx_createAtImpl_4191D0(t.ID(), localMembership, 0, legacy.ClientPlayerNetCode(), 0)
	}
	if t != nil {
		text := s.Strings().GetStringInFile("COOP", "C:\\NoxPost\\src\\common\\System\\team.c")
		t.SetNameAndMode_418800(text, 0)
	}
	noxflags.UnsetGamePlay(noxflags.GameplayTeamDamage)
}

func (s *Server) TeamRemove(t *server.Team, netUpd bool) {
	if t == nil || s.Teams.ByID(t.ID()) == nil {
		return
	}
	name := t.Name()
	if noxflags.HasGame(noxflags.GameHost) && netUpd {
		s.NetTeamRemove(t)
	}
	for pl := s.Players.First(); pl != nil; pl = s.Players.Next(pl) {
		objt := teamMembershipByNetCode_418C80(pl.NetCode())
		if objt != nil && objt.ID == t.ID() {
			legacy.DetachTeamMember_418E40(t, objt)
		}
	}
	s.Teams.DetachAllObjects(t)
	s.Teams.SetTeamFlag(t, nil)
	t.Reset()
	s.Teams.ActiveCnt--
	s.Teams.HookCreateOrRemove()
	if noxflags.HasGame(noxflags.GameHost) {
		legacy.RemoveServerRosterTeam_456EA0(name)
	}
}

func (s *Server) TeamsRemoveActive(notifyReset bool) int {
	noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
	for i := 1; i < len(s.Teams.Arr); i++ {
		t := &s.Teams.Arr[i]
		if t.Active() {
			s.TeamRemove(t, false)
		}
	}
	if !notifyReset {
		return 0
	}
	legacy.ResetServerRosterTeams_456FA0() // TODO: GUI callback?
	return s.SendTeamPacket(0x07)
}
