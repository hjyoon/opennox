package legacy

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerRemoveSpawnedStuffMatchesGAMEEXEContract(t *testing.T) {
	tests := []struct {
		name        string
		ownerClass  object.Class
		playerClass player.Class
		wantPrefix  []string
	}{
		{name: "non-player skips class cleanup", ownerClass: object.ClassMonster},
		{name: "warrior skips class cleanup", ownerClass: object.ClassPlayer, playerClass: player.Warrior},
		{name: "wizard cleanup runs first", ownerClass: object.ClassPlayer, playerClass: player.Wizard, wantPrefix: []string{"wizard"}},
		{name: "conjurer cleanup runs first", ownerClass: object.ClassPlayer, playerClass: player.Conjurer, wantPrefix: []string{"conjurer", "conjurer", "conjurer"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			owner := &server.Object{ObjClass: tc.ownerClass}
			if tc.ownerClass.Has(object.ClassPlayer) {
				pl := &server.Player{}
				pl.Info().SetPlayerClass(tc.playerClass)
				owner.UpdateData = unsafe.Pointer(&server.PlayerUpdateData{Player: pl})
			}
			missile := &server.Object{ObjClass: object.ClassMissile, TypeInd: 10}
			withoutIcon := &server.Object{ObjClass: object.ClassSimple, TypeInd: 11}
			withIcon := &server.Object{ObjClass: object.ClassSimple, TypeInd: 12}
			missile.OwnedNext = withoutIcon
			withoutIcon.OwnedNext = withIcon
			owner.OwnedFirst = missile

			names := map[*server.Object]string{
				missile:     "missile",
				withoutIcon: "without icon",
				withIcon:    "with icon",
			}
			var events []string
			hooks := spawnedObjectCleanupHooks{
				firstWorldObject: func() *server.Object {
					events = append(events, "wizard")
					return nil
				},
				initGlyphType:  func() {},
				glyphTypeIndex: func() uint32 { t.Fatal("world list is empty"); return 0 },
				isMonitored: func(*server.Object, *server.Object) bool {
					events = append(events, "conjurer")
					return false
				},
				emitVanishSparks: func(*server.Object) { t.Fatal("unexpected point effect") },
				typeHasIcon: func(typeIndex int) bool {
					events = append(events, fmt.Sprintf("icon:%d", typeIndex))
					return typeIndex == 12
				},
				delayedDelete: func(unit *server.Object) {
					events = append(events, "delete:"+names[unit])
					unit.OwnedNext = nil // The original saves the next owned link before deletion.
				},
			}
			removeSpawnedObjects_4E5AD0(owner, hooks)

			want := []string{
				"delete:missile",
				"icon:11",
				"delete:without icon",
				"icon:12",
			}
			want = append(append([]string(nil), tc.wantPrefix...), want...)
			if fmt.Sprint(events) != fmt.Sprint(want) {
				t.Fatalf("events: got %v, want %v", events, want)
			}
			if owner.OwnedFirst != missile || withIcon.OwnedNext != nil {
				t.Fatal("cleanup changed state outside the delayed-delete callbacks")
			}
		})
	}
}

func TestPlayerRemoveWizardSpawnedStuffMatchesGAMEEXEContract(t *testing.T) {
	owner := &server.Object{}
	unownedGlyph := &server.Object{TypeInd: 77}
	ownedOther := &server.Object{TypeInd: 76, ObjOwner: owner}
	destroyedGlyph := &server.Object{TypeInd: 77, ObjOwner: owner, ObjFlags: object.FlagDestroyed}
	ownedGlyph := &server.Object{TypeInd: 77, ObjOwner: owner}
	nestedGlyph := &server.Object{TypeInd: 77, ObjOwner: &server.Object{ObjOwner: owner}}
	unownedGlyph.ObjNext = ownedOther
	ownedOther.ObjNext = destroyedGlyph
	destroyedGlyph.ObjNext = ownedGlyph
	ownedGlyph.ObjNext = nestedGlyph

	names := map[*server.Object]string{ownedGlyph: "owned", nestedGlyph: "nested"}
	var events []string
	hooks := spawnedObjectCleanupHooks{
		firstWorldObject: func() *server.Object {
			events = append(events, "first")
			return unownedGlyph
		},
		initGlyphType: func() { events = append(events, "init glyph type") },
		glyphTypeIndex: func() uint32 {
			events = append(events, "read glyph type")
			return 77
		},
		emitVanishSparks: func(unit *server.Object) {
			events = append(events, "fx:"+names[unit])
		},
		delayedDelete: func(unit *server.Object) {
			events = append(events, "delete:"+names[unit])
		},
	}

	removeWizardGlyphs_4E5F40(owner, hooks)

	want := []string{"init glyph type", "first", "read glyph type", "read glyph type",
		"read glyph type", "fx:owned", "delete:owned", "read glyph type", "fx:nested", "delete:nested"}
	if fmt.Sprint(events) != fmt.Sprint(want) {
		t.Fatalf("events: got %v, want %v", events, want)
	}
}

func TestPlayerRemoveWizardSpawnedStuffReloadsGlyphIndex4E5F40(t *testing.T) {
	owner := &server.Object{}
	firstGlyph := &server.Object{TypeInd: 77, ObjOwner: owner}
	secondGlyph := &server.Object{TypeInd: 88, ObjOwner: owner}
	firstGlyph.ObjNext = secondGlyph
	glyphTypeIndex := uint32(77)
	var deletions []*server.Object
	removeWizardGlyphs_4E5F40(owner, spawnedObjectCleanupHooks{
		firstWorldObject: func() *server.Object { return firstGlyph },
		initGlyphType:    func() {},
		glyphTypeIndex:   func() uint32 { return glyphTypeIndex },
		emitVanishSparks: func(*server.Object) { glyphTypeIndex = 88 },
		delayedDelete: func(unit *server.Object) {
			deletions = append(deletions, unit)
		},
	})
	if len(deletions) != 2 {
		t.Fatalf("deleted %d glyphs, want two", len(deletions))
	}
	if deletions[0] != firstGlyph || deletions[1] != secondGlyph {
		t.Fatal("glyphs were not deleted in world-list order")
	}
}

func TestPlayerRemoveConjurerSpawnedStuffMatchesGAMEEXEContract(t *testing.T) {
	owner := &server.Object{}
	monitored := &server.Object{}
	unmonitored := &server.Object{}
	item1 := &server.Object{}
	item2 := &server.Object{}
	item1.InvNextItem = item2
	monitored.InvFirstItem = item1
	monitored.OwnedNext = unmonitored
	owner.OwnedFirst = monitored

	names := map[*server.Object]string{
		monitored:   "monitored",
		unmonitored: "unmonitored",
		item1:       "item1",
		item2:       "item2",
	}
	var events []string
	hooks := spawnedObjectCleanupHooks{
		isMonitored: func(gotOwner, unit *server.Object) bool {
			if gotOwner != owner {
				t.Fatalf("owner: got %p, want %p", gotOwner, owner)
			}
			events = append(events, "monitor:"+names[unit])
			return unit == monitored
		},
		emitVanishSparks: func(unit *server.Object) {
			events = append(events, "fx:"+names[unit])
		},
		delayedDelete: func(unit *server.Object) {
			events = append(events, "delete:"+names[unit])
			if unit == item1 {
				unit.InvNextItem = nil // The original saves the next inventory link first.
			}
			if unit == monitored {
				unit.OwnedNext = nil // The original saves the next owned link first.
			}
		},
	}

	removeMonitoredCreatures_4E5FC0(owner, hooks)

	want := []string{
		"monitor:monitored",
		"delete:item1",
		"delete:item2",
		"fx:monitored",
		"delete:monitored",
		"monitor:unmonitored",
	}
	if fmt.Sprint(events) != fmt.Sprint(want) {
		t.Fatalf("events: got %v, want %v", events, want)
	}
}

type spawnedCleanupTestHost struct {
	disconnectMatchTestHost
	deleted []*server.Object
}

func (h *spawnedCleanupTestHost) DelayedDelete(unit *server.Object) {
	h.deleted = append(h.deleted, unit)
}

func TestPlayerSpawnedObjectsAreRemovedInTheirMatch4E5AD0(t *testing.T) {
	oldServer, oldIcon := GetServer, ObjectTypeHasIcon_4E3B80
	t.Cleanup(func() { GetServer, ObjectTypeHasIcon_4E3B80 = oldServer, oldIcon })
	newHost := func(hasIcon bool) *spawnedCleanupTestHost {
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		world.FreeObjectTypes()
		t.Cleanup(world.FreeObjectTypes)
		if !world.Objs.Init(4) {
			t.Fatal("initialize world objects")
		}
		for _, name := range []string{"CleanupOwner", "Glyph", "TemporaryProp", "CleanupProjectile"} {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
		if hasIcon {
			world.Types.ByID("TemporaryProp").Icon = 1
		} else {
			world.Types.ByID("TemporaryProp").Icon = -1
		}
		host := &spawnedCleanupTestHost{disconnectMatchTestHost: disconnectMatchTestHost{world: world}}
		world.ExtServer = host
		return host
	}
	active, match := newHost(true), newHost(false)
	GetServer = func() Server { return active }
	ObjectTypeHasIcon_4E3B80 = active.world.Types.HasMapIcon_4E3B80

	owner := match.world.NewObjectByTypeID("CleanupOwner")
	owner.ObjClass = object.ClassPlayer
	pl := &server.Player{}
	pl.Info().SetPlayerClass(player.Wizard)
	owner.UpdateData = unsafe.Pointer(&server.PlayerUpdateData{Player: pl})
	glyph := match.world.NewObjectByTypeID("Glyph")
	glyph.ObjOwner = owner
	match.world.Objs.SetObjects(glyph)
	prop := match.world.NewObjectByTypeID("TemporaryProp")
	projectile := match.world.NewObjectByTypeID("CleanupProjectile")
	projectile.ObjClass = object.ClassMissile
	owner.OwnedFirst, prop.OwnedNext = prop, projectile

	Nox_xxx_playerRemoveSpawnedStuff_4E5AD0(owner)
	if len(active.deleted) != 0 {
		t.Errorf("the active match received %d deletions", len(active.deleted))
	}
	if !slices.Equal(match.deleted, []*server.Object{glyph, prop, projectile}) {
		t.Errorf("the owning match received %d deletions in the wrong order", len(match.deleted))
	}
}
