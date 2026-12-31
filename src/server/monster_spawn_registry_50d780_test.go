package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func monsterSpawnTestGenerator50D780(active uint8) (*Object, *MonsterGenUpdateData) {
	data := &MonsterGenUpdateData{ActiveCount: active}
	return &Object{ObjClass: object.ClassMonsterGenerator, UpdateData: unsafe.Pointer(data)}, data
}

func monsterSpawnTestMonster50D780(subclass object.SubClass) (*Object, *MonsterUpdateData) {
	data := new(MonsterUpdateData)
	return &Object{ObjClass: object.ClassMonster, ObjSubClass: subclass, UpdateData: unsafe.Pointer(data)}, data
}

func TestMonsterSpawnRegistry50D780NativeLinksAndCleanup(t *testing.T) {
	s := new(Server)
	defer s.MonsterSpawnFree50D820()
	s.MonsterSpawnInit50D780()
	generator, generatorData := monsterSpawnTestGenerator50D780(0)
	first, firstData := monsterSpawnTestMonster50D780(0)
	second, secondData := monsterSpawnTestMonster50D780(0)
	third, thirdData := monsterSpawnTestMonster50D780(0)

	for _, monster := range []*Object{first, second, third} {
		if !s.MonsterSpawnRegister50E030(generator, monster, MonsterSpawnRegisterRuntime50E030{}) {
			t.Fatalf("register %p failed", monster)
		}
	}
	if generatorData.ActiveCount != 3 {
		t.Fatalf("active count = %d, want 3", generatorData.ActiveCount)
	}
	if s.monsterSpawns50D780.head != thirdData.SpawnRegistryLink ||
		thirdData.SpawnRegistryLink.Older != secondData.SpawnRegistryLink ||
		secondData.SpawnRegistryLink.Older != firstData.SpawnRegistryLink ||
		firstData.SpawnRegistryLink.Newer != secondData.SpawnRegistryLink ||
		secondData.SpawnRegistryLink.Newer != thirdData.SpawnRegistryLink {
		t.Fatal("native-width spawn list does not preserve head/older/newer links")
	}

	middleLink := secondData.SpawnRegistryLink
	s.MonsterSpawnCleanup50E140(second)
	if generatorData.ActiveCount != 2 || secondData.SpawnGenerator != nil || secondData.SpawnRegistryLink != nil {
		t.Fatalf("middle cleanup count/backrefs = %d/%p/%p", generatorData.ActiveCount, secondData.SpawnGenerator, secondData.SpawnRegistryLink)
	}
	if thirdData.SpawnRegistryLink.Older != firstData.SpawnRegistryLink || firstData.SpawnRegistryLink.Newer != thirdData.SpawnRegistryLink {
		t.Fatal("middle cleanup did not reconnect adjacent native links")
	}
	if middleLink.Object != nil || middleLink.Older != nil || middleLink.Newer != nil {
		t.Fatalf("middle link remains live: %#v", middleLink)
	}

	s.MonsterSpawnReset50D7E0()
	if generatorData.ActiveCount != 0 || firstData.SpawnRegistryLink != nil || thirdData.SpawnRegistryLink != nil || s.monsterSpawns50D780.head != nil {
		t.Fatalf("reset count/links/head = %d/%p/%p/%p", generatorData.ActiveCount, firstData.SpawnRegistryLink, thirdData.SpawnRegistryLink, s.monsterSpawns50D780.head)
	}
}

func TestMonsterSpawnRegistry50D780PoolBoundaries(t *testing.T) {
	s := new(Server)
	t.Cleanup(s.MonsterSpawnFree50D820)
	s.MonsterSpawnInit50D780()
	generator, data := monsterSpawnTestGenerator50D780(0)
	register := MonsterSpawnRegisterRuntime50E030{}
	screen := s.monsterSpawnRuntime50D890(MonsterSpawnDeleteRuntime50E210{})
	// Both GAME.EXE pools run out after 96 active records. The Go
	// registry and temporary screen list intentionally grow past that.
	var monsters [97]*Object
	for i := range monsters {
		monster, update := monsterSpawnTestMonster50D780(0)
		monsters[i] = monster
		if !s.MonsterSpawnRegister50E030(generator, monster, register) || update.SpawnRegistryLink != s.monsterSpawns50D780.head ||
			update.SpawnGenerator != generator || int(data.ActiveCount) != i+1 {
			t.Fatalf("registration %d failed or lost its back-reference", i+1)
		}
		record := s.newMonsterSpawnScreen50D960(monster, screen)
		if record == nil || s.MonsterSpawnScratchFind50DE60(monster) != record || int(s.monsterSpawns50D780.screenCount) != i+1 {
			t.Fatalf("missing screen record %d", i+1)
		}
	}
	state := &s.monsterSpawns50D780
	if !s.MonsterSpawnRegister50E030(generator, monsters[0], register) || data.ActiveCount != 97 ||
		len(state.pins) != 97 || state.head.Object != monsters[96] {
		t.Fatal("repeat registration changed the list")
	}
	s.MonsterSpawnCleanup50E140(monsters[40])
	if data.ActiveCount != 96 || len(state.pins) != 96 || len(state.screenPins) != 97 {
		t.Fatal("cleanup changed the wrong pool")
	}
	s.MonsterSpawnReset50D7E0()
	if state.head != nil || state.screenHead != nil || state.screenCount != 0 ||
		len(state.pins) != 0 || len(state.screenPins) != 0 || data.ActiveCount != 0 {
		t.Fatal("reset retained spawn or screen owners")
	}
	for i, monster := range monsters {
		if update := monster.UpdateDataMonster(); update.SpawnGenerator != nil || update.SpawnRegistryLink != nil {
			t.Fatalf("reset retained registration %d", i)
		}
	}
}

func TestMonsterSpawnIncompleteOwners50E140(t *testing.T) {
	s := new(Server)
	t.Cleanup(s.MonsterSpawnFree50D820)
	s.MonsterSpawnInit50D780()
	generator, data := monsterSpawnTestGenerator50D780(0)
	monster, update := monsterSpawnTestMonster50D780(0)
	rt := MonsterSpawnRegisterRuntime50E030{}
	if s.MonsterSpawnRegister50E030(nil, monster, rt) || s.MonsterSpawnRegister50E030(generator, nil, rt) ||
		s.monsterSpawns50D780.head != nil || data.ActiveCount != 0 {
		t.Fatal("missing object created a registration")
	}
	if !s.MonsterSpawnRegister50E030(generator, monster, rt) {
		t.Fatal("registration failed")
	}
	s.MonsterSpawnCleanup50E140(nil)
	s.MonsterSpawnCleanup50E140(&Object{})
	if data.ActiveCount != 1 || update.SpawnRegistryLink == nil {
		t.Fatal("unrelated cleanup changed a live entry")
	}
	generator.UpdateData = nil
	s.MonsterSpawnCleanup50E140(monster)
	if data.ActiveCount != 1 || update.SpawnRegistryLink != nil || update.SpawnGenerator != nil ||
		s.monsterSpawns50D780.head != nil || len(s.monsterSpawns50D780.pins) != 0 {
		t.Fatal("missing generator data prevented cleanup or changed the detached counter")
	}
}

func TestMonsterSpawnRegister50E030RequiresSessionAllocator(t *testing.T) {
	s := new(Server)
	generator, _ := monsterSpawnTestGenerator50D780(0)
	monster, update := monsterSpawnTestMonster50D780(0)
	if s.MonsterSpawnRegister50E030(generator, monster, MonsterSpawnRegisterRuntime50E030{}) {
		t.Fatal("registration succeeded before MonsterSpawnInit50D780")
	}
	if update.SpawnGenerator != nil || update.SpawnRegistryLink != nil {
		t.Fatalf("failed registration wrote back-references %p/%p", update.SpawnGenerator, update.SpawnRegistryLink)
	}
}

func TestMonsterSpawnRegister50E030BuildsBomberGlyph(t *testing.T) {
	s := new(Server)
	defer s.MonsterSpawnFree50D820()
	s.MonsterSpawnInit50D780()
	generator, _ := monsterSpawnTestGenerator50D780(0)
	spawned, update := monsterSpawnTestMonster50D780(object.SubClass(object.MonsterBomber))
	spawned.WorldPosition = types.Ptf(123.5, 456.25)
	update.BomberGlyphSpell1 = 7
	update.BomberGlyphSpell2 = 0
	update.BomberGlyphSpell3 = 11
	glyphData := new(GlyphInitData)
	glyph := &Object{InitData: unsafe.Pointer(glyphData)}
	var inventoryOwner, inventoryItem *Object
	var report int32

	if !s.MonsterSpawnRegister50E030(generator, spawned, MonsterSpawnRegisterRuntime50E030{
		CreateGlyph: func() *Object { return glyph },
		InventoryPut: func(owner, item *Object, value int32) {
			inventoryOwner, inventoryItem, report = owner, item, value
		},
	}) {
		t.Fatal("register failed")
	}
	if glyphData.Spells[:3][0] != 7 || glyphData.Spells[:3][1] != 0 || glyphData.Spells[:3][2] != 11 {
		t.Fatalf("glyph spells = %v", glyphData.Spells[:3])
	}
	if glyphData.SpellsCnt != 2 || glyphData.SpellArg.Obj != nil || glyphData.SpellArg.Pos != spawned.WorldPosition {
		t.Fatalf("glyph count/arg = %d/%#v", glyphData.SpellsCnt, glyphData.SpellArg)
	}
	if inventoryOwner != spawned || inventoryItem != glyph || report != 1 {
		t.Fatalf("inventory call = %p/%p/%d", inventoryOwner, inventoryItem, report)
	}
}

func TestMonsterSpawnTick50D890CachesNextAcrossImmediateCleanup(t *testing.T) {
	s := new(Server)
	defer s.MonsterSpawnFree50D820()
	s.SetTickRate(30)
	s.SetFrame(150)
	s.MonsterSpawnInit50D780()
	generator, _ := monsterSpawnTestGenerator50D780(0)
	first, firstData := monsterSpawnTestMonster50D780(0)
	second, secondData := monsterSpawnTestMonster50D780(0)
	s.MonsterSpawnRegister50E030(generator, first, MonsterSpawnRegisterRuntime50E030{})
	s.MonsterSpawnRegister50E030(generator, second, MonsterSpawnRegisterRuntime50E030{})
	var deleted []*Object
	s.MonsterSpawnTick50D890(MonsterSpawnDeleteRuntime50E210{DelayedDelete: func(obj *Object) {
		deleted = append(deleted, obj)
		s.MonsterSpawnCleanup50E140(obj)
	}})
	if len(deleted) != 2 || deleted[0] != second || deleted[1] != first {
		t.Fatalf("deleted order = %p, want second then first", deleted)
	}
	if firstData.SpawnRegistryLink != nil || secondData.SpawnRegistryLink != nil || s.monsterSpawns50D780.head != nil {
		t.Fatal("immediate cleanup left a tracked spawn")
	}
}

func TestMonsterSpawnTick50D890WithoutTickRate(t *testing.T) {
	s := new(Server)
	t.Cleanup(s.MonsterSpawnFree50D820)
	s.MonsterSpawnInit50D780()
	s.SetTickRate(0)
	s.SetFrame(15)
	checks := 0
	s.MonsterSpawnTick50D890(MonsterSpawnDeleteRuntime50E210{
		MaxOnscreen: func() float64 { checks++; return 10 },
	})
	if checks != 1 {
		t.Fatalf("visible checks = %d, want 1", checks)
	}
	s.SetFrame(31)
	if got := s.MonsterSpawnTick50D890(MonsterSpawnDeleteRuntime50E210{}); got != 2 {
		t.Fatalf("frame quotient = %d, want 2", got)
	}
}

func TestMonsterSpawnTick50D890ReloadsFrameAfterDistantCleanup(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		rate, frame, nextFrame uint32
		wantResult             uint32
		wantVisibleChecks      int
	}{
		{name: "skip screen cleanup", rate: 30, frame: 150, nextFrame: 151, wantResult: 10},
		{name: "run screen cleanup", rate: 1, frame: 5, nextFrame: 15, wantVisibleChecks: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := new(Server)
			t.Cleanup(s.MonsterSpawnFree50D820)
			s.SetTickRate(tc.rate)
			s.SetFrame(tc.frame)
			s.MonsterSpawnInit50D780()
			generator, _ := monsterSpawnTestGenerator50D780(0)
			spawn, _ := monsterSpawnTestMonster50D780(0)
			if !s.MonsterSpawnRegister50E030(generator, spawn, MonsterSpawnRegisterRuntime50E030{}) {
				t.Fatal("could not register the spawn")
			}
			visibleChecks := 0
			result := s.MonsterSpawnTick50D890(MonsterSpawnDeleteRuntime50E210{
				DelayedDelete: func(unit *Object) {
					s.MonsterSpawnCleanup50E140(unit)
					s.SetFrame(tc.nextFrame)
				},
				MaxOnscreen: func() float64 {
					visibleChecks++
					return 10
				},
			})
			if s.Frame() != tc.nextFrame || result != tc.wantResult || visibleChecks != tc.wantVisibleChecks {
				t.Fatalf("frame %d, result %d, screen checks %d; want %d, %d, %d",
					s.Frame(), result, visibleChecks, tc.nextFrame, tc.wantResult, tc.wantVisibleChecks)
			}
		})
	}
}

func TestMonsterSpawnCullDistant50D8D0DistanceOrdering(t *testing.T) {
	s := new(Server)
	t.Cleanup(s.MonsterSpawnFree50D820)
	s.MonsterSpawnInit50D780()
	generator, _ := monsterSpawnTestGenerator50D780(0)
	spawn, _ := monsterSpawnTestMonster50D780(0)
	if !s.MonsterSpawnRegister50E030(generator, spawn, MonsterSpawnRegisterRuntime50E030{}) {
		t.Fatal("could not register the spawn")
	}
	player := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{
		Player: &Player{QuestParticipation: 1},
	})}
	for _, tc := range []struct {
		name       string
		distance   float64
		wantDelete bool
	}{
		{name: "inside range", distance: 699.999},
		{name: "at limit", distance: 700, wantDelete: true},
		{name: "outside range", distance: 700.001, wantDelete: true},
		{name: "unordered", distance: math.NaN()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deleted := false
			s.MonsterSpawnCullDistant50D8D0(MonsterSpawnDeleteRuntime50E210{
				FirstPlayerUnit: func() *Object { return player },
				NextPlayerUnit:  func(*Object) *Object { return nil },
				Distance:        func(*Object, *Object) float64 { return tc.distance },
				DelayedDelete:   func(*Object) { deleted = true },
			})
			if deleted != tc.wantDelete {
				t.Fatalf("distance %v: deleted = %t, want %t", tc.distance, deleted, tc.wantDelete)
			}
		})
	}
}
