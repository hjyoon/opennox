package opennox

import (
	"fmt"
	"os"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestDetachedMapScriptsUseTheLoadedMap(t *testing.T) {
	previousData, previousFlags := datapath.Data(), noxflags.GetGame()
	previousServer, previousName := noxServer, legacy.CurrentMapFilename_409B30()
	previousDirty := legacy.ServerSettingsDirty_40A680()
	origin := memmap.PtrT[[2]uint32](0x5D4594, 0x689020-0x5D4594)
	previousOrigin := *origin
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxServer = previousServer
		legacy.SetCurrentMapFilename_409D70(previousName)
		if previousDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		*origin = previousOrigin
	})
	datapath.SetData(t.TempDir())
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	noxServer = NewServer(nil, nil, strman.New())
	owner := NewServer(nil, nil, strman.New())
	t.Cleanup(noxServer.Close)
	t.Cleanup(owner.Close)
	t.Cleanup(noxServer.VMsShutdown)
	t.Cleanup(owner.VMsShutdown)
	for _, name := range []string{"scriptactive", "scriptother", "scriptnext"} {
		writeCatalogTestMap(t, name, &maps.MapInfo{Format: 3})
		program := fmt.Sprintf(`loadedFrom = %q
events = 0
function OnMapInitialize() events = events + 1 end
function OnMapEntry() events = events + 1 end`, name)
		if err := os.WriteFile(datapath.Maps(name, name+".lua"), []byte(program), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	legacy.SetCurrentMapFilename_409D70("scriptactive.map")
	noxServer.vmsMaybeInitMap()
	if err := owner.loadServerMapFile_4CF5F0(datapath.Maps("scriptother", "scriptother.map"), false); err != nil {
		t.Fatal(err)
	}
	checkScript := func(world *Server, name string, events int) {
		t.Helper()
		if world.VMs.Curmap != name+".map" {
			t.Errorf("loaded script map = %q, want %q", world.VMs.Curmap, name+".map")
		}
		vm := world.VMs.VMByName["lua"]
		if vm == nil {
			t.Fatal("map script did not start")
		}
		assertion := fmt.Sprintf("assert(loadedFrom == %q and events == %d)", name, events)
		if _, err := vm.Exec(assertion); err != nil {
			t.Errorf("Lua map script for %s: %v", name, err)
		}
	}
	checkScript(noxServer, "scriptactive", 0)
	checkScript(owner, "scriptother", 0)
	legacy.SetCurrentMapFilename_409D70("scriptnext.map")
	noxServer.scriptOnEventAfterLegacy(script.EventMapInitialize)
	owner.scriptOnEventAfterLegacy(script.EventMapInitialize)
	owner.scriptOnEventAfterLegacy(script.EventMapEntry)
	checkScript(noxServer, "scriptnext", 1)
	checkScript(owner, "scriptother", 2)
}
