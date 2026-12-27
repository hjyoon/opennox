package opennox

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/console"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMatchEntryEligibilityUsesItsMatch_40AA70(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	active := newObserverTestWorld(t)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
	addObserverTestPlayer(t, active, 3)

	t.Run("Quest uses its own roster and the six-player limit", func(t *testing.T) {
		match := newObserverTestWorld(t)
		match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
		observer := addObserverTestPlayer(t, match, 3)
		observer.StatusFlags = server.PlayerStatusObserver | server.PlayerStatusRoundEntryRestricted
		for i := range 5 {
			match.Players.ResetInd(ntype.PlayerInd(10 + i))
		}
		if got := legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, observer); got != 1 {
			t.Errorf("Quest with five participants = %d, want allowed", got)
		}
		match.Players.ResetInd(15)
		if got := legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, observer); got != 0 {
			t.Errorf("Quest with six participants = %d, want blocked", got)
		}
	})

	t.Run("private Chat uses the selected settings and its own registered teams", func(t *testing.T) {
		match := newObserverTestWorld(t)
		match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeChat
		legacy.ActiveGameSettingsRecordInWorld_4165B0(match.Server).GameFlags = 0x8000
		observer := addObserverTestPlayer(t, match, 3)
		observer.StatusFlags = server.PlayerStatusObserver
		const affiliation = 0x80000003
		observer.PrivateTeamID = affiliation
		active.Teams.Create(2).SetPrivateTeamID(affiliation)
		if got := legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, observer); got != 0 {
			t.Errorf("unregistered in current match at its limit = %d, want blocked", got)
		}
		match.Teams.Create(7).SetPrivateTeamID(affiliation)
		if got := legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, observer); got != 1 {
			t.Errorf("registered in current match at its limit = %d, want allowed", got)
		}
	})

	t.Run("CTF checks the flag count after the private team limit", func(t *testing.T) {
		match := newObserverTestWorld(t)
		match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeCTF | noxflags.GameClanLadder
		match.PublishedSettings_62F0D0().PrivateTeamLimit = 255
		match.Teams.Create(2).SetPrivateTeamID(1)
		observer := addObserverTestPlayer(t, match, 3)
		observer.PrivateTeamID = 2
		for _, tc := range []struct {
			flagCount uint32
			want      int
		}{{2, 1}, {1, 0}, {0x80000000, 0}} {
			legacy.SetFlagObjectCountInWorld_417EC0(match.Server, tc.flagCount)
			if got := legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, observer); got != tc.want {
				t.Errorf("flag count %#x: eligibility = %d, want %d", tc.flagCount, got, tc.want)
			}
		}
	})

	t.Run("Elimination uses the match frame and signed deaths", func(t *testing.T) {
		match := newObserverTestWorld(t)
		match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeElimination
		start := uint32(0xffffff00)
		match.Elimination.StartFrame_5D5354 = start
		observer := addObserverTestPlayer(t, match, 3)
		observer.StatusFlags = server.PlayerStatusObserver
		observer.DeathCount = 0
		other := match.Players.ResetInd(7)
		for _, tc := range []struct {
			delta, deaths uint32
			want          int
		}{{600, 1, 1}, {601, 1, 0}, {601, 0x80000000, 1}} {
			match.SetFrame(start + tc.delta)
			other.DeathCount = tc.deaths
			got := legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, observer)
			round := legacy.CheckRoundEntryEligibilityInWorld_40AA70(match.Server)
			if got != tc.want || round != tc.want {
				t.Errorf("frame +%d and deaths %#x: eligibility = %d, round = %d, want %d", tc.delta, tc.deaths, got, round, tc.want)
			}
		}
	})
}

func TestMapRuleReenterUsesItsMatch_4420F0(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousExec := noxServer, legacy.ExecConsoleCmd
	activeWord := memmap.PtrUint32(0x5D4594, 0x5D5348-0x5D4594)
	previousWord := *activeWord
	*activeWord = 0
	t.Cleanup(func() {
		noxServer, legacy.ExecConsoleCmd = previousServer, previousExec
		*activeWord = previousWord
	})
	active, match := newObserverTestWorld(t), newObserverTestWorld(t)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	activePlayer := addObserverTestPlayer(t, active, 3)
	matchPlayer := addObserverTestPlayer(t, match, 3)
	activePlayer.StatusFlags = server.PlayerStatusObserver | server.PlayerStatusRoundEntryRestricted
	matchPlayer.StatusFlags = activePlayer.StatusFlags

	c, _ := consoleCommandTestConsole(t)
	executed := 0
	legacy.ExecConsoleCmd = func(ctx context.Context, text string) bool {
		executed++
		if !c.Exec(console.AsServer(ctx), text) {
			t.Fatalf("could not execute map rule %q", text)
		}
		return true
	}
	mapFile := filepath.Join(t.TempDir(), "entry.map")
	if err := os.WriteFile(filepath.Join(filepath.Dir(mapFile), "entry.rul"), []byte("[COMMON]\ncheat re-enter\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, matchPlayer) != 0 {
		t.Fatal("restricted entry is initially allowed")
	}
	match.GameFlags.Flags_5D53A4 |= noxflags.GameOnline
	legacy.LoadMapRulesInWorld_4D0550(match, mapFile)
	if legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, matchPlayer) != 0 || *activeWord != 0 {
		t.Fatal("the map rule lifted a restriction in an online match")
	}
	match.GameFlags.Flags_5D53A4 &^= noxflags.GameOnline
	legacy.LoadMapRulesInWorld_4D0550(match, mapFile)
	if executed != 2 || legacy.CheckMatchEntryEligibilityInWorld_40AA70(match.Server, matchPlayer) != 1 ||
		legacy.CheckMatchEntryEligibility_40AA70(activePlayer) != 0 || *activeWord != 0 {
		t.Errorf("offline rule did not lift only the match's restriction (executed %d times)", executed)
	}
}
