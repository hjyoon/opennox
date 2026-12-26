package opennox

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/cnxz"
	"github.com/opennox/opennox/v1/server"
)

func TestServerMapArchivePathForDottedDirectory(t *testing.T) {
	for _, test := range []struct {
		name         string
		withSibling  bool
		wantContents string
	}{
		{name: "original first dot path", wantContents: "legacy archive"},
		{name: "OpenNox sibling archive", withSibling: true, wantContents: "sibling archive"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.Mkdir("Episode.v2", 0755); err != nil {
				t.Fatal(err)
			}
			writeArchive := func(archivePath, contents string) {
				t.Helper()
				compressed, err := cnxz.Encode([]byte(contents))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(archivePath, compressed, 0600); err != nil {
					t.Fatal(err)
				}
			}
			writeArchive("Episode.nxz", "legacy archive")
			if test.withSibling {
				writeArchive(filepath.Join("Episode.v2", "Stage.nxz"), "sibling archive")
			}
			mapPath := serverMapPath_4CF6D4(`Episode.v2\Stage.map`)
			if err := ensureServerMapFile_4CF77C(mapPath); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(mapPath)
			if err != nil || string(got) != test.wantContents {
				t.Fatalf("extracted contents = %q, %v, want %q", got, err, test.wantContents)
			}
		})
	}
}

func TestMapModeFlagsUsePE32WidthAndFallbackOrder(t *testing.T) {
	const modeField = 0x570
	for _, test := range []struct {
		mapModes  uint32
		gameModes noxflags.GameFlag
		preferred noxflags.GameFlag
	}{
		{0x80000020, noxflags.GameModeChat | noxflags.GameModeElimination, noxflags.GameModeElimination},
		{0x00000069, noxflags.GameModeCoopTeam | noxflags.GameModeCTF | noxflags.GameModeFlagBall | noxflags.GameModeElimination, noxflags.GameModeElimination},
		{0x00000007, noxflags.GameModeCoopTeam | noxflags.GameModeQuest | noxflags.GameModeArena, noxflags.GameModeArena},
		{0x00000001, noxflags.GameModeCoopTeam, noxflags.GameModeChat},
	} {
		var metadata legacy.MapMetadataRecord
		binary.LittleEndian.PutUint32(metadata[modeField:], test.mapModes)
		if got := mapMetadataGameFlags_4CFFA0(&metadata); got != test.gameModes {
			t.Errorf("metadata flags %#08x became %#x, want %#x", test.mapModes, got, test.gameModes)
		}
		if got := mapTypeFlagsToGameFlags_4CFF50(int(test.mapModes)); got != test.gameModes {
			t.Errorf("map flags %#08x became %#x, want %#x", test.mapModes, got, test.gameModes)
		}
		if got := preferredMapGameMode_4CFC90(mapModeFlags(test.mapModes)); got != test.preferred {
			t.Errorf("preferred mode for %#08x = %#x, want %#x", test.mapModes, got, test.preferred)
		}
	}
}

func TestMapModeDispatchUsesTheSelectedWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousData := datapath.Data()
	datapath.SetData(t.TempDir())
	t.Cleanup(func() { datapath.SetData(previousData) })
	writeCatalogTestMap(t, "modes", &maps.MapInfo{Format: 3, Flags: uint32(mapModeArena | mapModeElimination)})
	writeCatalogTestMap(t, "arena", &maps.MapInfo{Format: 3, Flags: uint32(mapModeArena)})

	newWorld := func(names ...string) *Server {
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		world.FreeObjectTypes()
		t.Cleanup(world.FreeObjectTypes)
		for _, name := range names {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
		world.GameFlags.Flags_5D53A4 = noxflags.GameModeArena
		return &Server{Server: world}
	}
	active := newWorld("Crown", "Crate")
	loading := newWorld("Crate", "Crown")
	previousServer := noxServer
	noxServer = active
	t.Cleanup(func() { noxServer = previousServer })
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	previousCycle := legacy.MapCycleEnabled_4D0D70()
	legacy.SetMapCycleEnabled_4D0D90(0)
	defer legacy.SetMapCycleEnabled_4D0D90(previousCycle)

	activeRules := legacy.GameSettingsRecordInWorld_416590(active.Server, 0)
	activeRules.GameFlags = uint16(noxflags.GameModeArena)
	*loading.GameSettingsIndexWord_62F17C() = 1
	loadingRules := legacy.GameSettingsRecordInWorld_416590(loading.Server, 1)
	loadingRules.GameFlags = 0x8000 | uint16(noxflags.GameModeElimination)
	activeCrown := &server.Object{TypeInd: uint16(active.Types.IndByID("Crown"))}
	loadingCrown := &server.Object{TypeInd: uint16(loading.Types.IndByID("Crown"))}
	loadingCrate := &server.Object{TypeInd: uint16(loading.Types.IndByID("Crate")), ObjNext: loadingCrown}
	active.Objs.SetObjects(activeCrown)
	loading.Objs.SetObjects(loadingCrate)

	legacy.SelectMapFilenameInWorld_409D70(loading.Server, "modes.map")
	loading.ServerRuleWords().Dirty_5D5360 = 0
	loading.applyServerMapMode_4CF990()
	if got := loading.GameFlags.Flags_5D53A4; got != noxflags.GameModeElimination {
		t.Errorf("loaded mode = %#x, want Elimination", uint32(got))
	}
	if got := legacy.AutoRespawnRuleInWorld_40A5F0(loading.Server); got != 1 {
		t.Errorf("Elimination auto-respawn = %d, want 1", got)
	}
	if loading.Objs.PendingDeletionList != loadingCrown || loadingCrown.NextPendingDeletion != nil || active.Objs.PendingDeletionList != nil {
		t.Error("map mode transition did not queue just the loading world's crown")
	}
	if active.ServerRuleWords().Dirty_5D5360 != 0 || loading.ServerRuleWords().Dirty_5D5360 != 1 {
		t.Error("map mode transition did not mark just the loading world's settings")
	}

	legacy.SelectMapFilenameInWorld_409D70(loading.Server, "arena.map")
	loading.applyServerMapMode_4CF990()
	if got, want := loadingRules.GameFlags, 0x8000|uint16(noxflags.GameModeArena); got != want {
		t.Errorf("fallback updated rules to %#x, want %#x", got, want)
	}
	if got := loading.GameFlags.Flags_5D53A4; got != noxflags.GameModeArena {
		t.Errorf("fallback game flags = %#x, want Arena", uint32(got))
	}
	if got := active.GameFlags.Flags_5D53A4; got != noxflags.GameModeArena || activeRules.GameFlags != uint16(noxflags.GameModeArena) {
		t.Errorf("active mode or selected rules changed to %#x / %#x", uint32(got), activeRules.GameFlags)
	}

	legacy.SelectMapFilenameInWorld_409D70(loading.Server, "absent.map")
	loading.applyServerMapMode_4CF990()
	if got := legacy.MapCycleEnabled_4D0D70(); got != 0 {
		t.Errorf("missing map enabled cycling in the active world: %d", got)
	}
	if got := legacy.MapCycleEnabledInWorld_4D0D70(loading.Server); got != 1 {
		t.Errorf("missing map enabled cycling in the loading world = %d, want 1", got)
	}

	loading.GameFlags.Flags_5D53A4 |= noxflags.GameClanLadder
	loadingRules.GameFlags = uint16(noxflags.GameModeCTF)
	loading.Objs.SetObjects(&server.Object{TypeInd: loadingCrate.TypeInd, ObjClass: object.ClassFlag})
	writeCatalogTestMap(t, "ctf", &maps.MapInfo{Format: 3, Flags: uint32(mapModeCTF)})
	legacy.SelectMapFilenameInWorld_409D70(loading.Server, "ctf.map")
	loading.applyServerMapMode_4CF990()
	if got := loading.GameFlags.Flags_5D53A4 & noxflags.GameModeMask; got != noxflags.GameModeCTF {
		t.Errorf("loaded mode = %#x, want CTF", uint32(got))
	}
	if loading.Map.FlagObjectCount_654D58 != 1 || active.Map.FlagObjectCount_654D58 != 0 {
		t.Error("CTF flag count was not written to its world")
	}
}
