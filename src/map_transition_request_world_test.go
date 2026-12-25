package opennox

import (
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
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
