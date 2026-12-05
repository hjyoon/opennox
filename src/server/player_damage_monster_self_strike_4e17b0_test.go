package server

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

// GAME.EXE 004E20A8 routes CRUSH through half armor and BLADE/IMPALE/CLAW
// through full armor. Signed and zero inputs still visit carry and markers.
func TestPlayerDamageMonsterSelfStrikeArmor4E17B0(t *testing.T) {
	for _, typ := range []object.DamageType{object.DamageBlade, object.DamageCrush, object.DamageImpale, object.DamageClaw} {
		for _, armor := range []float32{0, 0.25, 1} {
			for _, raw := range []int32{-3, 0, 1, 5, 40} {
				for _, mode := range []string{"normal", "quest", "god"} {
					t.Run(fmt.Sprintf("type-%d/armor-%g/raw-%d/%s", typ, armor, raw, mode), func(t *testing.T) {
						v, a := monsterImpactTarget4E17B0(t, "player"), monsterImpactTarget4E17B0(t, "monster")
						ud := v.UpdateDataPlayer()
						ud.ArmorAbsorptionBits, ud.DamageCarryBits = math.Float32bits(armor), math.Float32bits(0.125)
						ud.LastHitKind, ud.LastHitCode = 99, 77
						scale := float32(1)
						if mode == "quest" {
							scale = .5
						}
						original := selfStrikeOriginal4E17B0(t, false, true, typ, raw, armor, .125, mode == "quest", scale)
						amount := original.Damage
						r := damageMeleeRuntimeFixture4E17B0(t)
						var events []string
						r.BlockSourceExcluded = func(attack *Object) bool {
							if attack != a || ud.LastHitKind != 0 || ud.LastHitCode != 77 {
								t.Fatal("self-weapon prefix marker")
							}
							events = append(events, "exclude")
							return false
						}
						r.BlockDirection = func(*Object, types.Pointf) bool { events = append(events, "facing"); return false }
						r.GodMode = func() bool {
							if ud.LastHitKind != 2 || ud.LastHitCode != uint32(typ) || ud.DamageCarryBits != original.Carry {
								t.Fatal("God before cached marker/live carry")
							}
							events = append(events, "god")
							return mode == "god"
						}
						r.QuestMode = func() bool { events = append(events, "quest"); return mode == "quest" }
						r.QuestDamageScale = func() float32 { events = append(events, "scale"); return 0.5 }
						r.DefaultDamage = func(target, source, weapon *Object, damage int32, dt object.DamageType) bool {
							if target != v || source != a || weapon != a || damage != amount || dt != typ {
								t.Fatalf("native tail arguments: %d want %d", damage, amount)
							}
							events = append(events, "default")
							return true
						}
						if h, result := PlayerDamageNative4E17B0(v, a, a, raw, typ, r); !h || !result {
							t.Fatal("monster self-strike rejected")
						}
						want := []string{"exclude", "facing", "god"}
						if mode != "god" {
							want = append(want, "quest")
							if mode == "quest" {
								want = append(want, "scale")
							}
							want = append(want, "default")
						}
						if !slices.Equal(events, want) {
							t.Fatalf("events=%v want=%v", events, want)
						}
					})
				}
			}
		}
	}
}

func TestPlayerDamageMonsterSelfStrikeCachedPrefix4E17B0(t *testing.T) {
	for _, typ := range []object.DamageType{object.DamageCrush, object.DamageImpale, object.DamageClaw} {
		t.Run(fmt.Sprint(typ), func(t *testing.T) {
			v, a := monsterImpactTarget4E17B0(t, "player"), monsterImpactTarget4E17B0(t, "monster")
			cached := v.UpdateDataPlayer()
			armor := damageMeleeArmorFixture4E17B0(v, 0.25, 0.125)
			live := &PlayerUpdateData{Player: &Player{}, DamageCarryBits: math.Float32bits(0.5), ArmorAbsorptionBits: math.Float32bits(1), LastHitKind: 55}
			cached.LastHitKind, cached.LastHitCode = 99, 77
			r := damageMeleeRuntimeFixture4E17B0(t)
			damageMeleeArmorRuntime4E17B0(&r, armor, 0.25)
			pos := a.PreviousPosition
			r.BlockSourceExcluded = func(*Object) bool {
				if cached.LastHitKind != 0 {
					t.Fatal("entry marker not cleared")
				}
				v.UpdateData, a.PreviousPosition = unsafe.Pointer(live), types.Ptf(-100, 99)
				return false
			}
			r.BlockDirection = func(_ *Object, p types.Pointf) bool {
				if p != pos {
					t.Fatal("lost position snapshot")
				}
				return false
			}
			original := selfStrikeOriginal4E17B0(t, false, true, typ, 5, .25, .5, false, 1)
			amount, carry := original.Damage, math.Float32frombits(original.Carry)
			r.DefaultDamage = func(_, source, weapon *Object, damage int32, dt object.DamageType) bool {
				if source != a || weapon != a || damage != amount || dt != typ || cached.LastHitKind != 2 || cached.LastHitCode != uint32(typ) || live.DamageCarryBits != math.Float32bits(carry) {
					t.Fatal("cached armor/marker vs live carry")
				}
				return true
			}
			if h, result := PlayerDamageNative4E17B0(v, a, a, 5, typ, r); !h || !result {
				t.Fatal("cached self-strike rejected")
			}
			wantWear, wantItemCarryBits := itemDurabilityHistoricalExpected(t, float32(5-amount)*0.25, 0.4)
			if live.LastHitKind != 55 || cached.DamageCarryBits != math.Float32bits(0.125) || armor.HealthData.Cur != uint16(25-wantWear) || armor.UpdateDataWeaponArmor().DurabilityCarryBits != wantItemCarryBits {
				t.Fatal("wrong record mutated")
			}
		})
	}
}

func TestPlayerDamageMonsterSelfStrikeRealHPTail4E17B0(t *testing.T) {
	for _, typ := range []object.DamageType{object.DamageBlade, object.DamageCrush, object.DamageImpale, object.DamageDrain, object.DamageClaw} {
		v, a := monsterImpactTarget4E17B0(t, "player"), monsterImpactTarget4E17B0(t, "monster")
		r := damageMeleeRuntimeFixture4E17B0(t)
		if h, result := PlayerDamageNative4E17B0(v, a, a, 10, typ, r); !h || !result || v.HealthData.Cur != 190 || v.DamageSource != a || v.DamageType != uint32(typ) || a.UpdateDataMonster().PendingHitFrame != 1400 {
			t.Fatalf("real native HP tail rejected type %d: HP=%d", typ, v.HealthData.Cur)
		}
	}
}

func TestPlayerDamageMonsterSelfStrikeDrainRaw4E17B0(t *testing.T) {
	for _, raw := range []int32{-3, 0, 1, 5, 40} {
		for _, mode := range []string{"normal", "quest", "god"} {
			t.Run(fmt.Sprintf("raw-%d/%s", raw, mode), func(t *testing.T) {
				v, a := monsterImpactTarget4E17B0(t, "player"), monsterImpactTarget4E17B0(t, "monster")
				ud := v.UpdateDataPlayer()
				armor := damageMeleeArmorFixture4E17B0(v, 1, 0.125)
				ud.LastHitKind, ud.LastHitCode = 99, 77
				r := damageMeleeRuntimeFixture4E17B0(t)
				r.BlockDirection = func(*Object, types.Pointf) bool { return false }
				r.GodMode = func() bool { return mode == "god" }
				r.QuestMode = func() bool { return mode == "quest" }
				r.QuestDamageScale = func() float32 { return 0.5 }
				called := false
				r.DefaultDamage = func(target, source, weapon *Object, d int32, typ object.DamageType) bool {
					scale := float32(1)
					if mode == "quest" {
						scale = .5
					}
					want := selfStrikeOriginal4E17B0(t, false, true, object.DamageDrain, raw, 1, .125, mode == "quest", scale).Damage
					if target != v || source != a || weapon != a || typ != object.DamageDrain || d != want {
						t.Fatalf("DRAIN default damage = %d, want %d", d, want)
					}
					called = true
					return true
				}
				if h, result := PlayerDamageNative4E17B0(v, a, a, raw, object.DamageDrain, r); !h || !result {
					t.Fatal("DRAIN rejected")
				}
				if called != (mode != "god") || ud.DamageCarryBits != math.Float32bits(0.125) || armor.HealthData.Cur != 25 || ud.LastHitKind != 2 || ud.LastHitCode != 4 {
					t.Fatal("DRAIN changed armor/carry or skipped original marker/God ordering")
				}
			})
		}
	}
}
