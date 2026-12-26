package opennox

import (
	"log/slog"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func coopMapFinishTestWorlds(t *testing.T) (active, other *Server, inp *input.Handler) {
	t.Helper()
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer, oldClient, oldSave := noxServer, noxClient, coopSave
	oldPending, oldDeadline := legacy.CoopLoadPending_4DCC80(), legacy.TimedPauseDeadline_611CF4()
	oldBriefing := legacy.BriefingActive_450560()
	restore := legacy.SoloMapRestoreInWorld(nil)
	oldCleanup := restore.CleanupMigratingCreatures_751F6C
	active = NewServer(nil, console.NewMultiPrinter(), strman.New())
	other = NewServer(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(other.Close)
	t.Cleanup(func() {
		noxServer, noxClient, coopSave = oldServer, oldClient, oldSave
		legacy.SetCoopLoadPending_4DCC70(oldPending)
		legacy.SetTimedPauseDeadline_611CF4(oldDeadline)
		legacy.SetBriefingActive_69F4B0(oldBriefing)
		restore.CleanupMigratingCreatures_751F6C = oldCleanup
	})
	inp = input.New(slog.Default(), &consoleEntryTestInput{}, false, 0)
	noxServer = active
	noxClient = &Client{Client: &client.Client{Inp: inp}, srv: active}
	t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))
	active.SetFrame(173)
	other.SetFrame(401)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoop)
	other.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	legacy.SetBriefingActive_69F4B0(0)
	return active, other, inp
}

func TestCoopMapCompletionOwnsAutosaveAndPause(t *testing.T) {
	for _, tc := range []struct {
		name       string
		isActive   bool
		campaign   bool
		pending    int
		wantSave   bool
		wantBusy   int
		wantPaused bool
	}{
		{name: "secondary Arena preserves active load", pending: 1, wantBusy: 1},
		{name: "secondary campaign preserves active save", campaign: true},
		{name: "active non-campaign clears load", isActive: true, pending: 1},
		{name: "active campaign schedules autosave", isActive: true, campaign: true, wantSave: true, wantPaused: true},
		{name: "active campaign restored an existing save", isActive: true, campaign: true, pending: -1, wantPaused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, other, inp := coopMapFinishTestWorlds(t)
			loading := other
			if tc.isActive {
				loading = active
			}
			loading.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
			if tc.campaign {
				loading.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeCoop
			}
			active.SetFrame(173)
			inp.Tick()
			legacy.SetCoopLoadPending_4DCC70(tc.pending)
			legacy.SetTimedPauseDeadline_611CF4(77)
			coopSave.slotName, coopSave.requested, coopSave.exit = "ManualSave", true, new(server.Object)
			coopSave.requestFrame, coopSave.delayFrames = 111, 26
			restore := legacy.SoloMapRestoreInWorld(nil)
			restore.CleanupMigratingCreatures_751F6C = 1
			wantSave := coopSave
			wantCleanup, wantDeadline := uint32(1), 77
			if tc.wantSave {
				wantSave.slotName, wantSave.exit = common.SaveAuto, nil
				wantSave.requestFrame, wantSave.delayFrames = active.Frame(), 30
				wantCleanup = 0
			}
			if tc.wantPaused {
				wantDeadline = 31
			}
			loading.finishLoadedServerMap_4D1F94()
			if coopSave != wantSave || restore.CleanupMigratingCreatures_751F6C != wantCleanup {
				t.Errorf("save state = %+v, cleanup = %d, want %+v and %d", coopSave, restore.CleanupMigratingCreatures_751F6C, wantSave, wantCleanup)
			}
			if pending, deadline, paused := legacy.CoopLoadPending_4DCC80(), legacy.TimedPauseDeadline_611CF4(), noxflags.HasGame(noxflags.GamePause); pending != tc.wantBusy || deadline != wantDeadline || paused != tc.wantPaused {
				t.Errorf("load/pause state = %d/%d/%t, want %d/%d/%t", pending, deadline, paused, tc.wantBusy, wantDeadline, tc.wantPaused)
			}
		})
	}
}

func TestCoopTimedPauseExpiresOnlyOnActiveTick(t *testing.T) {
	active, other, inp := coopMapFinishTestWorlds(t)
	coopSave.requested = false
	setTimedCoopPause_413980(2)
	inp.Tick()
	active.finishServerTick_4D2B4D()
	if noxflags.GetGame()&noxflags.GamePause == 0 || legacy.TimedPauseDeadline_611CF4() != 2 || active.Frame() != 173 {
		t.Fatal("campaign resumed before the deadline")
	}
	inp.Tick()
	other.finishServerTick_4D2B4D()
	if noxflags.GetGame()&noxflags.GamePause == 0 || legacy.TimedPauseDeadline_611CF4() != 2 || active.Frame() != 173 || other.Frame() != 402 {
		t.Error("another world's tick changed the campaign's pause")
	}
	active.finishServerTick_4D2B4D()
	if noxflags.HasGame(noxflags.GamePause) || legacy.TimedPauseDeadline_611CF4() != 0 || active.Frame() != 174 {
		t.Error("the campaign did not resume at its deadline")
	}
	setTimedCoopPause_413980(1)
	legacy.SetBriefingActive_69F4B0(1)
	inp.Tick()
	active.finishServerTick_4D2B4D()
	if !noxflags.HasGame(noxflags.GamePause) || legacy.TimedPauseDeadline_611CF4() != 0 || active.Frame() != 174 {
		t.Error("a briefing must stay paused after the timer expires")
	}
	noxflags.UnsetGame(noxflags.GamePause)
	other.GameFlags.Flags_5D53A4 |= noxflags.GamePause
	other.finishServerTick_4D2B4D()
	if other.Frame() != 402 {
		t.Error("a paused secondary world advanced its frame")
	}
}
