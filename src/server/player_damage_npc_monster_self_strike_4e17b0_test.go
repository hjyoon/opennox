package server

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

var npcMonsterSelfStrikeTypes4E17B0 = []object.DamageType{
	object.DamageBlade, object.DamageCrush, object.DamageImpale,
	object.DamageDrain, object.DamageBite, object.DamageClaw,
}

func TestPlayerDamageNPCMonsterSelfStrikeArmor4E17B0(t *testing.T) {
	for _, typ := range npcMonsterSelfStrikeTypes4E17B0 {
		for _, absorption := range []float32{0, 0.25, 1} {
			for _, raw := range []int32{-3, 0, 5, 40} {
				for _, mode := range []string{"normal", "quest", "god"} {
					t.Run(fmt.Sprintf("type-%d/armor-%g/raw-%d/%s", typ, absorption, raw, mode), func(t *testing.T) {
						v, a := monsterImpactTarget4E17B0(t, "NPC"), monsterImpactTarget4E17B0(t, "monster")
						ud := v.UpdateDataMonster()
						ud.ArmorAbsorptionBits, ud.DamageCarryBits = math.Float32bits(absorption), math.Float32bits(0.125)
						ud.LastHitKind, ud.LastHitCode = 99, 77
						r := damageMeleeRuntimeFixture4E17B0(t)
						var events []string
						r.BlockSourceExcluded = func(attack *Object) bool {
							if attack != a || ud.LastHitKind != 0 || ud.LastHitCode != 77 {
								t.Fatal("NPC self-strike marker must clear before exclusions")
							}
							events = append(events, "exclude")
							return false
						}
						r.BlockDirection = func(*Object, types.Pointf) bool { events = append(events, "facing"); return false }
						scale := float32(1)
						if mode == "quest" {
							scale = .5
						}
						original := selfStrikeOriginal4E17B0(t, false, false, typ, raw, absorption, .125, mode == "quest", scale)
						effective, carry := original.Damage, math.Float32frombits(original.Carry)
						r.GodMode = func() bool {
							if ud.LastHitKind != 2 || ud.LastHitCode != uint32(typ) || ud.DamageCarryBits != math.Float32bits(carry) {
								t.Fatal("NPC carry/marker precede the player-only GodMode gate")
							}
							events = append(events, "god")
							return mode == "god"
						}
						r.QuestMode = func() bool { events = append(events, "quest"); return mode == "quest" }
						r.QuestDamageScale = func() float32 { events = append(events, "scale"); return 0.5 }
						r.DefaultDamage = func(target, source, weapon *Object, amount int32, kind object.DamageType) bool {
							if target != v || source != a || weapon != a || amount != effective || kind != typ {
								t.Fatalf("NPC default type=%d amount=%d want=%d", kind, amount, effective)
							}
							events = append(events, "default")
							return true
						}
						if h, result := PlayerDamageNative4E17B0(v, a, a, raw, typ, r); !h || !result {
							t.Fatal("NPC self-strike rejected")
						}
						want := []string{"exclude", "facing", "god", "quest"}
						if mode == "quest" {
							want = append(want, "scale")
						}
						want = append(want, "default")
						if !slices.Equal(events, want) || v.HealthData.Cur != 200 {
							t.Fatalf("events=%v want=%v", events, want)
						}
					})
				}
			}
		}
	}
}

func TestPlayerDamageNPCMonsterSelfStrikeCachedPrefix4E17B0(t *testing.T) {
	for _, typ := range npcMonsterSelfStrikeTypes4E17B0 {
		for _, replace := range []bool{false, true} {
			t.Run(fmt.Sprintf("type-%d/replace-%t", typ, replace), func(t *testing.T) {
				v, a := monsterImpactTarget4E17B0(t, "NPC"), monsterImpactTarget4E17B0(t, "monster")
				cached, live := v.UpdateDataMonster(), v.UpdateDataMonster()
				cached.LastHitKind, cached.LastHitCode = 99, 77
				armor := damageMeleeArmorFixture4E17B0(v, 0.25, 0.125)
				r := damageMeleeRuntimeFixture4E17B0(t)
				damageMeleeArmorRuntime4E17B0(&r, armor, 0.875)
				pos := a.PreviousPosition
				exclusions, directions, wear, armorLookups := 0, 0, 0, 0
				r.ItemArmorValue = func(*Object) float32 { armorLookups++; return 0.875 }
				original := selfStrikeOriginal4E17B0(t, false, false, typ, 5, .25, .5, false, 1)
				effective, carry := original.Damage, math.Float32frombits(original.Carry)
				r.BlockSourceExcluded = func(*Object) bool {
					if cached.LastHitKind != 0 || cached.LastHitCode != 77 {
						t.Fatal("self-weapon must not be attributed as a separate projectile")
					}
					if replace {
						live = &MonsterUpdateData{LastHitKind: 55}
						v.UpdateData = unsafe.Pointer(live)
					}
					live.ArmorAbsorptionBits, live.DamageCarryBits = math.Float32bits(0.875), math.Float32bits(0.5)
					a.PreviousPosition = types.Ptf(-100, 99)
					exclusions++
					return false
				}
				r.BlockDirection = func(_ *Object, p types.Pointf) bool {
					if p != pos || cached.LastHitKind != 0 {
						t.Fatal("NPC PrevPos must be snapshotted before callbacks")
					}
					directions++
					return false
				}
				r.DamageArmor = func(_, source, weapon *Object, amount int32, kind object.DamageType) bool {
					if source != a || weapon != a || amount != 5-effective || kind != typ || cached.LastHitKind != 0 || live.DamageCarryBits != math.Float32bits(carry) || typ == object.DamageDrain {
						t.Fatal("NPC live carry/armor wear ordering")
					}
					wear++
					return true
				}
				r.DefaultDamage = func(_, source, weapon *Object, amount int32, _ object.DamageType) bool {
					if source != a || weapon != a || amount != effective || cached.LastHitKind != 2 || cached.LastHitCode != uint32(typ) {
						t.Fatal("NPC cached absorption/marker tail")
					}
					return true
				}
				wantWear, wantLookups := 1, 1
				if typ == object.DamageDrain || effective == 5 {
					wantWear = 0
				}
				if typ == object.DamageDrain {
					wantLookups = 0
				}
				if h, result := PlayerDamageNative4E17B0(v, a, a, 5, typ, r); !h || !result || exclusions != 1 || directions != 1 || wear != wantWear || armorLookups != wantLookups || live.DamageCarryBits != math.Float32bits(carry) || (replace && (live.LastHitKind != 55 || cached.DamageCarryBits != math.Float32bits(0.125))) {
					t.Fatalf("NPC cached/live contract: exclusions=%d directions=%d wear=%d", exclusions, directions, wear)
				}
			})
		}
	}
}

func TestPlayerDamageNPCMonsterSelfStrikeDefense4E17B0(t *testing.T) {
	for _, typ := range npcMonsterSelfStrikeTypes4E17B0 {
		for _, equipment := range []string{"shield", "sword", "staff"} {
			for _, front := range []bool{false, true} {
				for _, excluded := range []bool{false, true} {
					t.Run(fmt.Sprintf("type-%d/%s/front-%t/excluded-%t", typ, equipment, front, excluded), func(t *testing.T) {
						v, a := monsterImpactTarget4E17B0(t, "NPC"), monsterImpactTarget4E17B0(t, "monster")
						ud := v.UpdateDataMonster()
						ud.LastHitKind, ud.LastHitCode = 99, 77
						mask, sound := uint32(2), 878
						if equipment == "shield" {
							ud.ArmorEquipFlags = 0x1000000
							ud.AIStack[0].Action = uint32(ai.ACTION_BLOCK_ATTACK)
						} else if equipment == "sword" {
							ud.WeaponEquipFlags, mask, sound = 0x400, 0x400, 890
						} else {
							ud.WeaponEquipFlags, mask, sound = 0x8000, 0x8000, 894
						}
						item := &Object{ObjSubClass: object.SubClass(mask), ObjFlags: object.FlagEquipped, HealthData: &HealthData{Cur: 20, Max: 20}}
						v.InvFirstItem = item
						r := damageMeleeRuntimeFixture4E17B0(t)
						r.BlockSourceExcluded = func(*Object) bool { return excluded }
						r.BlockDirection = func(*Object, types.Pointf) bool {
							if excluded {
								t.Fatal("excluded strike reached facing test")
							}
							return front
						}
						var events []string
						r.Audio = func(id int, _ *Object) {
							if id != sound || ud.LastHitKind != 0 {
								t.Fatal("NPC block audio/marker")
							}
							events = append(events, "audio")
						}
						r.Melee.MonsterBlockAction = func(*Object) { events = append(events, "action") }
						r.BlockDamagePercent = func() float64 { events = append(events, "percent"); return 0.25 }
						r.CanDamageBlockItem = func(*Object) bool { return true }
						r.Melee.CanDamageBlockWeapon = r.CanDamageBlockItem
						wear := func(selected, owner, attacker, attack *Object, amount float32, kind object.DamageType) bool {
							if selected != item || owner != v || attacker != a || attack != a || amount != 10 || kind != typ || ud.LastHitKind != 0 {
								t.Fatal("NPC block durability identity")
							}
							events = append(events, "wear")
							return true
						}
						r.DamageBlockItem, r.Melee.DamageBlockWeapon = wear, wear
						blocked := front && !excluded && (equipment == "shield" || typ == object.DamageBlade)
						r.DefaultDamage = func(_, source, weapon *Object, amount int32, _ object.DamageType) bool {
							if blocked || source != a || weapon != a || amount != 40 || ud.LastHitKind != 2 || ud.LastHitCode != uint32(typ) {
								t.Fatal("NPC unblocked tail")
							}
							events = append(events, "default")
							return true
						}
						if h, result := PlayerDamageNative4E17B0(v, a, a, 40, typ, r); !h || result == blocked {
							t.Fatalf("NPC defense=%t/%t blocked=%t", h, result, blocked)
						}
						want := []string{"default"}
						if blocked {
							want = []string{"audio"}
							if equipment != "shield" {
								want = append(want, "action")
							}
							want = append(want, "percent", "wear")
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

func TestPlayerDamageNPCMonsterSelfStrikeActualHP4E17B0(t *testing.T) {
	for _, typ := range npcMonsterSelfStrikeTypes4E17B0 {
		for _, absorption := range []float32{0, 0.25} {
			t.Run(fmt.Sprintf("type-%d/armor-%g", typ, absorption), func(t *testing.T) {
				v, a := monsterImpactTarget4E17B0(t, "NPC"), monsterImpactTarget4E17B0(t, "monster")
				v.UpdateDataMonster().ArmorAbsorptionBits = math.Float32bits(absorption)
				r := damageMeleeRuntimeFixture4E17B0(t)
				effective := selfStrikeOriginal4E17B0(t, false, false, typ, 10, absorption, 0, false, 1).Damage
				if h, result := PlayerDamageNative4E17B0(v, a, a, 10, typ, r); !h || !result {
					t.Fatal("NPC actual HP path rejected")
				}
				ud := v.UpdateDataMonster()
				if v.HealthData.Cur != uint16(200-effective) || ud.LastHitKind != 2 || ud.LastHitCode != uint32(typ) || !ud.StatusFlags.Has(object.MonStatusInjured) || v.DamageSource != a || v.DamageFrame != 1400 || a.UpdateDataMonster().PendingHitFrame != 1400 {
					t.Fatalf("NPC HP/Injured/attribution: type=%d HP=%d want=%d", typ, v.HealthData.Cur, 200-effective)
				}
			})
		}
	}
}
