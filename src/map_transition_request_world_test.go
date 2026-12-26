package opennox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestScheduledMapLoadsInTheWorldThatRequestedIt(t *testing.T) {
	previousData, previousServer, previousGame := datapath.Data(), noxServer, noxflags.GetGame()
	previousName, previousDirty := legacy.CurrentMapFilename_409B30(), legacy.ServerSettingsDirty_40A680()
	previousItems := legacy.QuestDefaultItemFlags_4CFE00()
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(previousGame)
		legacy.SetCurrentMapFilename_409D70(previousName)
		if previousDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
		legacy.SetQuestDefaultItemFlags_4CFDF0(int(previousItems))
	})
	dir := t.TempDir()
	datapath.SetData(dir)
	t.Chdir(dir)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	writeCatalogTestMap(t, "Owner02", &maps.MapInfo{Format: 3, Flags: uint32(mapModeCTF), QuestGraphics: "Owner"})
	writeCatalogTestMap(t, "Active02", &maps.MapInfo{Format: 3, Flags: uint32(mapModeQuest), QuestGraphics: "Active"})
	active, owner := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	t.Cleanup(owner.VMsShutdown)
	noxServer = active
	active.SwitchMap("Active02.map:Entrance")
	legacy.ClearServerSettingsDirty_40A690()
	owner.SwitchMap("Owner02.map:Gate")
	if activeFlags, ownerFlags := legacy.QuestDefaultItemFlags_4CFE00(), legacy.QuestDefaultItemFlagsInWorld_4CFE00(owner.Server); activeFlags != int32(mapModeQuest) || ownerFlags != int32(mapModeCTF) {
		t.Errorf("next map item flags = %#x/%#x, want Quest/CTF", uint32(activeFlags), uint32(ownerFlags))
	}
	if got := legacy.CurrentMapFilename_409B30(); got != "Active02.map" {
		t.Errorf("reserving the owner's map changed the active filename to %q", got)
	}
	if dirty := legacy.ServerSettingsDirty_40A680(); dirty != 0 {
		t.Errorf("reserving the owner's map marked the active settings dirty (%d)", dirty)
	}
	if got := owner.getServerMap(); got != "Owner02" {
		t.Errorf("owner map = %q, want Owner02", got)
	}

	// A new active request arrives before the owner consumes its reservation.
	active.SwitchMap("Active02.map:East")
	if err := owner.loadSelectedServerMap_4D1943(); err != nil {
		t.Fatal(err)
	}
	if got := owner.Map.SourceFilename; !strings.EqualFold(got, "owner02.map") {
		t.Errorf("owner loaded %q, want owner02.map", got)
	}
	if got := owner.Map.Metadata.ModeFlags(); got != uint32(mapModeCTF) {
		t.Errorf("owner loaded mode %#x, want %#x", got, uint32(mapModeCTF))
	}
	if got := owner.VMs.Curmap; !strings.EqualFold(got, "owner02.map") {
		t.Errorf("owner script map = %q, want owner02.map", got)
	}
	if owner.mapEntryWaypointName_74E68C != "Gate" || active.mapEntryWaypointName_74E68C != "East" {
		t.Fatal("map reservations no longer have their original waypoints")
	}
}

func TestOnlineMapLoadsUseTheOwnersRulesAndOpponents(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousData, previousServer, previousTicks := datapath.Data(), noxServer, legacy.PlatformTicks
	dir := t.TempDir()
	datapath.SetData(dir)
	t.Chdir(dir)
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxServer, legacy.PlatformTicks = previousServer, previousTicks
	})
	const ticks = uint64(0x100005000)
	legacy.PlatformTicks = func() uint64 { return ticks }

	for _, mapName := range []string{"prvown", "prvact", "mapnext"} {
		writeCatalogTestMap(t, mapName, &maps.MapInfo{Format: 3, Flags: uint32(mapModeElimination)})
	}
	active, owner := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	t.Cleanup(owner.VMsShutdown)
	noxServer = active
	active.GameFlags.Flags_5D53A4 = noxflags.GameOnline | noxflags.GameModeChat | noxflags.GameMapEditor
	active.MatchTimer.Enabled_588234 = 0x12345678
	active.MatchTimer.SetDeadlineMillis(0x98765432)
	owner.GameFlags.Flags_5D53A4 = noxflags.GameOnline | noxflags.GameModeElimination
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	*active.GameSettingsIndexWord_62F17C() = 1
	activeRules := legacy.GameSettingsRecordInWorld_416590(active.Server, 1)
	activeRules.SetMapName("prvact")
	activeRules.GameFlags = uint16(noxflags.GameModeArena)
	*owner.GameSettingsIndexWord_62F17C() = 2
	ownerRules := legacy.GameSettingsRecordInWorld_416590(owner.Server, 2)
	ownerRules.SetMapName("prvown")
	ownerRules.GameFlags = uint16(noxflags.GameModeElimination)
	live := legacy.GameSettingsRecordInWorld_416590(owner.Server, server.GameSettingsLiveRecordIndex)
	live.SetMapName("mapnext")

	for _, index := range []ntype.PlayerInd{0, 1} {
		player := owner.Players.ResetInd(index)
		player.Active = 1
		player.PlayerUnit = &server.Object{}
	}
	owner.SetGameModeTimeLimitMinutes_40A040(int(noxflags.GameModeElimination), 2)
	owner.SwitchMap("mapnext.map")
	if err := owner.loadSelectedServerMap_4D1943(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "maps", "prvown", "user.rul")); err != nil {
		t.Errorf("previous rules of the loading world were not saved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "maps", "prvact", "user.rul")); !os.IsNotExist(err) {
		t.Errorf("active map's rules were touched: %v", err)
	}
	if owner.MatchTimer.Enabled_588234 != 1 || owner.MatchTimer.DeadlineMillis() != ticks+120_000 ||
		active.MatchTimer.Enabled_588234 != 0x12345678 || active.MatchTimer.DeadlineMillis() != 0x98765432 {
		t.Errorf("match timers after load = owner %d/%d, active %#x/%#x",
			owner.MatchTimer.Enabled_588234, owner.MatchTimer.DeadlineMillis(), active.MatchTimer.Enabled_588234, active.MatchTimer.DeadlineMillis())
	}
	if got := legacy.GameModeScoreLimitInWorld_40A020(owner.Server, uint16(noxflags.GameModeElimination)); got != 15 {
		t.Errorf("Elimination's default score limit = %d, want 15", got)
	}
	if live.AllowedArmorMask != 0xffffffff ||
		legacy.GameSettingsRecordInWorld_416590(active.Server, server.GameSettingsLiveRecordIndex).AllowedArmorMask != 0 {
		t.Error("map defaults were not loaded into the requesting world's live settings")
	}
}
