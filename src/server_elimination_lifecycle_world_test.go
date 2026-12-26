package opennox

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestEliminationResetAndGraceUseTheMatch(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousData := noxServer, datapath.Data()
	t.Cleanup(func() {
		noxServer = previousServer
		datapath.SetData(previousData)
	})
	dataDir := t.TempDir()
	data := "SuddenDeathPlayerThreshold: 3\nSuddenDeathLifeTime: 45\nSuddenDeathCountdown: 5\n"
	if err := os.WriteFile(filepath.Join(dataDir, "gamedata.yml"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	datapath.SetData(dataDir)
	previousRecovery := legacy.QuestObserverRecoveryAfterFrame()
	t.Cleanup(func() { legacy.SetQuestObserverRecoveryFrame_4D7140(previousRecovery) })
	for _, addr := range []uintptr{0x5D5354, 0x5D5364, 0x5D5328, 0x5D4B04} {
		cell := memmap.PtrUint32(0x5D4594, addr-0x5D4594)
		previous := *cell
		t.Cleanup(func() { *cell = previous })
	}
	activeStart := memmap.PtrUint32(0x5D4594, 0x5D5354-0x5D4594)
	activeReported := memmap.PtrUint32(0x5D4594, 0x5D5364-0x5D4594)
	activeThreshold := memmap.PtrUint32(0x5D4594, 0x5D5328-0x5D4594)
	*activeStart, *activeReported, *activeThreshold = 100, 1, 1
	newWorld := func() *Server {
		match := &Server{Server: server.New(nil, nil, nil)}
		t.Cleanup(match.Server.Close)
		match.SetTickRate(30)
		if err := match.Balance.Read(); err != nil {
			t.Fatal(err)
		}
		return match
	}
	active, match := newWorld(), newWorld()
	noxServer = active
	active.SetFrame(100)
	const matchStart = ^uint32(0) - 10
	match.SetFrame(matchStart)
	const flags = noxflags.GameModeElimination | noxflags.GameSuddenDeath
	active.GameFlags.Flags_5D53A4, active.GameFlags.CountdownOverride_5D539C = flags, true
	match.GameFlags.Flags_5D53A4, match.GameFlags.CountdownOverride_5D539C = flags, true
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	activeObserver := active.Players.ResetInd(3)
	activeObserver.Active, activeObserver.PlayerInd = 1, 3
	activeObserver.StatusFlags = server.PlayerStatusObserver | server.PlayerStatusRoundEntryRestricted
	observer := match.Players.ResetInd(3)
	observer.Active, observer.PlayerInd = 1, 3
	observer.StatusFlags = activeObserver.StatusFlags
	player := match.Players.ResetInd(4)
	player.Active, player.PlayerInd, player.DeathCount = 1, 4, 1

	match.finishLoadedServerMap_4D1F94()
	if match.MatchCountdownOverrideActive_40A300() || match.GameFlags.Flags_5D53A4.Has(noxflags.GameSuddenDeath) ||
		observer.StatusFlags != server.PlayerStatusObserver {
		t.Error("map load did not reset the match's sudden death and observer restrictions")
	}
	if state := match.Elimination; state.StartFrame_5D5354 != matchStart ||
		state.DeathStatusReported_5D5364 != 0 || state.PlayerThreshold_5D5328 != 3 || state.LifeTime_5D4B04 != 45 {
		t.Errorf("reset stored the wrong elimination values: %+v", state)
	}
	if *activeStart != 100 || *activeReported != 1 || *activeThreshold != 1 ||
		!active.MatchCountdownOverrideActive_40A300() || active.GameFlags.Flags_5D53A4 != flags ||
		activeObserver.StatusFlags != server.PlayerStatusObserver|server.PlayerStatusRoundEntryRestricted {
		t.Error("another match's map load reset the active match")
	}
	match.SetFrame(match.Frame() + 20*match.TickRate())
	match.updateServerMatch_4D2DA0(0)
	if observer.StatusFlags != server.PlayerStatusObserver || match.MatchCountdownOverrideActive_40A300() {
		t.Error("the grace period elapsed at equality")
	}
	match.SetFrame(match.Frame() + 1)
	match.updateServerMatch_4D2DA0(0)
	if observer.StatusFlags != server.PlayerStatusObserver|server.PlayerStatusRoundEntryRestricted ||
		!match.MatchCountdownOverrideActive_40A300() {
		t.Error("the match did not apply its Elimination rules after the grace period")
	}
	*activeReported = 0
	unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: player})}
	match.playerIncrementElimDeath4D8D40(unit)
	if player.DeathCount != 2 || match.Elimination.DeathStatusReported_5D5364 != 1 || *activeReported != 0 {
		t.Error("the first death report was not recorded for its own match")
	}
}
