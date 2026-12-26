package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var teamEntriesDefaults417CF0 = teamEntriesRuntime417CF0{
	RemoveActiveTeams:  func() int32 { return int32(GetServer().TeamsRemoveActive(false)) },
	MapFlagCount:       func() int32 { return int32(*flagObjectCountInWorld_654D58(activeGameSettingsWorld())) },
	ActiveTeamCount:    func() byte { return byte(GetServer().S().Teams.Count()) },
	SetGameplayFlags:   func(flags uint32) { noxflags.SetGamePlay(noxflags.GameplayFlag(flags)) },
	AutoAssignPlayers:  func(resetMemberships int32) { TeamAutoAssign4181F0(resetMemberships != 0) },
	FirstTeam:          func() *server.Team { return GetServer().S().Teams.First() },
	NextTeam:           func(t *server.Team) *server.Team { return GetServer().S().Teams.Next(t) },
	FirstPlayerUnit:    func() *server.Object { return GetServer().S().Players.FirstUnit() },
	NextPlayerUnit:     func(unit *server.Object) *server.Object { return GetServer().S().Players.NextUnit(unit) },
	TeamByID:           func(id server.TeamID) *server.Team { return GetServer().S().Teams.ByID(id) },
	LocalPlayerNetCode: func() uint32 { return uint32(ClientPlayerNetCode()) },
	NoRendering:        func() bool { return noxflags.HasEngine(noxflags.EngineNoRendering) },
	ChangeMembership: func(value *server.ObjectTeam, team *server.Team, code int32) {
		changeTeamMembership_4196D0(value, team, uint32(code), 0)
	},
	AttachMember: func(id server.TeamID, value *server.ObjectTeam, code int32) {
		createTeamAt4191D0(id, value, 1, uint32(code), 0)
	},
	AddRosterTeam: func(t *server.Team) {
		addServerRosterTeam_457230(t.NameUTF16())
	},
	CoopTeams: func() bool { return noxflags.HasGame(noxflags.GameModeCoopTeam) },
	Alloc: func(n uintptr) unsafe.Pointer {
		p, _ := alloc.Calloc(1, n)
		return p
	},
	Free: func(p unsafe.Pointer) {
		if p != nil {
			alloc.FreePtr(p)
		}
	},
	Send: func(p unsafe.Pointer, n int) {
		sendTeamMembershipPacket(unsafe.Slice((*byte)(p), n))
	},
}
