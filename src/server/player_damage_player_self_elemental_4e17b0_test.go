package server

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/opennox/libs/object"
)

// Script Damage/DoDamage supplies the initialized player as both source
// and weapon. Signed nonpositive rows exercise the direct callback ABI;
// public DoDamage rejects those amounts. DefaultDamage/wear are declared
// original boundaries here, and native HP is checked separately.
func TestPlayerDamagePlayerSelfElementalMatchesGAMEEXE4E17B0(t *testing.T) {
	data, err := readOriginalNonItemStartupFixture4E17B0("testdata/player_damage_player_self_elemental_4e17b0.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		OriginalSHA string `json:"original_sha256"`
		Rows        []struct {
			Player  bool              `json:"player"`
			Type    object.DamageType `json:"damage_type"`
			Raw     int32             `json:"raw"`
			Forward uint32            `json:"forward_damage"`
			Marker  uint32            `json:"marker"`
			Kind    uint32            `json:"marker_type"`
			Carry   uint32            `json:"carry_bits"`
			Wear    []uint32          `json:"wear"`
			Return  int               `json:"return"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.OriginalSHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Rows) != 64 {
		t.Fatal("unexpected original initialized-player source fixture")
	}
	for _, row := range fixture.Rows {
		t.Run(fmt.Sprintf("player-%t/type-%d/raw-%d", row.Player, row.Type, row.Raw), func(t *testing.T) {
			v := damageMeleeUnitFixture4E17B0(t, row.Player)
			armor := damageMeleeArmorFixture4E17B0(v, .5, .25)
			attacker := damageMeleeUnitFixture4E17B0(t, true)
			attacker.UpdateDataPlayer().Player.PlayerUnit = attacker
			if row.Player {
				v.UpdateDataPlayer().LastHitKind, v.UpdateDataPlayer().LastHitCode = 99, 77
			} else {
				v.UpdateDataMonster().LastHitKind, v.UpdateDataMonster().LastHitCode = 99, 77
			}
			r := damageMeleeRuntimeFixture4E17B0(t)
			damageMeleeArmorRuntime4E17B0(&r, armor, .5)
			r.CoopMode = func() bool { return false }
			r.IsEnemy = func(*Object, *Object) bool { return true }
			r.QuestMode = func() bool { return false }
			r.GodMode = func() bool { return false }
			r.GameplayFlag1 = func() bool { return true }
			r.FireProtection = func(*Object) float64 { return 0 }
			r.ElectricArmorScale = func(*Object) float32 { return 1 }
			r.BuffOff = func(*Object, EnchantID) {}
			r.PlayerSetState = func(*Object, PlayerState) bool { return true }
			calls, forward, wear := 0, int32(123456), int32(0)
			r.DefaultDamage = func(target, a, w *Object, d int32, k object.DamageType) bool {
				if target != v || a != attacker || w != attacker || k != row.Type {
					t.Fatal("player-source DefaultDamage arguments")
				}
				calls++
				forward = d
				return true
			}
			r.DamageClear = func(target *Object, d int32) {
				if target != v {
					t.Fatal("wrong HP target")
				}
				calls++
				forward = d
			}
			r.DamageArmor = func(item, a, w *Object, d int32, k object.DamageType) bool {
				if item != armor || a != attacker || w != attacker || k != row.Type {
					t.Fatal("player-source armor arguments")
				}
				wear += d
				return true
			}
			reason := ""
			r.Unsupported = func(s string, _, _, _ *Object, _ int32, _ object.DamageType) { reason = s }
			h, ok := PlayerDamageNative4E17B0(v, attacker, attacker, row.Raw, row.Type, r)
			marker, kind, carry := damageMeleeMarker4E17B0(v)
			wantWear := int32(0)
			if len(row.Wear) != 0 {
				wantWear = max(int32(row.Wear[0]), 0)
			}
			wantDamage, wantCarry := int32(row.Forward), row.Carry
			if row.Type == object.DamageExplosion {
				original := physicalOriginal4E17B0(t, row.Type, row.Player, row.Raw, .5, .25, false, 1)
				wantDamage, wantCarry, wantWear = original.Damage, original.Carry, max(original.Armor, 0)
			}
			if !h || ok != (row.Return != 0) || calls != 1 || forward != wantDamage || marker != row.Marker || kind != row.Kind || math.Float32bits(carry) != wantCarry || wear != wantWear || reason != "" {
				t.Fatalf("handled/result=%t/%t forward=%d/%d calls=%d marker=%d/%d carry=%g/%g wear=%d/%d reason=%s", h, ok, forward, wantDamage, calls, marker, kind, carry, math.Float32frombits(wantCarry), wear, wantWear, reason)
			}
		})
	}
}
