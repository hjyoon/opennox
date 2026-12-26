package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestGameModeLimitsFollowTheirWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	const (
		mode     = noxflags.GameModeCTF
		now      = uint64(0x100005000)
		minuteMS = 60_000
	)
	noxflags.SetGame(mode)
	first := &Server{Server: server.New(nil, nil, nil)}
	second := &Server{Server: server.New(nil, nil, nil)}
	second.GameFlags.Flags_5D53A4 = mode
	t.Cleanup(first.Server.Close)
	t.Cleanup(second.Server.Close)
	previousServer, previousClock := noxServer, legacy.PlatformTicks
	previousConnected := legacy.SwapClientConnectionWord_69B828(0)
	t.Cleanup(func() {
		noxServer, legacy.PlatformTicks = previousServer, previousClock
		legacy.SwapClientConnectionWord_69B828(previousConnected)
	})
	noxServer = first
	legacy.PlatformTicks = func() uint64 { return now }
	legacy.SetGameModeScoreLimit_409FB0(uint16(mode), 1001)
	first.SetGameModeTimeLimitMinutes_40A040(int(mode), 2)
	legacy.ClearServerSettingsDirty_40A690()
	second.SetGameModeTimeLimitMinutes_40A040(int(mode), 5)
	if got := legacy.ServerSettingsDirty_40A680(); got != 0 {
		t.Errorf("changing the second time limit marked the first world dirty: %d", got)
	}
	noxServer = second
	if got := legacy.ServerSettingsDirty_40A680(); got != 1 {
		t.Errorf("second world's changed word = %d, want 1", got)
	}
	if got := legacy.GameModeScoreLimit_40A020(uint16(mode)); got != 0 {
		t.Errorf("new world's score limit = %d, want 0", got)
	}
	legacy.SetGameModeScoreLimit_409FB0(uint16(mode), 31)
	noxServer = first
	if got := legacy.GameModeScoreLimit_40A020(uint16(mode)); got != 999 {
		t.Errorf("first world's score limit = %d, want 999", got)
	}
	if got := legacy.GameModeTimeLimitMinutes_40A180(mode); got != 2 {
		t.Errorf("first world's time limit = %d, want 2", got)
	}
	legacy.ResetMatchTimerDeadlineFromModeLimitInWorld_40A250(first.Server)
	legacy.ResetMatchTimerDeadlineFromModeLimitInWorld_40A250(second.Server)
	if got := first.MatchTimer.DeadlineMillis(); got != now+2*minuteMS {
		t.Errorf("first world's deadline = %d, want %d", got, now+2*minuteMS)
	}
	if got := second.MatchTimer.DeadlineMillis(); got != now+5*minuteMS {
		t.Errorf("second world's deadline = %d, want %d", got, now+5*minuteMS)
	}
}

func TestClearSuddenDeathClearsCountdownInTheBoundWorld(t *testing.T) {
	first, second := server.New(nil, nil, nil), server.New(nil, nil, nil)
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)
	first.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	first.GameFlags.CountdownOverride_5D539C = true
	second.GameFlags.CountdownOverride_5D539C = true
	first.ServerRuleWords().Dirty_5D5360 = 0x11223344
	restore := noxflags.BindGameFlagState(&first.GameFlags, &first.ServerRuleWords().Dirty_5D5360)
	defer restore()

	// GAME.EXE 0040A578 clears the override even if the sudden-death bit was already clear.
	noxflags.UnsetGame(noxflags.GameSuddenDeath)
	if first.GameFlags.CountdownOverride_5D539C || !second.GameFlags.CountdownOverride_5D539C {
		t.Fatal("clearing sudden death must clear only the bound world's countdown")
	}
	if got := first.ServerRuleWords().Dirty_5D5360; got != 0x11223344 {
		t.Errorf("clearing an absent bit changed pending settings to %#x", got)
	}
	if got := noxflags.GetGame(); got != noxflags.GameModeArena {
		t.Errorf("game flags changed to %#x", got)
	}
}

func TestEliminationMapEnablesAutoRespawnInItsWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameModeArena)
	active := &Server{Server: server.New(nil, nil, nil)}
	next := &Server{Server: server.New(nil, nil, nil)}
	t.Cleanup(active.Server.Close)
	t.Cleanup(next.Server.Close)
	previous := noxServer
	noxServer = active
	t.Cleanup(func() { noxServer = previous })
	settings := &server.GameSettingsRecord{GameFlags: uint16(noxflags.GameModeElimination)}
	next.applyCompetitiveMapMode_4CFAEB(settings, mapModeElimination|mapModeArena)
	if got := legacy.AutoRespawnRuleInWorld_40A5F0(next.Server); got != 1 {
		t.Errorf("Elimination world's auto-respawn rule = %d, want 1", got)
	}
	if got := legacy.AutoRespawnRuleInWorld_40A5F0(active.Server); got != 0 {
		t.Errorf("active world's auto-respawn rule = %d, want 0", got)
	}
	if got := legacy.GameFlagsInWorld_40A5B0(next.Server); got != noxflags.GameModeElimination {
		t.Errorf("Elimination world's game flags = %#x", uint32(got))
	}
	if got := noxflags.GetGame(); got != noxflags.GameModeArena {
		t.Errorf("active world's game flags changed to %#x", uint32(got))
	}
}

func TestEliminationMatchCountdown_4D2E28(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameModeElimination)
	previousGamePlay := noxflags.GetGamePlay()
	noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
	t.Cleanup(func() { noxflags.SetGamePlay(previousGamePlay) })

	s := &Server{Server: server.New(nil, nil, strMan)}
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })
	s.SetTickRate(30)

	dataDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dataDir, "gamedata.yml"), []byte("SuddenDeathCountdown: 16777217\n"), 0600); err != nil {
		t.Fatal(err)
	}
	previousData := datapath.Data()
	datapath.SetData(dataDir)
	t.Cleanup(func() { datapath.SetData(previousData) })
	if err := s.Balance.Read(); err != nil {
		t.Fatal(err)
	}

	graceStart := memmap.PtrUint32(0x5D4594, 0x5D5354-0x5D4594)
	threshold := memmap.PtrUint32(0x5D4594, 0x5D5328-0x5D4594)
	previousStart, previousThreshold := *graceStart, *threshold
	t.Cleanup(func() {
		*graceStart, *threshold = previousStart, previousThreshold
	})
	*graceStart, *threshold = 10, 3

	first, second := s.Players.ResetInd(0), s.Players.ResetInd(1)
	first.Active, second.Active = 1, 1
	for _, tc := range []struct {
		name           string
		frame          uint32
		firstDeaths    uint32
		secondDeaths   uint32
		startCountdown bool
	}{
		{"grace equality", 610, 1, 0, false},
		{"signed death count", 611, 0x80000000, 0xffffffff, false},
		{"live scan finds later positive count", 611, 0xffffffff, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.SetFrame(tc.frame)
			s.eliminationObserverRulesApplied_74E734 = true
			s.GameFlags.CountdownOverride_5D539C = false
			s.MatchTimer.SetDeadlineMillis(0)
			first.DeathCount, second.DeathCount = tc.firstDeaths, tc.secondDeaths

			before := platformTicks()
			s.updateEliminationMatch_4D2E28()
			after := platformTicks()
			deadline := s.MatchTimer.DeadlineMillis()
			if got := s.MatchCountdownOverrideActive_40A300(); got != tc.startCountdown {
				t.Fatalf("countdown started = %t, want %t", got, tc.startCountdown)
			}
			if tc.startCountdown {
				// Binary32 stores 16777216 seconds. EAX multiplication
				// then leaves 0xe8000000, or -402653184 ms.
				want := before - 402653184
				if deadline-want > after-before {
					t.Fatalf("deadline = %x, want %x plus elapsed clock ticks", deadline, want)
				}
			} else if deadline != 0 {
				t.Fatalf("deadline changed without a countdown: %d", deadline)
			}
		})
	}
}
