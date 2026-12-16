package server

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

type chainLightningTestWorld52F820 struct {
	objects  []*Object
	names    map[*Object]string
	weapons  map[*DurSpell]*Object
	events   []string
	frame    uint32
	levels   []uint32
	balances map[string]float32
}

func newChainLightningTestWorld52F820() *chainLightningTestWorld52F820 {
	return &chainLightningTestWorld52F820{
		names: make(map[*Object]string), weapons: make(map[*DurSpell]*Object),
		frame: 1000,
		balances: map[string]float32{
			"LightningRange": 200, "LightningDamage": 1.5,
			"LightningGlyphDamage": 5, "LightningSearchTime": 12,
		},
	}
}

func (w *chainLightningTestWorld52F820) object(name string, class object.Class, x, y float32) *Object {
	obj := &Object{ObjClass: class, WorldPosition: types.Ptf(x, y)}
	w.names[obj] = name
	w.objects = append(w.objects, obj)
	return obj
}

func (w *chainLightningTestWorld52F820) event(format string, args ...any) {
	w.events = append(w.events, fmt.Sprintf(format, args...))
}

func (w *chainLightningTestWorld52F820) runtime() SpellChainLightningRuntime52F820 {
	return SpellChainLightningRuntime52F820{
		Frame:    func() uint32 { return w.frame },
		TickRate: func() uint32 { return 30 },
		Balance:  func(key string) float32 { return w.balances[key] },
		TargetLimit: func(level uint32) uint32 {
			w.levels = append(w.levels, level)
			return level
		},
		ObjectsInCircle: func(center types.Pointf, radius float32, visit func(*Object) bool) {
			for _, obj := range w.objects {
				dx, dy := obj.WorldPosition.X-center.X, obj.WorldPosition.Y-center.Y
				if dx*dx+dy*dy <= radius*radius && !visit(obj) {
					return
				}
			}
		},
		CanInteract:   func(_, _ *Object) bool { return true },
		IsEnemy:       func(_, _ *Object) bool { return true },
		TraceRay:      func(_, _ types.Pointf, _ MapTraceFlags) bool { return true },
		PositionDelta: func(*Object, *types.Pointf) int32 { return 0 },
		CancelSpell:   func(id int32, caster *Object) { w.event("cancel:%d:%s", id, w.names[caster]) },
		FreeDuration:  func(ray *DurSpell) { w.event("free:%s", w.names[ray.Target]) },
		PrependRay: func(record *DurSpell, from, to *Object) {
			ray := &DurSpell{Caster: from, Target: to, Spell: 7, Next: record.CurrentRayHead}
			record.CurrentRayHead = ray
			w.event("ray:%s>%s", w.names[from], w.names[to])
		},
		StartRay:       func(ray *DurSpell) { w.event("start:%s>%s", w.names[ray.Caster], w.names[ray.Target]) },
		StopRay:        func(ray *DurSpell, target *Object) { w.event("stop:%s>%s", w.names[ray.Caster], w.names[target]) },
		PointFX:        func(code uint8, pos types.Pointf) { w.event("fx:%d:%g,%g", code, pos.X, pos.Y) },
		Damage:         func(target, caster *Object, amount int32) { w.event("damage:%s:%d", w.names[target], amount) },
		Audio:          func(id uint16, target *Object) { w.event("audio:%d:%s", id, w.names[target]) },
		CastSound:      func() uint16 { return 78 },
		SetPlayerState: func(caster *Object, state PlayerState) { w.event("state:%s:%d", w.names[caster], state) },
		ManaSub:        func(caster *Object, amount int32) { w.event("mana:%s:%d", w.names[caster], amount) },
		ReportCharges: func(caster, wand *Object, charge, maxCharge uint8) {
			w.event("charge:%s:%s:%d/%d", w.names[caster], w.names[wand], charge, maxCharge)
		},
		LoadWeapon: func(record *DurSpell) *Object { return w.weapons[record] },
		StoreWeapon: func(record *DurSpell, wand *Object) {
			if wand == nil {
				delete(w.weapons, record)
			} else {
				w.weapons[record] = wand
			}
		},
	}
}

func TestSpellChainLightningCreateDestroy52F820KeepsNativeWandPointer(t *testing.T) {
	w := newChainLightningTestWorld52F820()
	caster := w.object("caster", object.ClassPlayer, 10, 20)
	wand := w.object("wand", object.ClassWeapon, 0, 0)
	wand.ObjSubClass = object.SubClass(0x40000)
	data := &WandUseData{Flags: 4, Charge: 3, MaxCharge: 4}
	wand.UseData.Ptr = unsafe.Pointer(data)
	caster.UpdateData = unsafe.Pointer(&PlayerUpdateData{EquippedWeapon: wand})
	record := &DurSpell{Caster: caster, Spell: 43, CastOrigin: types.Ptf(11, 22)}
	if got := SpellChainLightningCreate52F820(record, w.runtime()); got != 0 {
		t.Fatalf("create = %d", got)
	}
	if w.weapons[record] != wand || record.StateFlags&2 == 0 || record.EffectData0 != 0 {
		t.Fatalf("wand sidecar/flags = %p/%#x/%#x", w.weapons[record], record.StateFlags, record.EffectData0)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(wand)) <= math.MaxUint32 {
		t.Fatalf("test wand was not allocated above the PE32 address range: %p", wand)
	}
	SpellChainLightningDestroy530100(record, w.runtime())
	if w.weapons[record] != nil || data.Flags&4 != 0 || record.PreviousRayHead != nil || record.CurrentRayHead != nil {
		t.Fatalf("destroy sidecar/flags/lists = %p/%#x/%p/%p", w.weapons[record], data.Flags, record.PreviousRayHead, record.CurrentRayHead)
	}
	want := []string{"cancel:24:caster", "fx:129:11,22"}
	if !reflect.DeepEqual(w.events, want) {
		t.Fatalf("events = %v, want %v", w.events, want)
	}
}

func TestSpellChainLightningUpdate52F8A0BounceAndRayReuse(t *testing.T) {
	w := newChainLightningTestWorld52F820()
	caster := w.object("caster", object.ClassMonster, 0, 0)
	w.object("first", object.ClassMonster, 100, 0)
	w.object("second", object.ClassMonster, 130, 0)
	w.object("third", object.ClassMonster, 160, 0)
	record := &DurSpell{Caster: caster, Spell: 43, Level: 3, CastOrigin: caster.WorldPosition, StartFrame: 1000}
	if got := SpellChainLightningUpdate52F8A0(record, w.runtime()); got != 0 {
		t.Fatalf("first update = %d", got)
	}
	if record.ExpirationFrame != 1012 || math.Float32frombits(uint32(record.EffectData1)) != -0.5 {
		t.Fatalf("frame/carry = %d/%g", record.ExpirationFrame, math.Float32frombits(uint32(record.EffectData1)))
	}
	firstEvents := append([]string(nil), w.events...)
	wantFirst := []string{
		"ray:caster>first", "ray:first>second", "ray:first>third",
		"start:first>third", "damage:third:2",
		"start:first>second", "damage:second:2",
		"start:caster>first", "damage:first:2",
		"audio:78:caster", "audio:78:first",
	}
	if !reflect.DeepEqual(firstEvents, wantFirst) {
		t.Fatalf("first events = %v, want %v", firstEvents, wantFirst)
	}
	w.events = nil
	w.frame = 1001
	if got := SpellChainLightningUpdate52F8A0(record, w.runtime()); got != 0 {
		t.Fatalf("second update = %d", got)
	}
	for _, event := range w.events {
		if len(event) >= 6 && (event[:6] == "start:" || event[:5] == "stop:") {
			t.Fatalf("unchanged ray emitted network event: %v", w.events)
		}
	}
	if math.Float32frombits(uint32(record.EffectData1)) != 0 {
		t.Fatalf("second carry = %g", math.Float32frombits(uint32(record.EffectData1)))
	}
	SpellChainLightningDestroy530100(record, w.runtime())
	if record.PreviousRayHead != nil || record.CurrentRayHead != nil {
		t.Fatal("ray generations retained after destroy")
	}
}

func TestSpellChainLightningUpdate52F8A0LimitsTargetsByRecordLevel(t *testing.T) {
	for level := uint32(1); level <= 5; level++ {
		t.Run(fmt.Sprintf("level_%d", level), func(t *testing.T) {
			w := newChainLightningTestWorld52F820()
			caster := w.object("caster", object.ClassMonster, 0, 0)
			for i := 1; i <= 5; i++ {
				w.object(fmt.Sprintf("target%d", i), object.ClassMonster, float32(i*20), 0)
			}
			record := &DurSpell{
				Caster:     caster,
				Spell:      43,
				Level:      level,
				CastOrigin: caster.WorldPosition,
				StartFrame: w.frame,
			}
			if got := SpellChainLightningUpdate52F8A0(record, w.runtime()); got != 0 {
				t.Fatalf("update = %d", got)
			}
			if !reflect.DeepEqual(w.levels, []uint32{level}) {
				t.Fatalf("target-limit lookup = %v, want record level %d", w.levels, level)
			}
			var rays, damages int
			for _, event := range w.events {
				if len(event) >= 4 && event[:4] == "ray:" {
					rays++
				}
				if len(event) >= 7 && event[:7] == "damage:" {
					damages++
				}
			}
			if rays != int(level) || damages != int(level) {
				t.Fatalf("level %d emitted %d rays and %d damage calls; events = %v", level, rays, damages, w.events)
			}
		})
	}
}

func TestChainLightningCursor52FA23UsesCollisionSurfaces(t *testing.T) {
	for _, tc := range []struct {
		name            string
		x, casterRadius float32
		targetRadius    float32
		radius          float32
		enemy, move     bool
		useCursor       bool
	}{
		{"inside center radius", 9, 0, 0, 10, true, false, true},
		{"both collision surfaces", 15, 4, 3, 10, true, false, true},
		{"exact surface boundary", 17, 4, 3, 10, true, false, true},
		{"past surface boundary", math.Nextafter32(17, 18), 4, 3, 10, true, false, false},
		{"past center boundary", 11, 0, 0, 10, true, false, false},
		{"friendly cursor", 1, 0, 0, 10, false, false, false},
		{"caster replaced during enemy check", 15, 0, 0, 10, true, true, true},
		{"unordered range", 25, 0, 0, float32(math.NaN()), true, false, true},
		{"negative range", 1, 0, 0, -10, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caster := &Object{ObjClass: object.ClassPlayer}
			caster.Shape.Kind, caster.Shape.Circle.Radius = ShapeKindCircle, tc.casterRadius
			cursor := &Object{WorldPosition: types.Ptf(tc.x, 0)}
			cursor.Shape.Kind, cursor.Shape.Circle.Radius = ShapeKindCircle, tc.targetRadius
			caster.UpdateData = unsafe.Pointer(&PlayerUpdateData{CursorTarget: cursor})
			record := &DurSpell{Caster: caster}
			replacement := &Object{WorldPosition: types.Ptf(5, 0)}
			checked := false
			runtime := SpellChainLightningRuntime52F820{
				IsEnemy: func(first, second *Object) bool {
					if first != caster || second != cursor {
						t.Fatalf("enemy check received %p and %p", first, second)
					}
					checked = true
					if tc.move {
						record.Caster = replacement
					}
					return tc.enemy
				},
				ObjectsInCircle: func(types.Pointf, float32, func(*Object) bool) {},
			}
			if got := chainLightningBuildTargets52F8A0(record, tc.radius, 1, runtime)[0]; !checked || (got == cursor) != tc.useCursor {
				t.Errorf("checked enemy = %t, selected cursor = %t, want true and %t", checked, got == cursor, tc.useCursor)
			}
		})
	}
}

func TestSpellChainLightningUpdate52F8A0UsesSignedBounceLimit(t *testing.T) {
	w := newChainLightningTestWorld52F820()
	caster := w.object("caster", object.ClassMonster, 0, 0)
	w.object("first", object.ClassMonster, 20, 0)
	w.object("second", object.ClassMonster, 40, 0)
	rt := w.runtime()
	rt.TargetLimit = func(uint32) uint32 { return 0x80000000 }
	record := &DurSpell{Caster: caster, Spell: 43, Level: 1, StartFrame: w.frame}
	if got := SpellChainLightningUpdate52F8A0(record, rt); got != 0 {
		t.Fatalf("update = %d", got)
	}
	if head := record.CurrentRayHead; head == nil || head.Next != nil {
		t.Fatalf("negative PE32 bounce limit created more than the first ray: %v", w.events)
	}
}

func TestChainLightningClosest52FF10UsesPE32ScoreAndCheckOrder(t *testing.T) {
	for _, scenario := range []string{"score spill", "unordered score", "live flags"} {
		t.Run(scenario, func(t *testing.T) {
			caster := &Object{ObjClass: object.ClassMonster}
			first := &Object{
				ObjClass:      object.ClassMonster,
				WorldPosition: types.Ptf(math.Nextafter32(1, 0), 0.0003),
			}
			second := &Object{
				ObjClass:      object.ClassMonster,
				WorldPosition: types.Ptf(math.Nextafter32(1, 0), 0.00028),
			}
			if scenario == "unordered score" {
				first.WorldPosition.X = float32(math.NaN())
				second.WorldPosition.X = 0.5
			}
			if scenario == "live flags" {
				first.ObjFlags = 0x20
				first.WorldPosition = types.Ptf(0.125, 0)
			}
			rt := SpellChainLightningRuntime52F820{
				ObjectsInCircle: func(_ types.Pointf, _ float32, visit func(*Object) bool) {
					visit(first)
					if scenario != "unordered score" {
						visit(second)
					}
				},
				IsEnemy: func(owner, target *Object) bool {
					if owner != caster {
						t.Fatal("wrong Chain Lightning owner")
					}
					if target == first {
						target.ObjFlags = 0
					}
					return true
				},
				CanInteract: func(_, _ *Object) bool { return true },
			}
			record := &DurSpell{Caster: caster}
			if got := chainLightningBuildTargets52F8A0(record, 1, 1, rt)[0]; got != first {
				t.Fatalf("selected %p, want %p", got, first)
			}
		})
	}
}

func TestChainLightningBounces52FA59UseOriginalRadiiAndLastScoreLimit(t *testing.T) {
	caster := &Object{ObjClass: object.ClassMonster}
	positions := [...]float32{1, 9, 4, 10, 11.875}
	var targets [5]*Object
	for i, x := range positions {
		targets[i] = &Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(x, 0)}
	}
	wantRadii := [...]uint32{0x41200000, 0x4117ffff, 0x410fffff, 0x41080000, 0x41000000}
	wantCenters := [...]float32{0, 1, 1, 9, 4}
	queries := 0
	rt := SpellChainLightningRuntime52F820{
		ObjectsInCircle: func(center types.Pointf, radius float32, visit func(*Object) bool) {
			i := queries
			queries++
			if i >= len(targets) {
				t.Fatalf("unexpected query %d", i)
			}
			if center.X != wantCenters[i] || math.Float32bits(radius) != wantRadii[i] {
				t.Errorf("query %d center = %v, radius bits = %08X", i, center, math.Float32bits(radius))
			}
			visit(targets[i])
		},
		IsEnemy: func(_, _ *Object) bool { return true },
		CanInteract: func(_, target *Object) bool {
			if target == targets[4] {
				target.WorldPosition.X = 12
			}
			return true
		},
	}
	record := &DurSpell{Caster: caster}
	if got := chainLightningBuildTargets52F8A0(record, 10, 5, rt); got != targets || queries != len(targets) {
		t.Fatalf("targets = %v, want %v, queries = %d", got, targets, queries)
	}
}

func TestChainLightningFallback52FA66UsesLiveCaster(t *testing.T) {
	caster := &Object{ObjClass: object.ClassPlayer}
	cursor := &Object{}
	caster.UpdateData = unsafe.Pointer(&PlayerUpdateData{CursorTarget: cursor})
	replacement := &Object{WorldPosition: types.Ptf(5, 0)}
	candidate := &Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(12, 0)}
	record := &DurSpell{Caster: caster}
	rt := SpellChainLightningRuntime52F820{
		IsEnemy: func(owner, target *Object) bool {
			if owner != caster {
				t.Fatalf("enemy check owner = %p, want %p", owner, caster)
			}
			if target == cursor {
				record.Caster = replacement
				return false
			}
			return true
		},
		ObjectsInCircle: func(_ types.Pointf, _ float32, visit func(*Object) bool) {
			visit(candidate)
		},
		CanInteract: func(source, target *Object) bool {
			return source == replacement && target == candidate
		},
	}
	if got := chainLightningBuildTargets52F8A0(record, 10, 1, rt)[0]; got != candidate {
		t.Fatalf("selected %p, want %p", got, candidate)
	}
}

func TestSpellChainLightningTrap52F8A0DamagesVisibleTargets(t *testing.T) {
	w := newChainLightningTestWorld52F820()
	w.object("target", object.ClassMonster, 20, 0)
	w.object("outside", object.ClassMonster, 300, 0)
	record := &DurSpell{Spell: 43, GlyphCastMode: 1, CastOrigin: types.Ptf(0, 0)}
	if got := SpellChainLightningUpdate52F8A0(record, w.runtime()); got != 1 {
		t.Fatalf("trap update = %d", got)
	}
	want := []string{"damage:target:5", "fx:129:20,0", "audio:78:target"}
	if !reflect.DeepEqual(w.events, want) {
		t.Fatalf("events = %v, want %v", w.events, want)
	}
}
