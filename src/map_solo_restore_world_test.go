package opennox

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSoloRestoreSelectsMapForItsOwnServer(t *testing.T) {
	previousData, previousServer, previousGame := datapath.Data(), noxServer, noxflags.GetGame()
	previousName, previousDirty := legacy.CurrentMapFilename_409B30(), legacy.ServerSettingsDirty_40A680()
	activeRestore := legacy.SoloMapRestoreInWorld(nil)
	previousRestore := *activeRestore
	previousCRC := currentMapCRC_409B00()
	previousEngine := noxflags.GetEngine()
	previousTicks, previousFrame := nox_gameTicks_371764, nox_gameFrame_371772
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(previousGame)
		legacy.SetCurrentMapFilename_409D70(previousName)
		if previousDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
		setCurrentMapCRC_409B10(previousCRC)
		*activeRestore = previousRestore
		noxflags.ResetEngine()
		noxflags.SetEngine(previousEngine)
		nox_gameTicks_371764, nox_gameFrame_371772 = previousTicks, previousFrame
	})
	dir := t.TempDir()
	datapath.SetData(dir)
	t.Chdir(dir)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	writeCatalogTestMap(t, "OwnerMap", &maps.MapInfo{Format: 3, Flags: uint32(mapModeCTF)})
	writeCatalogTestMap(t, "ActiveSave", &maps.MapInfo{Format: 3, Flags: uint32(mapModeQuest)})
	writeCatalogTestMap(t, "OwnerSave", &maps.MapInfo{Format: 3, Flags: uint32(mapModeChat)})
	active, owner := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	t.Cleanup(active.VMsShutdown)
	t.Cleanup(owner.VMsShutdown)
	noxServer = active
	activePath := datapath.Maps("ActiveSave", "ActiveSave.map")
	active.setCurrentMapFilename_409D70("ActiveSave.map")
	active.beginSoloMapRestore()
	activeRestore.SavedMapPath_75132C = activePath
	activeRestore.CleanupMigratingCreatures_751F6C = 1
	owner.setCurrentMapFilename_409D70("OwnerMap.map")

	if err := owner.loadSelectedServerMap_4D1943(); err != nil {
		t.Fatal(err)
	}
	if got := filepath.Base(owner.Map.SourceFilename); !strings.EqualFold(got, "OwnerMap.map") {
		t.Errorf("server without a restore request loaded %q, want OwnerMap.map", got)
	}
	ownerPath := datapath.Maps("OwnerSave", "OwnerSave.map")
	ownerRestore := legacy.SoloMapRestoreInWorld(owner.Server)
	owner.beginSoloMapRestore()
	ownerRestore.SavedMapPath_75132C = ownerPath
	ownerRestore.Pending_751F44 = 2 // The file selector accepts all nonzero DWORDs.
	ownerRestore.UseSavedMap_751F48 = -1
	ownerRestore.CleanupMigratingCreatures_751F6C = 1
	if got := clientMapFilenameForLoad_43DED8(ownerRestore); got != ownerPath {
		t.Errorf("client saved map = %q, want %q", got, ownerPath)
	}
	if err := owner.loadSelectedServerMap_4D1943(); err != nil {
		t.Fatal(err)
	}
	if got := filepath.Base(owner.Map.SourceFilename); !strings.EqualFold(got, "OwnerSave.map") {
		t.Errorf("server with a restore request loaded %q, want OwnerSave.map", got)
	}
	legacy.RestoreSavedMapObjects_4DBA30(owner, ownerRestore.Pending_751F44)
	if ownerRestore.Pending_751F44 != 2 || ownerRestore.CleanupMigratingCreatures_751F6C != 1 {
		t.Fatal("a server without a host unit consumed its restore request")
	}
	owner.Players.ResetInd(server.HostPlayerIndex).PlayerUnit = new(server.Object)
	legacy.RestoreSavedMapObjects_4DBA30(owner, ownerRestore.Pending_751F44)
	if ownerRestore.Pending_751F44 != 0 || ownerRestore.CleanupMigratingCreatures_751F6C != 0 ||
		ownerRestore.UseSavedMap_751F48 != -1 || ownerRestore.SavedMapPath_75132C != ownerPath {
		t.Errorf("restoring the owner's map left the wrong state: %+v", *ownerRestore)
	}
	if got := clientMapFilenameForLoad_43DED8(activeRestore); got != activePath {
		t.Errorf("active client saved map = %q, want %q", got, activePath)
	}
	if activeRestore.Pending_751F44 != 1 || activeRestore.CleanupMigratingCreatures_751F6C != 1 {
		t.Errorf("restoring the owner's map changed the active request: %+v", *activeRestore)
	}
}
