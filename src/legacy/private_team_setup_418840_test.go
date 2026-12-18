//go:build cgo

package legacy

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

type privateTeamSetupTestServer struct {
	Server
	world  *server.Server
	remove func(bool)
}

func (s *privateTeamSetupTestServer) S() *server.Server { return s.world }
func (s *privateTeamSetupTestServer) TeamsRemoveActive(hooks bool) int {
	s.remove(hooks)
	return 0
}

func TestPrivateTeamSetup418840CABI(t *testing.T) {
	// The expected sequence and written fields come from executing GAME.EXE
	// 418840, with its settings selectors, UTF-16 fields and gameplay tail.
	for _, tc := range []struct {
		name              string
		limit             byte
		capacity          int
		headless, records bool
		recordTeams       []int // -1 means the previous team pointer survived
		playerTeams       [8]server.TeamID
		events            string
	}{
		{"live-limit", 255, 3, true, true, []int{1, 2, -1}, [8]server.TeamID{0, 1, 2, 0, 0, 0, 9, 2},
			"[remove create descriptor:1 attach:102 create descriptor:2 attach:103 attach:108 observer:105 observer:106]"},
		{"capacity", 2, 1, true, true, []int{1, 0, 0}, [8]server.TeamID{0, 1, 0, 0, 0, 0, 9, 0},
			"[remove create descriptor:1 attach:102 observer:105 observer:106 observer:108]"},
		{"zero-limit", 0, 3, false, true, []int{-1, -1, -1}, [8]server.TeamID{0, 0, 0, 0, 0, 0, 9, 0},
			"[remove observer:101 observer:102 observer:105 observer:106 observer:108]"},
		{"empty", 255, 3, true, false, nil, [8]server.TeamID{0, 0, 0, 0, 0, 0, 9, 0},
			"[remove observer:102 observer:105 observer:106 observer:108]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			privateRecordsDefaultStore(t)
			privatePlayerRecords4259C0.init()
			world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
			defer world.Close()
			previous := world.Teams.Arr[16].C()
			world.Teams.Arr = world.Teams.Arr[:1+tc.capacity]
			for i := 1; i < len(world.Teams.Arr); i++ {
				// 418800 terminates the copied name at unit 20 and leaves
				// the adjacent unit at offset 42 untouched.
				*(*uint16)(unsafe.Add(world.Teams.Arr[i].C(), 42)) = 0xc120
			}

			settings := (*server.Settings)(serverSettingsAddress_416640())
			activeSettings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
			oldLimit, oldFlags := settings.PrivateTeamLimit, activeSettings.GameFlags
			oldGame, oldEngine, oldGameplay := noxflags.GetGame(), noxflags.GetEngine(), noxflags.GetGamePlay()
			oldServer, oldObserver, oldLocal := GetServer, EnterObserverMode_4E6860, clientPlayerNetCode
			defer func() {
				settings.PrivateTeamLimit, activeSettings.GameFlags = oldLimit, oldFlags
				noxflags.ResetGame()
				noxflags.SetGame(oldGame)
				noxflags.ResetEngine()
				noxflags.SetEngine(oldEngine)
				noxflags.UnsetGamePlay(noxflags.GetGamePlay())
				noxflags.SetGamePlay(oldGameplay)
				GetServer, EnterObserverMode_4E6860, clientPlayerNetCode = oldServer, oldObserver, oldLocal
			}()
			settings.PrivateTeamLimit, activeSettings.GameFlags = tc.limit, 0x1933
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameModeCoopTeam)
			noxflags.ResetEngine()
			if tc.headless {
				noxflags.SetEngine(noxflags.EngineNoRendering)
			}
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(noxflags.GameplayFlag1 | noxflags.GameplayFlag4)
			clientPlayerNetCode = 101

			var events []string
			bridge := &privateTeamSetupTestServer{world: world, remove: func(hooks bool) {
				if !hooks || activeSettings.GameFlags != 0x1933 {
					t.Error("removal should precede the settings update")
				}
				events = append(events, "remove")
				activeSettings.GameFlags = 0xd6dd
				noxflags.UnsetGamePlay(noxflags.GameplayFlag4)
			}}
			GetServer = func() Server { return bridge }
			world.Teams.OnCreateOrRemove(func() {
				if activeSettings.GameFlags != 0x96dd {
					t.Error("settings word should be updated before team creation")
				}
				events = append(events, "create")
			})

			const firstID = -0x750123ee
			names := [3][]uint16{{0xd800, 'A', 0}, {'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 0}, {'S', 't', 'o', 'p', 0}}
			var records []*privatePlayerRecord425AD0
			if tc.records {
				for i, id := range [...]int32{firstID, 0x70001, 0xfeed} {
					record := privatePlayerRecords4259C0.create(id, &names[i][0])
					record.team = previous
					records = append(records, record)
				}
			}

			status := [8]uint32{0, 0, 0x21, 1}
			affiliation := [8]int32{firstID, firstID, 'K', firstID, 0x1234, 0, 0x1234, 'K'}
			var units [8]*server.Object
			for i := range units {
				player := world.Players.NewRaw(101 + i)
				unit, freeUnit := alloc.NewHigh(server.Object{})
				update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
				defer freeUnit()
				defer freeUpdate()
				player.StatusFlags, player.PrivateTeamID = status[i], uint32(affiliation[i])
				unit.ObjClass, unit.NetCode = object.ClassPlayer, uint32(101+i)
				update.Player = player
				player.PlayerUnit, unit.UpdateData = unit, unsafe.Pointer(update)
				units[i] = unit
			}
			units[6].TeamVal.ID = 9
			world.NetSendPacketXxx = func(recipient int, buf []byte, _ *server.Object, _, _ int) int {
				if !slices.Equal(buf, []byte{54}) || units[recipient].TeamVal.ID == 0 {
					t.Error("attachment should update membership before notifying the player")
				}
				events = append(events, fmt.Sprintf("attach:%d", units[recipient].NetCode))
				return 1
			}
			EnterObserverMode_4E6860 = func(player *server.Player, a2, a3 int) int {
				if a2 != 0 || a3 != 0 || noxflags.HasGamePlay(noxflags.GameplayFlag4) {
					t.Error("observer arguments or gameplay flag order")
				}
				events = append(events, fmt.Sprintf("observer:%d", player.NetCodeVal))
				return 0
			}

			rt := teamEntriesDefaults417CF0
			rt.AddRosterTeam = func(team *server.Team) {
				index := int(team.ID()) - 1
				record := records[index]
				var want [22]uint16
				copy(want[:], names[index])
				want[21] = 0xc120
				raw := unsafe.Slice((*uint16)(team.C()), len(want))
				if record.team != team.C() || uint32(team.PrivateTeamID()) != uint32(record.id) || !slices.Equal(raw, want[:]) {
					t.Errorf("descriptor team %d has wrong record, ID or UTF-16 units", team.ID())
				}
				events = append(events, fmt.Sprintf("descriptor:%d", team.ID()))
				if tc.name == "live-limit" {
					settings.PrivateTeamLimit = 2
				}
			}
			rt.Send = func(unsafe.Pointer, int) {}
			defer pushTeamEntriesRuntime417CF0(&rt)()

			if result := cfixture.PrivateTeamSetupCall418840(); result != 4 {
				t.Errorf("C return = %d, want 4", result)
			}
			if got := fmt.Sprint(events); got != tc.events {
				t.Errorf("callback order = %s, want %s", got, tc.events)
			}
			if activeSettings.GameFlags != 0x96dd || noxflags.GetGamePlay() != 5 {
				t.Errorf("final settings = %#x, gameplay = %#x", activeSettings.GameFlags, noxflags.GetGamePlay())
			}
			for i, slot := range tc.recordTeams {
				var want unsafe.Pointer
				switch {
				case slot == -1:
					want = previous
				case slot > 0:
					want = world.Teams.Arr[slot].C()
				}
				if records[i].team != want {
					t.Errorf("record %d team = %p, want %p", i, records[i].team, want)
				}
			}
			for i, want := range tc.playerTeams {
				if got := units[i].TeamVal.ID; got != want {
					t.Errorf("player %d team = %d, want %d", units[i].NetCode, got, want)
				}
			}
		})
	}
}
