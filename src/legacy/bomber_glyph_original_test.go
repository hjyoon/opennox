package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

var (
	registerOriginalBomberGlyphCreate sync.Once
	originalBomberGlyphCreateToken    byte
	onOriginalBomberGlyphCreate       func(*server.Object)
)

// The fixture uses the regular object factory and inventory routine. The
// Create callback exposes writes made while the type's instance is allocated.
func registerBomberGlyphOriginalFixture(t *testing.T, world *server.Server, onCreate func(*server.Object)) {
	t.Helper()
	const callback = "TestOriginalBomberGlyphCreate"
	registerOriginalBomberGlyphCreate.Do(func() {
		server.RegisterObjectCreateGo(callback, unsafe.Pointer(&originalBomberGlyphCreateToken), func(glyph *server.Object) {
			onOriginalBomberGlyphCreate(glyph)
		})
	})
	old := onOriginalBomberGlyphCreate
	onOriginalBomberGlyphCreate = onCreate
	t.Cleanup(func() { onOriginalBomberGlyphCreate = old })
	if err := world.Types.ReadObjectType(&things.Thing{
		Name: "Glyph", OnInit: &things.ProcFunc{Name: "GlyphInit"}, OnCreate: &things.ProcFunc{Name: callback},
	}); err != nil {
		t.Fatal(err)
	}
}

type originalBomberGlyphCase struct {
	Name                       string
	Spawn, HaveGlyph, Allocate bool
	ChangeCreate, ChangeUpdate bool
	Spells                     [3]uint32
	Trace                      []string
	Fields                     [9]uint32
}

// 00529AE3 copies a prefix whose length was counted before allocation.
// 0050E093 copies every spell slot. Both paths store the count as a byte.
func TestOriginalBomberGlyphInitialization(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_BOMBER_GLYPH")
	if path == "" {
		path = "testdata/bomber_glyph_original_529ae3_50e093.json"
	}
	fixture, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalBomberGlyphCase
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 48 {
		t.Fatalf("original Glyph fixture contains %d cases", len(cases))
	}
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) { runOriginalBomberGlyphCase(t, row) })
	}
}

func runOriginalBomberGlyphCase(t *testing.T, row originalBomberGlyphCase) {
	t.Helper()
	bomber, update := newMonsterActionDataTestObject(t)
	world := bomber.Server()
	bomber.ObjSubClass = object.SubClass(object.MonsterBomber)
	bomber.WorldPosition = types.Ptf(10.5, -21)
	update.BomberGlyphSpell1, update.BomberGlyphSpell2, update.BomberGlyphSpell3 = row.Spells[0], row.Spells[1], row.Spells[2]
	if row.ChangeUpdate {
		live := &server.MonsterUpdateData{BomberGlyphSpell1: 51, BomberGlyphSpell2: 52, BomberGlyphSpell3: 53}
		bomber.UpdateData = unsafe.Pointer(live)
	}
	var trace []string
	var created *server.Object
	if row.Allocate || row.HaveGlyph {
		registerBomberGlyphOriginalFixture(t, world, func(glyph *server.Object) {
			trace = append(trace, "create")
			created = glyph
			*glyph.InitDataGlyph() = server.GlyphInitData{
				Spells:    [5]uint32{91, 92, 93, 94, 95},
				SpellsCnt: 0xa1b2c3f0,
				SpellArg:  server.SpellAcceptArg{Obj: bomber, Pos: types.Ptf(1, 2)},
			}
			if row.ChangeCreate {
				update.BomberGlyphSpell1, update.BomberGlyphSpell2, update.BomberGlyphSpell3 = 31, 32, 33
				bomber.WorldPosition = types.Ptf(31, 43)
			}
		})
	}
	item := &server.Object{TypeInd: 400}
	if row.HaveGlyph {
		item.InvNextItem = &server.Object{TypeInd: uint16(world.Types.IndByID("Glyph"))}
	}
	bomber.InvFirstItem = item
	if row.Spawn {
		world.MonsterSpawnInit50D780()
		t.Cleanup(world.MonsterSpawnFree50D820)
		generator := &server.Object{UpdateData: unsafe.Pointer(new(server.MonsterGenUpdateData))}
		if !world.MonsterSpawnRegister50E030(generator, bomber, server.MonsterSpawnRegisterRuntime50E030{
			CreateGlyph: func() *server.Object {
				if !row.Allocate {
					trace = append(trace, "create")
					return nil
				}
				return world.NewObjectByTypeID("Glyph")
			},
			InventoryPut: func(owner, item *server.Object, report int32) {
				if owner != bomber || item != created || report != 1 {
					t.Fatal("unexpected generator inventory call")
				}
				if item == nil {
					trace = append(trace, "put:nil")
				} else {
					trace = append(trace, "put")
				}
				world.InventoryPutImpl4F3070(owner, item, report, server.InventoryPutRuntime4F3070{})
			},
		}) {
			t.Fatal("generator registration failed")
		}
	} else {
		old := GetServer
		GetServer = func() Server {
			if created == nil {
				trace = append(trace, "put:nil")
			} else {
				trace = append(trace, "put")
			}
			return &playerAttackLegacyServer538960{srv: world}
		}
		t.Cleanup(func() { GetServer = old })
		world.Types.InitMonsterMapGlyphType_833B20()
		restoreMonsterMapGlyph529AE3(bomber, update)
	}
	wantTrace := row.Trace
	if !row.Spawn && !row.Allocate && len(wantTrace) > 0 {
		// A missing Glyph type produces no instance Create callback.
		wantTrace = wantTrace[1:]
	}
	if !slices.Equal(trace, wantTrace) {
		t.Errorf("Glyph callbacks = %v, want %v", trace, wantTrace)
	}
	if created == nil {
		if bomber.InvFirstItem != item {
			t.Error("missing Glyph changed the inventory")
		}
		return
	}
	if bomber.InvFirstItem != created || created.InvNextItem != item || created.InvHolder != bomber {
		t.Fatal("Glyph was not inserted at the head of the inventory")
	}
	glyph := created.InitDataGlyph()
	var target uint32
	if glyph.SpellArg.Obj != nil {
		target = 1
	}
	got := [9]uint32{glyph.Spells[0], glyph.Spells[1], glyph.Spells[2], glyph.Spells[3], glyph.Spells[4], glyph.SpellsCnt, target,
		math.Float32bits(glyph.SpellArg.Pos.X), math.Float32bits(glyph.SpellArg.Pos.Y)}
	if got != row.Fields {
		t.Errorf("Glyph fields = %#x, want %#x", got, row.Fields)
	}
}
