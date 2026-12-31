package opennox

import (
	"bytes"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type observerWorldReport struct {
	recipient int
	data      string
}

func newObserverTestWorld(t *testing.T) *Server {
	t.Helper()
	world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
	world.ExtServer = world
	t.Cleanup(world.Types.Free)
	t.Cleanup(world.Server.Close)
	world.SetTickRate(30)
	if !world.Objs.Init(3) {
		t.Fatal("initialize match objects")
	}
	world.NetList.Init()
	t.Cleanup(world.NetList.Free)
	return world
}

func addObserverTestPlayer(t *testing.T, world *Server, index ntype.PlayerInd) *server.Player {
	t.Helper()
	p := world.Players.ResetInd(index)
	update := server.PlayerUpdateData{Player: p}
	unit := world.Objs.NewObject(&server.ObjectType{
		Update: legacy.Get_nox_xxx_updatePlayer_4F8100(), UpdateData: unsafe.Pointer(&update), UpdateDataSize: unsafe.Sizeof(update),
	})
	if unit == nil {
		t.Fatal("allocate player unit")
	}
	unit.ObjClass = object.ClassPlayer
	unit.NetCode = 0x1200 | uint32(index)
	p.PlayerUnit, p.NetCodeVal = unit, unit.NetCode
	p.Score, p.DeathCount = 100, 20
	return p
}

func TestObserverEntryUsesItsMatch_4E6860(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousPlatform := noxServer, platform.Get()
	t.Cleanup(func() {
		noxServer = previousServer
		platform.Set(previousPlatform)
	})
	platform.Set(&frameLimitTestClock{Platform: previousPlatform, now: 110 * time.Second})
	for _, tc := range []struct {
		name             string
		activeMode, mode noxflags.GameFlag
		enterThroughABI  bool
		wantReset        bool
	}{
		{"Arena loses its last opponent", noxflags.GameModeQuest, noxflags.GameModeArena, false, true},
		{"Quest keeps its round", noxflags.GameModeArena, noxflags.GameModeQuest, false, false},
		{"legacy observer entry resolves the player world", noxflags.GameModeArena, noxflags.GameModeQuest, true, false},
		{"FlagBall observer follows the match ball", noxflags.GameModeArena, noxflags.GameModeFlagBall, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, match := newObserverTestWorld(t), newObserverTestWorld(t)
			noxServer = active
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.activeMode
			match.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.mode | noxflags.GameSuddenDeath
			match.GameFlags.CountdownOverride_5D539C = true
			active.MatchTimer.Enabled_588234, match.MatchTimer.Enabled_588234 = 1, 1
			match.MatchTimer.SetDeadlineMillis(114000)
			match.SetFrame(0x89abcdef)
			for _, world := range []*Server{active, match} {
				world.Teams.GetOrCreate(2).Score = 31
			}
			if _, err := match.NetStr.Listen(&netstr.Options{Max: 4}); err != nil {
				t.Fatal(err)
			}
			const slot, peerSlot ntype.PlayerInd = 3, 5
			outside := addObserverTestPlayer(t, active, slot)
			if tc.wantReset {
				addObserverTestPlayer(t, active, peerSlot)
			}
			observer := addObserverTestPlayer(t, match, slot)
			peer := addObserverTestPlayer(t, match, peerSlot)
			var wantCameraTarget *server.Object
			if tc.mode == noxflags.GameModeFlagBall {
				match.FreeObjectTypes()
				if err := match.Types.ReadObjectType(&things.Thing{Name: "GameBall"}); err != nil {
					t.Fatal(err)
				}
				wantCameraTarget = match.NewObjectByTypeID("GameBall")
				if wantCameraTarget == nil {
					t.Fatal("allocate the match's GameBall")
				}
				match.Objs.SetObjects(wantCameraTarget)
			}
			observerUnit := observer.PlayerUnit
			observer.StatusFlags = server.PlayerStatusObservingCreature | server.PlayerStatusRoundEntryRestricted
			observer.CameraFollowTarget = &server.Object{}
			observerUnit.WorldPosition = types.Pointf{X: -2.25, Y: 10}
			update := observerUnit.UpdateDataPlayer()
			update.ActiveGlyphCount = 0x11223344
			active.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				t.Errorf("observer entry sent a packet to the active match: %d %x", recipient, packet)
				return 1
			}
			var packets []observerWorldReport
			match.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				packets = append(packets, observerWorldReport{recipient, string(packet)})
				return 1
			}
			if tc.enterThroughABI {
				if legacy.EnterObserverMode_4E6860(observer, 1, 0) != 1 {
					t.Fatal("legacy entry rejected the observer")
				}
			} else if !match.PlayerGoObserver(observer, true, false) {
				t.Fatal("match rejected the observer")
			}
			if outside.StatusFlags != 0 || outside.Score != 100 || active.MatchTimer.Enabled_588234 != 1 || active.Teams.ByID(2).Score != 31 {
				t.Error("observer entry changed the active match")
			}
			if observer.CameraFollowTarget != wantCameraTarget {
				t.Errorf("observer camera followed %p, want %p", observer.CameraFollowTarget, wantCameraTarget)
			}
			if observer.ViewCenterPos != observerUnit.WorldPosition ||
				!observerUnit.ObjFlags.Has(object.FlagNoCollide) || observerUnit.BuffsPower[server.ENCHANT_INVISIBLE] != 5 ||
				observerUnit.Update != legacy.Get_nox_xxx_updatePlayerObserver_4E62F0() || update.ActiveGlyphCount != 0x11223300 ||
				update.CampStationaryFrame != match.Frame() {
				t.Error("observer unit did not finish the transition in its match")
			}
			wantReports := []observerWorldReport{{255, "\x6a\x03\x12\x00\x00\x00\x00"}, {255, "\x6a\x03\x12\x01\x00\x00\x00"}}
			if tc.wantReset {
				wantReports = append(wantReports,
					observerWorldReport{159, "\xd3\x00\x00\x00\x00\xa0\x0f\x00\x00\xef\xcd\xab\x89"},
					observerWorldReport{255, "\x4e\x03\x12\x00\x00\x00\x00\x00\x00\x00\x00"},
					observerWorldReport{255, "\x4e\x05\x12\x00\x00\x00\x00\x00\x00\x00\x00"},
					observerWorldReport{159, "\xc4\x09"})
				if observer.StatusFlags != server.PlayerStatusObserver || match.MatchTimer.Enabled_588234 != 0 ||
					observer.Score != 0 || peer.Score != 0 || peer.DeathCount != 0 || match.Teams.ByID(2).Score != 0 ||
					match.Elimination.StartFrame_5D5354 != match.Frame() || match.GameFlags.CountdownOverride_5D539C {
					t.Error("the observer's match did not reset its timer, scores and sudden death")
				}
			} else if observer.StatusFlags != server.PlayerStatusObserver|server.PlayerStatusRoundEntryRestricted ||
				match.MatchTimer.Enabled_588234 != 1 || observer.Score != 100 || peer.Score != 100 || match.Teams.ByID(2).Score != 31 {
				t.Error("entering a Quest observer changed the round state")
			}
			if !slices.Equal(packets, wantReports) {
				t.Errorf("reliable packets = %+x, want %+x", packets, wantReports)
			}
			wantPrompt := []byte{byte(netmsg.MSG_INFORM), 12, 1, 0, 0, 0}
			if got := match.NetList.CopyPacketsA(slot, netlist.Kind1); !bytes.Equal(got, wantPrompt) {
				t.Errorf("observe prompt = %x, want %x", got, wantPrompt)
			}
			if got := active.NetList.CopyPacketsA(slot, netlist.Kind1); len(got) != 0 {
				t.Errorf("observer entry queued an inform packet for the active player: %x", got)
			}
		})
	}
}

func TestObserverExitUsesItsMatch_4E6AA0(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousPlatform := noxServer, platform.Get()
	t.Cleanup(func() {
		noxServer = previousServer
		platform.Set(previousPlatform)
	})
	platform.Set(&frameLimitTestClock{Platform: previousPlatform, now: 110 * time.Second})
	for _, tc := range []struct {
		name string
		mode noxflags.GameFlag
	}{
		{"Arena restarts its timer", noxflags.GameModeArena},
		{"King of the Realm resumes after the team disappears", noxflags.GameModeKOTR},
		{"Quest legacy entry reports its players' enchantments", noxflags.GameModeQuest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, match := newObserverTestWorld(t), newObserverTestWorld(t)
			noxServer = active
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
			match.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.mode
			active.MatchTimer.Enabled_588234, match.MatchTimer.Enabled_588234 = 0, 0
			active.MatchTimer.SetDeadlineMillis(41000)
			match.MatchTimer.SetDeadlineMillis(114000)
			match.SetFrame(0x89abcdef)
			*legacy.GameModeTimeLimitCellInWorld_5D5340(active.Server, int16(noxflags.GameModeArena)) = 4
			const slot, peerSlot ntype.PlayerInd = 3, 5
			addObserverTestPlayer(t, active, slot)
			addObserverTestPlayer(t, active, peerSlot)
			observer := addObserverTestPlayer(t, match, slot)
			observer.StatusFlags = server.PlayerStatusObserver | server.PlayerStatusEliminated | server.PlayerStatusRoundEntryRestricted | 0x402
			observer.QuestParticipation = 1
			unit := observer.PlayerUnit
			unit.Buffs = 0x1f
			unit.ObjFlags |= object.FlagNoCollide
			unit.SetUpdate(legacy.Get_nox_xxx_updatePlayerObserver_4E62F0())
			peer := addObserverTestPlayer(t, match, peerSlot)
			peer.QuestParticipation, peer.PlayerUnit.Buffs = 1, 0x20
			excluded := addObserverTestPlayer(t, match, 7)
			excluded.QuestParticipation, excluded.PlayerUnit.Buffs = 2, 0x21
			active.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				t.Errorf("observer exit sent a packet to the active match: %d %x", recipient, packet)
				return 1
			}
			var packets []observerWorldReport
			match.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				packets = append(packets, observerWorldReport{recipient, string(packet)})
				return 1
			}
			want := []observerWorldReport{{255, "\x6a\x03\x12\x02\x04\x00\x00"}}
			if tc.mode == noxflags.GameModeKOTR {
				match.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
				unit.TeamVal.ID = 2
				if match.Teams.ByID(unit.TeamVal.ID) != nil {
					t.Fatal("expected an absent team")
				}
				match.playerLeaveObserver_4E6AA0(observer)
				if unit.TeamVal.ID != 2 || unit.InvFirstItem != nil {
					t.Fatal("resuming without a team changed membership or awarded a crown")
				}
			} else if tc.mode == noxflags.GameModeArena {
				if _, err := match.NetStr.Listen(&netstr.Options{Max: 4}); err != nil {
					t.Fatal(err)
				}
				*legacy.GameModeTimeLimitCellInWorld_5D5340(match.Server, int16(tc.mode)) = 2
				want = slices.Insert(want, 0, observerWorldReport{159, "\xd3\x01\x00\x00\x00\xc0\xd4\x01\x00\xef\xcd\xab\x89"})
				match.playerLeaveObserver_4E6AA0(observer)
				if match.MatchTimer.Enabled_588234 != 1 || match.MatchTimer.DeadlineMillis() != 230000 {
					t.Error("the observer's match did not restart its time limit")
				}
			} else {
				match.GameFlags.Flags_5D53A4 |= noxflags.GameIndividualLadder
				observer.SetWOLLoginName("MatchObserver")
				want = append(want, observerWorldReport{3, "\x5a\x03\x12\x1e\x00\x00\x00"}, observerWorldReport{3, "\x5a\x05\x12\x20\x00\x00\x00"})
				legacy.LeaveObserverMode_4E6AA0(observer)
				if match.MatchTimer.Enabled_588234 != 0 || match.MatchTimer.DeadlineMillis() != 114000 {
					t.Error("the Quest had no time limit to restart")
				}
				if legacy.HasQuestPlayerLoginInWorld_509D80(match.Server, observer) != 1 || legacy.HasQuestPlayerLogin_509D80(observer) != 0 {
					t.Error("resuming play stored the ladder identity outside the observer's match")
				}
			}
			if active.MatchTimer.Enabled_588234 != 0 || active.MatchTimer.DeadlineMillis() != 41000 {
				t.Error("observer exit changed the active match's timer")
			}
			if observer.StatusFlags != 0x402 || unit.Buffs != 0x1e || unit.ObjFlags.Has(object.FlagNoCollide) ||
				unit.Update != legacy.Get_nox_xxx_updatePlayer_4F8100() {
				t.Error("the observer did not resume player control")
			}
			if !slices.Equal(packets, want) {
				t.Errorf("reliable packets = %+x, want %+x", packets, want)
			}
		})
	}
}

func TestObserverMapReadyWithoutUnit4DD180(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	noxServer = newObserverTestWorld(t)
	match := newObserverTestWorld(t)
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	p := match.Players.ResetInd(3)
	p.Active, p.PlayerInd, p.StatusFlags = 1, 3, server.PlayerStatusObserver
	center := types.Pointf{X: 21, Y: 35}
	p.SetViewCenter(center)
	if result := legacy.FinishPlayerMapLoadInServer_4DD180(match, 3); result != 0 {
		t.Fatalf("stat multiplier result without a unit = %d", result)
	}
	if p.ViewCenter() != center || p.StatusFlags != server.PlayerStatusObserver|server.PlayerStatusMapReady {
		t.Fatalf("observer center %v, status %#x", p.ViewCenter(), p.StatusFlags)
	}
}
