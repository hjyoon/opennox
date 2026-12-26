package opennox

import (
	"slices"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestTeamRemovalRetainsMapMembershipAndReusesSlot_418F20(t *testing.T) {
	for _, tc := range []struct {
		name      string
		removeAll bool
	}{
		{name: "single team"},
		{name: "all active teams", removeAll: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := server.New(nil, console.NewMultiPrinter(), strMan)
			s := &Server{Server: world}
			t.Cleanup(world.Close)
			oldServer, oldGame, oldTeamPlay := noxServer, noxflags.GetGame(), noxflags.HasGamePlay(noxflags.GameplayUseTeams)
			noxServer = s
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost)
			noxflags.SetGamePlay(noxflags.GameplayUseTeams)
			t.Cleanup(func() {
				noxServer = oldServer
				noxflags.ResetGame()
				noxflags.SetGame(oldGame)
				if !oldTeamPlay {
					noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
				} else {
					noxflags.SetGamePlay(noxflags.GameplayUseTeams)
				}
			})

			const teamID = 3
			team := s.Teams.Create(teamID)
			flag := &server.Object{NetCode: 452}
			unit := &server.Object{NetCode: 451, ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive}
			s.Players.NewRaw(int(unit.NetCode))
			s.Objs.SetObjects(unit)
			t.Cleanup(func() { s.Objs.SetObjects(nil) })
			s.Teams.AttachObject(unit.TeamPtr(), teamID)
			s.Teams.AttachObject(flag.TeamPtr(), teamID)
			s.Teams.SetTeamFlag(team, flag)

			notified := 0
			s.Teams.OnCreateOrRemove(func() {
				if team.Active() {
					return // The same hook also sees the later replacement team.
				}
				notified++
				if s.Teams.Count() != 0 || s.Teams.FirstObjectTeam(team) != nil || s.Teams.TeamFlag(team) != nil {
					t.Fatal("roster callback observed a partially retired team")
				}
				if unit.TeamPtr().ID != 0 || flag.TeamPtr().ID != teamID {
					t.Fatalf("player and map object membership = %d, %d", unit.TeamPtr().ID, flag.TeamPtr().ID)
				}
			})
			if tc.removeAll {
				s.TeamsRemoveActive(false)
			} else {
				s.TeamRemove(team, false)
			}
			if notified != 1 || s.Teams.ByID(teamID) != nil || s.Teams.NextObjectTeam(flag.TeamPtr()) != nil {
				t.Fatal("team or member links survived removal")
			}
			if noxflags.HasGamePlay(noxflags.GameplayUseTeams) == tc.removeAll {
				t.Fatal("unexpected Use Teams setting after removal")
			}

			replacement := s.Teams.Create(teamID)
			if replacement != team || s.Teams.MemberCount(replacement) != 0 || s.Teams.FirstObjectTeam(replacement) != nil {
				t.Fatal("reused team slot has old members")
			}
			s.Teams.AttachObject(flag.TeamPtr(), teamID)
			if s.Teams.FirstObjectTeam(replacement) != flag.TeamPtr() || s.Teams.MemberCount(replacement) != 1 {
				t.Fatal("retired ownership prevented the map object from attaching again")
			}
		})
	}
}

func TestTeamRetirementUsesTheRequestedWorld(t *testing.T) {
	legacy.InitBlobData()
	for _, all := range []bool{false, true} {
		name := "remove one"
		if all {
			name = "remove all"
		}
		t.Run(name, func(t *testing.T) {
			const teamID = server.TeamID(3)
			const netCode = uint32(451)
			newWorld := func() (*Server, *server.Team, *server.Object) {
				core := server.New(nil, console.NewMultiPrinter(), strman.New())
				t.Cleanup(core.Close)
				core.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeChat
				core.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
				host := &Server{Server: core}
				core.ExtServer = host
				team := core.Teams.GetOrCreate(teamID)
				unit := &server.Object{NetCode: netCode, ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive}
				core.Players.NewRaw(int(netCode))
				core.Objs.SetObjects(unit)
				t.Cleanup(func() { core.Objs.SetObjects(nil) })
				core.Teams.AttachObject(unit.TeamPtr(), teamID)
				return host, team, unit
			}
			active, activeTeam, activePlayer := newWorld()
			outgoing, outgoingTeam, outgoingPlayer := newWorld()
			previous := noxServer
			noxServer = active
			t.Cleanup(func() { noxServer = previous })
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int {
				t.Error("the active match received the other match's team notification")
				return 0
			}
			var packets [][]byte
			outgoing.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, remove, sequence int) int {
				if recipient != server.ImportantExcludeRecipient|server.HostPlayerIndex || remove != 1 || sequence != server.ImportantPacketSequenced {
					t.Errorf("unexpected team recipient, remove or sequence: %d, %d, %d", recipient, remove, sequence)
				}
				packets = append(packets, slices.Clone(packet))
				return 1
			}
			want := []byte{byte(netmsg.MSG_TEAM_MSG), 6, byte(teamID), 0, 0, 0}
			if all {
				outgoing.TeamsRemoveActive(true)
				want = []byte{byte(netmsg.MSG_TEAM_MSG), 7}
			} else {
				outgoing.TeamRemove(outgoingTeam, true)
			}
			if !activeTeam.Active() || activePlayer.TeamVal.ID != teamID || active.Teams.MemberCount(activeTeam) != 1 {
				t.Fatalf("the active match lost its team membership: active=%v player team=%d", activeTeam.Active(), activePlayer.TeamVal.ID)
			}
			if outgoingTeam.Active() || outgoingPlayer.TeamVal.ID != 0 || outgoing.Teams.Count() != 0 {
				t.Fatalf("the retiring match kept a team membership: active=%v player team=%d", outgoingTeam.Active(), outgoingPlayer.TeamVal.ID)
			}
			if len(packets) != 1 || !slices.Equal(packets[0], want) {
				t.Fatalf("team retirement packets = %x, want %x", packets, want)
			}
			if !active.GameFlags.GameplayFlags_654D60.Has(noxflags.GameplayUseTeams) ||
				outgoing.GameFlags.GameplayFlags_654D60.Has(noxflags.GameplayUseTeams) == all {
				t.Fatal("team retirement changed the wrong Use Teams setting")
			}
		})
	}
}
