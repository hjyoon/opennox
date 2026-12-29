package opennox

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestEnergyBoltGlyphDamageUsesSavedReceiver(t *testing.T) {
	s := newSpellBalanceTestServer(t, "LightningRange: 10\n")
	s.spells.duration.Init(s)
	rt := s.spells.duration.energyBoltRuntime52E820()
	staleCallback, liveCallback := unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte))
	receiver := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(1, 0), Damage: staleCallback}
	target := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(2, 0), Damage: staleCallback}
	source := &server.Object{}
	record := &server.DurSpell{GlyphCastMode: 1}
	calls := 0
	server.RegisterObjectDamageGo(fmt.Sprintf("EnergyBoltGlyphStale/%p", staleCallback), staleCallback,
		func(*server.Object, *server.Object, *server.Object, int32, object.DamageType) bool {
			t.Fatal("the glyph lost the saved receiver or read its callback too early")
			return false
		})
	server.RegisterObjectDamageGo(fmt.Sprintf("EnergyBoltGlyphLive/%p", liveCallback), liveCallback,
		func(victim, attacker, weapon *server.Object, amount int32, kind object.DamageType) bool {
			calls++
			if victim != target || attacker != source || weapon != nil || amount != 37 || kind != object.DamageAirborneElectric {
				t.Fatalf("damage call = (%p, %p, %p, %d, %v)", victim, attacker, weapon, amount, kind)
			}
			return true
		})
	rt.ObjectsInCircle = func(_ types.Pointf, _ float32, visit func(*server.Object) bool) { visit(receiver) }
	readBalance := rt.Balance
	rt.Balance = func(key string) float32 {
		if key != "EnergyBoltGlyphDamage" {
			return readBalance(key)
		}
		if rt.Selection.Target != receiver {
			t.Fatal("damage lookup started before target selection")
		}
		rt.Selection.Target = target
		record.Source = source
		receiver.Damage = liveCallback
		return 37.75
	}
	rt.PointFX = func(uint8, types.Pointf) {}
	rt.Audio = func(uint16, *server.Object) {}
	rt.CastSound = func() uint16 { return 0 }
	if result := server.SpellEnergyBoltUpdate52E850(record, rt); result != 1 || calls != 1 {
		t.Fatalf("glyph = %d, calls to the saved receiver's live callback = %d", result, calls)
	}
}

func TestChannelBalanceUsesStoredValuesBeforeAddingCarry(t *testing.T) {
	s := newSpellBalanceTestServer(t, `EnergyBoltDamage: [1.99999999]
ManaDrainCoeff: [1.99999999]
ManaDrainRange: 100
LightningDamage: 1.99999999
LightningRange: 100
LightningSearchTime: 2.99999999
`)
	s.spells.duration.Init(s)
	s.SetFrame(101)
	caster := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(100, 100)}
	target := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(110, 100)}
	amountBits := math.Float32bits(5e-8)
	const wantCarry = 0x3f7ffffe

	t.Run("Energy Bolt", func(t *testing.T) {
		record := server.DurSpell{Caster: caster, Target: target, CastOrigin: caster.WorldPosition, Level: 1, EffectData0: int32(amountBits)}
		rt := s.spells.duration.energyBoltRuntime52E820()
		rt.CanInteract = func(*server.Object, *server.Object) bool { return true }
		rt.InFront = func(*server.Object, *server.Object) bool { return true }
		rt.StartRay = func(*server.DurSpell) {}
		damage := int32(0)
		rt.Damage = func(_, _, _ *server.Object, amount int32) { damage = amount }
		got := server.SpellEnergyBoltUpdate52E850(&record, rt)
		if got != 0 || damage != 1 || uint32(record.EffectData0) != wantCarry || record.ExpirationFrame != 103 {
			t.Fatalf("result=%d damage=%d carry=%08x expiry=%d", got, damage, record.EffectData0, record.ExpirationFrame)
		}
	})

	t.Run("Drain Mana", func(t *testing.T) {
		data := &server.ObeliskUpdateData{Mana: 10}
		obelisk := &server.Object{ObjClass: object.ClassImmobile, ObjSubClass: object.SubClass(object.OtherVisibleObelisk),
			WorldPosition: target.WorldPosition, UpdateData: unsafe.Pointer(data)}
		record := server.DurSpell{Caster: caster, CastOrigin: caster.WorldPosition, Level: 1, EffectData0: int32(amountBits)}
		rt := s.spells.duration.drainManaRuntime52E210()
		rt.ObjectsInCircle = func(_ types.Pointf, _ float32, visit func(*server.Object) bool) { visit(obelisk) }
		rt.TraceRay = func(types.Pointf, types.Pointf, server.MapTraceFlags) bool { return true }
		rt.QuestMode = func() bool { return false }
		rt.StartRay = func(*server.DurSpell) {}
		received := int32(0)
		rt.AddMana32 = func(_ *server.Object, amount int32) { received = amount }
		got := server.SpellDrainManaUpdate52E210(&record, rt)
		if got != 0 || received != 1 || data.Mana != 9 || uint32(record.EffectData0) != wantCarry {
			t.Fatalf("result=%d received=%d obelisk=%d carry=%08x", got, received, data.Mana, record.EffectData0)
		}
	})

	t.Run("Chain Lightning", func(t *testing.T) {
		record := server.DurSpell{Caster: caster, CastOrigin: caster.WorldPosition, Level: 1, EffectData1: uintptr(amountBits)}
		rt := s.spells.duration.chainLightningRuntime52F820()
		rt.ObjectsInCirclePtr = func(_ *types.Pointf, _ float32, visit func(*server.Object) bool) { visit(target) }
		rt.IsEnemy = func(*server.Object, *server.Object) bool { return true }
		rt.CanInteract = func(*server.Object, *server.Object) bool { return true }
		rt.TraceRay = func(types.Pointf, types.Pointf, server.MapTraceFlags) bool { return true }
		rt.TargetLimit = func(uint32) uint32 { return 1 }
		rt.PrependRay = func(record *server.DurSpell, from, to *server.Object) {
			record.CurrentRayHead = &server.DurSpell{Caster: from, Target: to}
		}
		rt.StartRay = func(*server.DurSpell) {}
		damage := int32(0)
		rt.Damage = func(_, _ *server.Object, amount int32) { damage = amount }
		got := server.SpellChainLightningUpdate52F8A0(&record, rt)
		if got != 0 || damage != 1 || record.EffectData1 != wantCarry || record.ExpirationFrame != 103 {
			t.Fatalf("result=%d damage=%d carry=%08x expiry=%d", got, damage, record.EffectData1, record.ExpirationFrame)
		}
	})
}

func TestManaBombBalanceUsesStoredPowerAndDuration530F90(t *testing.T) {
	s := newSpellBalanceTestServer(t, `ManaBombInitPower: [16777219]
ManaBombDeltaPower: [2.99999999]
ManaBombGlyphDuration: 2.99999999
`)
	s.spells.duration.Init(s)
	s.SetFrame(100)
	rt := s.spells.duration.manaBombRuntime530F90()
	rt.LoadTypeID = func() uint32 { return 1 }
	rt.AllocateCharge = func(uint32) *server.Object { return nil }
	record := server.DurSpell{Level: 1, GlyphCastMode: 1}
	if got := server.SpellManaBombCreate530F90(&record, rt); got != 0 || record.EffectData0 != 16777218 || record.ExpirationFrame != 102 {
		t.Fatalf("creation result=%d damage=%d expiry=%d", got, record.EffectData0, record.ExpirationFrame)
	}
	if got := server.SpellManaBombUpdate5310C0(&record, rt); got != 0 || record.EffectData0 != 16777220 {
		t.Fatalf("growth result=%d damage=%d", got, record.EffectData0)
	}
}
