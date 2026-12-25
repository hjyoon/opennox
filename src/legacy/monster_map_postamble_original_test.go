package legacy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

var (
	registerPostambleInventoryTransfer sync.Once
	postambleInventoryTransferToken    byte
)

type originalMonsterMapPostambleCase struct {
	Name               string
	Read, Editor, Solo bool
	Count, Frame       uint32
	Events             []string
	Success            bool
}

// GAME.EXE 00529A6E calls inventory transfer before the editor and solo
// restore checks. The transient inventory count survives a transfer failure.
func TestOriginalMonsterMapPostamble529A6E(t *testing.T) {
	fixture, err := os.ReadFile("testdata/monster_map_postamble_529a6e_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalMonsterMapPostambleCase
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 20 {
		t.Fatalf("original postamble fixture contains %d cases, want 20", len(cases))
	}
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) { runOriginalMonsterMapPostamble(t, row) })
	}
}

func runOriginalMonsterMapPostamble(t *testing.T, row originalMonsterMapPostambleCase) {
	t.Helper()
	const (
		itemName = "TestPostambleInventoryItem"
		xferName = "TestPostambleInventoryTransfer"
	)
	registerPostambleInventoryTransfer.Do(func() {
		server.RegisterObjectXferGo(xferName, unsafe.Pointer(&postambleInventoryTransferToken), func(*server.Object, unsafe.Pointer) int32 { return 1 })
	})
	owner, update := newMonsterActionDataTestObject(t)
	world := owner.Server()
	if err := world.Types.ReadObjectType(&things.Thing{Name: itemName, OnXfer: &things.ProcFunc{Name: xferName}}); err != nil {
		t.Fatal(err)
	}
	owner.StateFrame = row.Count
	initialHealth := server.HealthData{Cur: 34, Max: 35, Baseline: 36}
	health := initialHealth
	owner.HealthData = &health

	oldGame, oldLookup, oldSolo := noxflags.GetGame(), MapObjectTypeIndexForCode_42C2B0, RestoreSoloMapPending_4DB240
	oldDefinitions := loadedMonsterDefinitions_81B180
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		MapObjectTypeIndexForCode_42C2B0, RestoreSoloMapPending_4DB240 = oldLookup, oldSolo
		loadedMonsterDefinitions_81B180 = oldDefinitions
	})
	noxflags.ResetGame()
	if row.Editor {
		noxflags.SetGame(noxflags.GameMapEditor)
	}
	loadedMonsterDefinitions_81B180 = newMonsterDefinitionStore(nil)
	loadedMonsterDefinitions_81B180.head = &server.MonsterDef{ThingTypeIndex: uint32(owner.TypeInd), BaseHealth: 123}

	var visited []string
	MapObjectTypeIndexForCode_42C2B0 = func(code uint16) int {
		visited = append(visited, "inventory")
		if owner.StateFrame != row.Count || health != initialHealth {
			t.Error("inventory transfer did not see the count and health from the map")
		}
		switch code {
		case 1:
			return world.Types.IndByID(itemName)
		case 2:
			return 0
		default:
			t.Fatalf("unexpected inventory type code %d", code)
			return 0
		}
	}
	RestoreSoloMapPending_4DB240 = func() bool {
		visited = append(visited, "solo")
		if (owner.InvFirstItem != nil) != (row.Count != 0) || health != initialHealth {
			t.Error("solo restore was checked outside the interval between inventory and defaults")
		}
		return row.Solo
	}

	path := filepath.Join(t.TempDir(), "monster-inventory.bin")
	mode := cryptfile.WriteOnly
	if row.Read {
		mode = cryptfile.ReadOnly
		var data []byte
		if row.Count != 0 {
			code := byte(1)
			if !row.Success {
				code = 2
			}
			data = []byte{code, 0, 0, 0, 0, 0}
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cf, err := cryptfile.OpenFile(path, mode, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	refs := &server.MonsterActionRefs{Current: 17}
	err = finishMonsterMapTransfer529A6E(cf, owner, update, int(inventoryXferTOCVersion4F3E30), refs, 87)
	if (err == nil) != row.Success {
		t.Fatalf("transfer result = %v, want success %t", err, row.Success)
	}
	if health != initialHealth {
		visited = append(visited, "defaults")
		if health != (server.HealthData{Cur: 123, Max: 123, Baseline: 123}) {
			t.Errorf("default health = %+v", health)
		}
	}
	// The Go editor flag read has no hook. Its observable effect is to skip
	// the solo query and apply defaults.
	want := slices.DeleteFunc(slices.Clone(row.Events), func(event string) bool { return event == "editor" })
	if !slices.Equal(visited, want) || owner.StateFrame != row.Frame {
		t.Errorf("events/frame = %v/%d, want %v/%d", visited, owner.StateFrame, want, row.Frame)
	}
	readOK := row.Read && row.Success
	if item := owner.InvFirstItem; readOK && row.Count != 0 {
		if item == nil || item.InvHolder != owner || int(item.TypeInd) != world.Types.IndByID(itemName) {
			t.Fatal("inventory item was not restored")
		}
	} else if item != nil {
		t.Fatal("unexpected inventory item")
	}
	if !readOK {
		refs = nil
	}
	if got := owner.TakeMonsterActionRefs(); got != refs {
		t.Errorf("pending action refs = %v, want %v", got, refs)
	}
}

func TestMonsterMapGlyphTypeBeforeVersion528DB0(t *testing.T) {
	owner, _ := newMonsterActionDataTestObject(t)
	types := &owner.Server().Types
	path := filepath.Join(t.TempDir(), "unsupported-monster-version.bin")
	if err := os.WriteFile(path, []byte{65, 0}, 0o600); err != nil {
		t.Fatal(err)
	}
	loadBadVersion := func() {
		t.Helper()
		cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer cf.Close()
		if err := xferMonsterNative528DB0(cf, owner); err == nil || !strings.Contains(err.Error(), "unsupported version 65") {
			t.Fatalf("bad version returned %v", err)
		}
	}
	loadBadVersion()
	if got := types.MonsterMapGlyphType_833B20(); got != 0 {
		t.Fatalf("missing Glyph set the map cache to %d", got)
	}
	if err := types.ReadObjectType(&things.Thing{Name: "Glyph"}); err != nil {
		t.Fatal(err)
	}
	glyph := uint32(types.GlyphID())
	if glyph == 0 || types.MonsterMapGlyphType_833B20() != 0 {
		t.Fatal("general Glyph lookup shared the map cache")
	}
	loadBadVersion()
	if got := types.MonsterMapGlyphType_833B20(); got != glyph {
		t.Errorf("map cache = %d after version rejection, want %d", got, glyph)
	}
}
