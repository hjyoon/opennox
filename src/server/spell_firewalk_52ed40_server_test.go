package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/types"
)

func TestSpellFirewalkUpdate52ED40NativeWidthAndMovement(t *testing.T) {
	s := &Server{}
	s.Rand.Logic = prand.New(0)
	target := &Object{WorldPosition: types.Ptf(30, 40)}
	target.Shape.Circle.Radius = 2
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(target)) <= 0xffffffff {
		t.Fatal("expected target above 4 GiB")
	}
	record := &DurSpell{Target: target, StartFrame: 100, InitializationMarker: 100, Level: 4}
	record.CastOrigin.X = math.Float32frombits(0x3fdccccc) // PE32's false target pointer.
	var flames []types.Pointf
	runtime := SpellFirewalkRuntime52ED40{SpawnFlame: func(kind int, position types.Pointf) {
		if kind < 0 || kind > 2 {
			t.Fatalf("flame kind = %d", kind)
		}
		flames = append(flames, position)
	}}
	if got := s.SpellFirewalkUpdate52ED40(record, runtime); got != 0 {
		t.Fatalf("first update = %d", got)
	}
	if record.InitializationMarker != 101 || math.Float32frombits(uint32(record.EffectData0)) != 30 ||
		math.Float32frombits(uint32(record.EffectData1)) != 40 || record.EffectData2 != math.Float32bits(30) ||
		record.EffectData3 != math.Float32bits(40) || len(flames) != 0 {
		t.Fatalf("first tick state = frame %d, previous (%g,%g), anchor (%g,%g), flames %v",
			record.InitializationMarker, math.Float32frombits(uint32(record.EffectData0)), math.Float32frombits(uint32(record.EffectData1)),
			math.Float32frombits(record.EffectData2), math.Float32frombits(record.EffectData3), flames)
	}
	target.WorldPosition = types.Ptf(70, 80)
	if got := s.SpellFirewalkUpdate52ED40(record, runtime); got != 0 {
		t.Fatalf("second update = %d", got)
	}
	target.WorldPosition = types.Ptf(110, 120)
	if got := s.SpellFirewalkUpdate52ED40(record, runtime); got != 0 {
		t.Fatalf("third update = %d", got)
	}
	if len(flames) != 4 || flames[0] != (types.Ptf(30, 40)) || flames[1] != (types.Ptf(30, 40)) ||
		flames[2] != (types.Ptf(70, 80)) || flames[3] != (types.Ptf(50, 60)) {
		t.Fatalf("flame positions = %v", flames)
	}
	if math.Float32frombits(uint32(record.EffectData0)) != 110 || math.Float32frombits(uint32(record.EffectData1)) != 120 ||
		math.Float32frombits(record.EffectData2) != 70 || math.Float32frombits(record.EffectData3) != 80 {
		t.Fatalf("final position state = previous (%g,%g), anchor (%g,%g)",
			math.Float32frombits(uint32(record.EffectData0)), math.Float32frombits(uint32(record.EffectData1)),
			math.Float32frombits(record.EffectData2), math.Float32frombits(record.EffectData3))
	}
}

func TestSpellFirewalkUpdate52ED40StopsWithoutTargetOrWithDestroyedTarget(t *testing.T) {
	s := &Server{}
	record := &DurSpell{StartFrame: 7, InitializationMarker: 7}
	if got := s.SpellFirewalkUpdate52ED40(record, SpellFirewalkRuntime52ED40{}); got != 1 {
		t.Fatalf("nil target update = %d", got)
	}
	record.Target = &Object{ObjFlags: object.Flags(0x8020)}
	if got := s.SpellFirewalkUpdate52ED40(record, SpellFirewalkRuntime52ED40{}); got != 1 {
		t.Fatalf("destroyed target update = %d", got)
	}
	if record.InitializationMarker != 7 {
		t.Fatalf("stopped callback changed frame to %d", record.InitializationMarker)
	}
}

func TestSpellFirewalkUpdate52ED40RadiusThreshold(t *testing.T) {
	s := &Server{}
	target := &Object{WorldPosition: types.Ptf(12, 16)}
	target.Shape.Circle.Radius = 5
	record := &DurSpell{Target: target, StartFrame: 1, InitializationMarker: 2,
		EffectData0: int32(math.Float32bits(0)), EffectData1: uintptr(math.Float32bits(0))}
	if got := s.SpellFirewalkUpdate52ED40(record, SpellFirewalkRuntime52ED40{}); got != 0 {
		t.Fatalf("at threshold update = %d", got)
	}
	if record.EffectData0 != 0 || record.EffectData1 != 0 {
		t.Fatal("below-threshold update advanced the flame position")
	}
}
