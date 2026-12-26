package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSelectNextRoundMap4D2776UsesOriginalMapEntries(t *testing.T) {
	const mode = noxflags.GameModeArena
	oldPath, oldMap := datapath.Data(), legacy.CurrentMapFilename_409B30()
	oldMapInfo := *legacy.CurrentMapMetadata_974880()
	oldEnabled, oldDirty := legacy.MapCycleEnabled_4D0D70(), legacy.ServerSettingsDirty_40A680()
	oldGameFlags := noxflags.GetGame()
	settings := gameSettingsRecord_416590(0)
	oldNewGame := settings.NewGame
	settings.NewGame = 0
	t.Cleanup(func() {
		datapath.SetData(oldPath)
		legacy.SetCurrentMapFilename_409D70(oldMap)
		*legacy.CurrentMapMetadata_974880() = oldMapInfo
		settings.NewGame = oldNewGame
		legacy.ClearMapCycle_4D0DA0()
		legacy.SetMapCycleEnabled_4D0D90(oldEnabled)
		if oldDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
	})
	noxflags.ResetGame()
	noxflags.SetGame(mode)
	dir := t.TempDir()
	datapath.SetData(dir)
	writeCatalogTestMap(t, "inferno", &maps.MapInfo{Format: 2, Flags: uint32(mapModeArena)})
	cyclePath := filepath.Join(dir, "mapcycle.txt")
	var srv Server
	for _, test := range []struct {
		name, current, file, want string
		wantIndex                 int
	}{
		{"ASCII duplicate", "BLUDEATH.MAP", "bludeath.map\ninferno.map", "inferno.map", 0},
		{"distinct bytes", "É.map", "é.map\ninferno.map", "é.map", 1},
		{"blank first entry", "old.map", "\r\ninferno.map", "", 1},
		{"blank current map and entry", "", "\ninferno.map", "inferno.map", 0},
		{"empty rotation", "old.map", "[DEATHMATCH]\n\n", "old.map", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(cyclePath, []byte(test.file), 0o600); err != nil {
				t.Fatal(err)
			}
			legacy.SetCurrentMapFilename_409D70(test.current)
			legacy.SetMapCycleIndex_4D0DC0(uint32(mode), 0)
			legacy.SetMapCycleEnabled_4D0D90(1)
			srv.selectNextRoundMap_4D2776()
			got, index := legacy.CurrentMapFilename_409B30(), legacy.MapCycleIndex_4D0DE0(uint32(mode))
			if got != test.want || index != test.wantIndex {
				t.Fatalf("map %q, next index %d, want %q at index %d", got, index, test.want, test.wantIndex)
			}
		})
	}
}

func TestNextRoundMapUsesTheWorldsRotation(t *testing.T) {
	consoleCommandTestFlags(t)
	oldPath, oldServer := datapath.Data(), noxServer
	oldMap, oldMetadata := legacy.CurrentMapFilename_409B30(), *legacy.CurrentMapMetadata_974880()
	oldDirty := legacy.ServerSettingsDirty_40A680()
	t.Cleanup(func() {
		datapath.SetData(oldPath)
		noxServer = oldServer
		legacy.SetCurrentMapFilename_409D70(oldMap)
		*legacy.CurrentMapMetadata_974880() = oldMetadata
		legacy.ClearMapCycle_4D0DA0()
		if oldDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
	})

	dir := t.TempDir()
	datapath.SetData(dir)
	for name, flags := range map[string]mapModeFlags{"inferno": mapModeArena, "capflag": mapModeCTF, "blueflag": mapModeCTF} {
		writeCatalogTestMap(t, name, &maps.MapInfo{Format: 3, Flags: uint32(flags)})
	}
	file := filepath.Join(dir, "mapcycle.txt")
	if err := os.WriteFile(file, []byte("[DEATHMATCH]\ninferno.map\n[CAPTURE THE FLAG]\ncapflag.map\nblueflag.map\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	active, owner := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
	owner.GameFlags.Flags_5D53A4 = noxflags.GameModeCTF
	active.setCurrentMapFilename_409D70("active.map")
	owner.setCurrentMapFilename_409D70("owner.map")
	legacy.ClearMapCycle_4D0DA0()
	legacy.SetMapCycleIndex_4D0DC0(uint32(noxflags.GameModeCTF), 19)
	legacy.SetMapCycleEnabledInWorld_4D0D90(active.Server, 0)
	legacy.SetMapCycleEnabledInWorld_4D0D90(owner.Server, 1)
	activeSettings := legacy.GameSettingsRecordInWorld_416590(active.Server, server.GameSettingsLiveRecordIndex)
	activeSettings.NewGame = 0xff
	activeMetadata := *legacy.CurrentMapMetadata_974880()
	for _, want := range []string{"capflag.map", "blueflag.map", "capflag.map"} {
		owner.selectNextRoundMap_4D2776()
		if got := owner.selectedMapFilename_409B30(); got != want {
			t.Fatalf("owner selected %q, want %q", got, want)
		}
	}
	if activeSettings.NewGame != 0xff || active.selectedMapFilename_409B30() != "active.map" || *legacy.CurrentMapMetadata_974880() != activeMetadata {
		t.Fatal("owner's rotation changed the active world's map state")
	}
	if got := legacy.MapCycleIndex_4D0DE0(uint32(noxflags.GameModeCTF)); got != 19 {
		t.Fatalf("active CTF index = %d after the owner's CTF selections, want 19", got)
	}
	if owner.Map.Metadata.ModeFlags() != uint32(mapModeCTF) {
		t.Fatal("candidate metadata was not read into the selecting world")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	legacy.SetMapCycleEnabledInWorld_4D0D90(active.Server, 1)
	owner.selectNextRoundMap_4D2776()
	if legacy.MapCycleEnabledInWorld_4D0D70(owner.Server) != 0 || legacy.MapCycleEnabledInWorld_4D0D70(active.Server) != 1 {
		t.Fatal("a missing cycle file did not disable only the selecting world's rotation")
	}
}

func TestRoundMapReservationUsesTheWorldsLiveRecord(t *testing.T) {
	consoleCommandTestFlags(t)
	oldServer := noxServer
	t.Cleanup(func() { noxServer = oldServer })
	active, owner := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.GameFlags.Flags_5D53A4 = noxflags.GameModeCoopTeam
	owner.GameFlags.Flags_5D53A4 = noxflags.GameModeCTF
	activeSettings := legacy.GameSettingsRecordInWorld_416590(active.Server, server.GameSettingsLiveRecordIndex)
	ownerSettings := legacy.GameSettingsRecordInWorld_416590(owner.Server, server.GameSettingsLiveRecordIndex)
	optionDraft := legacy.GameSettingsRecordInWorld_416590(owner.Server, server.GameSettingsOptionsRecordIndex)
	*owner.GameSettingsIndexWord_62F17C() = server.GameSettingsOptionsRecordIndex
	activeSettings.NewGame, ownerSettings.NewGame, optionDraft.NewGame = 2, 0xff, 7
	owner.Map.PendingRoundStem_5D5310 = "capflag"
	owner.selectNextRoundMap_4D2776()
	if got := owner.selectedMapFilename_409B30(); got != "capflag.map" || ownerSettings.NewGame != 0 {
		t.Fatalf("map = %q, live request = %d, want capflag.map and a consumed request", got, ownerSettings.NewGame)
	}
	if activeSettings.NewGame != 2 || optionDraft.NewGame != 7 || owner.Map.PendingRoundStem_5D5310 != "capflag" {
		t.Fatal("round selection must clear only the live record's request byte")
	}

	owner.GameFlags.Flags_5D53A4 |= noxflags.GameModeCoopTeam
	ownerSettings.NewGame = 0xff
	owner.Map.PendingRoundStem_5D5310 = "blueflag"
	owner.selectNextRoundMap_4D2776()
	if got := owner.selectedMapFilename_409B30(); got != "capflag.map" || ownerSettings.NewGame != 0xff {
		t.Fatalf("coop map = %q, request = %#x, want capflag.map and a pending request", got, ownerSettings.NewGame)
	}

	owner.GameFlags.Flags_5D53A4 &^= noxflags.GameModeCoopTeam
	owner.Map.PendingRoundStem_5D5310 = ""
	owner.selectNextRoundMap_4D2776()
	if got := owner.selectedMapFilename_409B30(); got != ".map" || ownerSettings.NewGame != 0 {
		t.Fatalf("empty stem selected %q, live request = %d", got, ownerSettings.NewGame)
	}
}
