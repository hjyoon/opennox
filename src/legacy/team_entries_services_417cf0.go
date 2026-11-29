package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var teamEntriesDefaults417CF0 = teamEntriesRuntime417CF0{
	RemoveActive: func() int32 { return int32(GetServer().TeamsRemoveActive(false)) },
	Limit:        func() int32 { return int32(worldWordStorage.team_entries_limit) },
	Count:        func() byte { return byte(GetServer().S().Teams.Count()) },
	SetGameplay:  func(v uint32) { noxflags.SetGamePlay(noxflags.GameplayFlag(v)) },
	AutoAssign:   func(v int32) { TeamAutoAssign4181F0(v != 0) },
	FirstTeam:    func() *server.Team { return GetServer().S().Teams.First() },
	NextTeam:     func(t *server.Team) *server.Team { return GetServer().S().Teams.Next(t) },
	FirstUnit:    func() *server.Object { return GetServer().S().Players.FirstUnit() },
	NextUnit:     func(u *server.Object) *server.Object { return GetServer().S().Players.NextUnit(u) },
	ByID:         func(id server.TeamID) *server.Team { return GetServer().S().Teams.ByID(id) },
	ClientCode:   func() uint32 { return uint32(ClientPlayerNetCode()) },
	NoRendering:  func() bool { return noxflags.HasEngine(noxflags.EngineNoRendering) },
	Change: func(value *server.ObjectTeam, team *server.Team, code int32) {
		changeTeam4196D0(value, team, uint32(code), 0)
	},
	Attach: func(id server.TeamID, value *server.ObjectTeam, code int32) {
		createTeamAt4191D0(id, value, 1, uint32(code), 0)
	},
	Prepare: func(t *server.Team) {
		if teamRosterPrepare != nil {
			teamRosterPrepare(t)
		}
	},
	Flag512: func() bool { return noxflags.HasGame(noxflags.GameFlag(512)) },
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
