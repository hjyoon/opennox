package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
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
