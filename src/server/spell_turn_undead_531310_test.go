package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/types"
)

func TestSpellTurnUndeadCreate531310NativePointersAndProjectiles(t *testing.T) {
	caster := &Object{WorldPosition: types.Pointf{X: 100, Y: 200}}
	anchor := &Object{WorldPosition: types.Pointf{X: 300, Y: 400}}
	for _, tc := range []struct {
		name     string
		flag     uint32
		caster   *Object
		position types.Pointf
	}{
		{"caster", 0, caster, caster.WorldPosition},
		{"anchor", 1, caster, anchor.WorldPosition},
		{"glyph anchor without caster", 1, nil, anchor.WorldPosition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createType uint32
			record := &DurSpell{Level: 2, Caster: tc.caster, GlyphCastMode: tc.flag, GlyphAnchor: anchor,
				CastOrigin: types.Pointf{X: math.Float32frombits(0x3fdccccc)}}
			var objects []*Object
			var events []string
			runtime := SpellTurnUndeadRuntime531310{
				CreateType: &createType,
				TypeInd:    func(string) int { return 19 },
				KillPoints: func(index uint32) float64 {
					if index != 1 {
						t.Errorf("kill-point index = %d, want 1", index)
					}
					return 2.5 // Original startup FISTP truncates toward zero.
				},
				NewObject: func(id uint32) *Object {
					if id != 19 {
						t.Errorf("object type = %d", id)
					}
					data := &UndeadKillerCollideData{}
					obj := &Object{CollideData: unsafe.Pointer(data), LinearDrag: 7}
					objects = append(objects, obj)
					return obj
				},
				CreateAt: func(obj, owner *Object, position types.Pointf) {
					events = append(events, "create")
					if owner != tc.caster || position != tc.position ||
						(*UndeadKillerCollideData)(obj.CollideData).Spell != record {
						t.Errorf("create = %p/%p/%v", obj, owner, position)
					}
				},
				SendPointFX: func(effect netmsg.Op, position types.Pointf) {
					events = append(events, "fx")
					if effect != netmsg.MSG_FX_TURN_UNDEAD || position != tc.position {
						t.Errorf("FX = %d/%v", effect, position)
					}
				},
			}
			if got := SpellTurnUndeadCreate531310(record, runtime); got != 0 {
				t.Fatalf("create = %d, want 0", got)
			}
			if record.EffectData0 != 2 || len(objects) != 43 || len(events) != 44 || events[43] != "fx" {
				t.Fatalf("budget/objects/events = %d/%d/%v", record.EffectData0, len(objects), events)
			}
			for i, obj := range objects {
				dir := Dir16(i * 6)
				cos, sin := SinCosDir(byte(dir))
				if obj.FacingDirection != dir || obj.NextFacingDirection != dir ||
					obj.HorizontalVelocity != (types.Pointf{X: cos * 4, Y: sin * 4}) || obj.LinearDrag != 0 {
					t.Fatalf("projectile %d = dir %d/%d, velocity %v, damping %g",
						i, obj.FacingDirection, obj.NextFacingDirection, obj.HorizontalVelocity, obj.LinearDrag)
				}
			}
			if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(record)) <= uintptr(^uint32(0)) {
				t.Fatalf("record pointer %p did not exercise native width", record)
			}
		})
	}
}

func TestSpellTurnUndeadCreate531310MissingObjectsAndSource(t *testing.T) {
	for _, tc := range []struct {
		name   string
		level  uint32
		caster *Object
		want   int32
	}{
		{"missing source", 1, nil, 1},
		{"missing projectile type", 0, &Object{WorldPosition: types.Pointf{X: 5}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createType uint32
			record := &DurSpell{Level: tc.level, Caster: tc.caster}
			var indices []uint32
			var newCount, fxCount int
			runtime := SpellTurnUndeadRuntime531310{
				CreateType: &createType,
				TypeInd:    func(string) int { return 0 },
				KillPoints: func(index uint32) float64 {
					indices = append(indices, index)
					return 9
				},
				NewObject:   func(uint32) *Object { newCount++; return nil },
				SendPointFX: func(netmsg.Op, types.Pointf) { fxCount++ },
			}
			if got := SpellTurnUndeadCreate531310(record, runtime); got != tc.want {
				t.Fatalf("create = %d, want %d", got, tc.want)
			}
			if len(indices) != 1 || indices[0] != tc.level-1 || record.EffectData0 != 9 {
				t.Fatalf("budget/index = %d/%v", record.EffectData0, indices)
			}
			if tc.caster == nil && (newCount != 0 || fxCount != 0) {
				t.Fatalf("missing source created %d objects and %d FX", newCount, fxCount)
			}
			if tc.caster != nil && (newCount != 43 || fxCount != 1) {
				t.Fatalf("missing type attempts/FX = %d/%d", newCount, fxCount)
			}
		})
	}
}

func TestSpellTurnUndeadUpdate531410NoOp(t *testing.T) {
	record := &DurSpell{EffectData0: 15, StateFlags: 1}
	if got := SpellTurnUndeadUpdate531410(record); got != 0 || record.EffectData0 != 15 || record.StateFlags != 1 {
		t.Fatalf("update = %d, record = %+v", got, record)
	}
}

func TestSpellTurnUndeadDestroy531420MatchesSpellAndType(t *testing.T) {
	record := &DurSpell{}
	other := &DurSpell{}
	matchingA := &Object{TypeInd: 19, CollideData: unsafe.Pointer(&UndeadKillerCollideData{Spell: record})}
	wrongType := &Object{TypeInd: 20, CollideData: unsafe.Pointer(&UndeadKillerCollideData{Spell: record})}
	wrongSpell := &Object{TypeInd: 19, CollideData: unsafe.Pointer(&UndeadKillerCollideData{Spell: other})}
	missingData := &Object{TypeInd: 19}
	matchingB := &Object{TypeInd: 19, CollideData: unsafe.Pointer(&UndeadKillerCollideData{Spell: record})}
	matchingA.ObjNext = wrongType
	wrongType.ObjNext = wrongSpell
	wrongSpell.ObjNext = missingData
	missingData.ObjNext = matchingB
	var deleted []*Object
	var destroyType uint32
	SpellTurnUndeadDestroy531420(record, SpellTurnUndeadRuntime531310{
		DestroyType: &destroyType,
		TypeInd: func(id string) int {
			if id != "UndeadKiller" {
				t.Errorf("type ID = %q", id)
			}
			return 19
		},
		FirstObject: func() *Object { return matchingA },
		DelayedDelete: func(obj *Object) {
			deleted = append(deleted, obj)
			obj.ObjNext = nil // Original traversal reads Next after deletion.
		},
	})
	if len(deleted) != 1 || deleted[0] != matchingA {
		t.Fatalf("deleted = %v, want first matching killer before its link is cleared", deleted)
	}
	// Retain the native defensive nil-collision policy separately from the
	// valid original-root fixtures, where a matching type always has data.
	matchingA.ObjNext = wrongType
	deleted = nil
	SpellTurnUndeadDestroy531420(record, SpellTurnUndeadRuntime531310{
		DestroyType:   &destroyType,
		TypeInd:       func(string) int { t.Fatal("warm type cache must not resolve again"); return 0 },
		FirstObject:   func() *Object { return matchingA },
		DelayedDelete: func(obj *Object) { deleted = append(deleted, obj) },
	})
	if len(deleted) != 2 || deleted[0] != matchingA || deleted[1] != matchingB {
		t.Fatalf("stable links and native nil-data policy deleted = %v", deleted)
	}
}
