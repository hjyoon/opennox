package server

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

// C-owned records retain the actual class-zero script caster and separate
// terminal-owner/caster identities. The expected arithmetic is independent of
// the port's rounding helper: frozen unchanged GAME.EXE startup executions
// supply absorption/carry and the positive-only minimum and late Quest scale.
func TestPlayerDamageNPCCasterImpact4E17B0ArmorAndOwners(t *testing.T) {
	for _, owner := range []string{"player-self", "player-owned-NPC", "imaginary-self", "imaginary-owned-NPC", "monster-owner", "proxy-monster", "world-self", "nil"} {
		for _, absorption := range []float32{0, 0.25, 1} {
			for _, raw := range []int32{-3, 0, 1, 5, 8, 33} {
				for _, mode := range []string{"normal", "quest", "god"} {
					t.Run(fmt.Sprintf("%s/armor-%g/raw-%d/%s", owner, absorption, raw, mode), func(t *testing.T) {
						v, a, w := defaultDamageCasterImpactFixture4E0B30(t, owner, "NPC")
						ud := v.UpdateDataMonster()
						ud.ArmorAbsorptionBits, ud.DamageCarryBits = math.Float32bits(absorption), math.Float32bits(0.125)
						ud.LastHitKind, ud.LastHitCode = 99, 77
						v.Buffs |= 1 << playerDamageReflectEnchant4E17B0
						var events []string
						r := damageMeleeRuntimeFixture4E17B0(t)
						r.Frame = func() uint32 { t.Fatal("uninvulnerable NPC IMPACT read frame before DefaultDamage"); return 1400 }
						r.CoopMode = func() bool {
							if ud.LastHitKind != 99 {
								t.Fatal("NPC cached marker cleared before Coop mode")
							}
							events = append(events, "coop")
							return mode != "normal"
						}
						r.BlockSourceExcluded = func(attack *Object) bool {
							if attack != w || ud.LastHitKind != 0 || ud.LastHitCode != 77 {
								t.Fatal("caster marker clear/exclusion identity")
							}
							events = append(events, "exclude")
							return false
						}
						r.BlockDirection = func(target *Object, pos types.Pointf) bool {
							marker, markerType := uint32(0), uint32(77)
							if a != w {
								marker, markerType = 1, uint32(w.TypeInd)
							}
							if target != v || pos != w.PreviousPosition || ud.LastHitKind != marker || ud.LastHitCode != markerType {
								t.Fatal("caster PrevPos/attribution before ordinary facing")
							}
							events = append(events, "facing")
							return false
						}
						wantCarry, effective := originalNPCCasterImpactStartup4E17B0(t, absorption, raw, mode == "quest")
						marker, markerType := uint32(2), uint32(11)
						if a != nil && a != w {
							marker, markerType = 1, uint32(w.TypeInd)
						}
						r.GodMode = func() bool {
							if ud.LastHitKind != marker || ud.LastHitCode != markerType || ud.DamageCarryBits != wantCarry {
								t.Fatal("NPC God query preceded live carry/cached hit marker")
							}
							events = append(events, "god")
							return mode == "god"
						}
						r.QuestMode = func() bool { events = append(events, "quest"); return mode == "quest" }
						r.QuestDamageScale = func() float32 { events = append(events, "scale"); return 0.5 }
						r.DefaultDamage = func(target, source, weapon *Object, amount int32, typ object.DamageType) bool {
							if target != v || source != a || weapon != w || amount != effective || typ != object.DamageImpact {
								t.Fatalf("NPC caster tail amount=%d want=%d", amount, effective)
							}
							events = append(events, "default")
							return true
						}
						r.Audio = func(int, *Object) { t.Fatal("unblocked caster IMPACT used block/Reflect audio") }
						if h, result := PlayerDamageNative4E17B0(v, a, w, raw, object.DamageImpact, r); !h || !result {
							t.Fatalf("NPC caster IMPACT handled/result=%t/%t", h, result)
						}
						want := []string{"coop"}
						if a != nil {
							want = append(want, "exclude", "facing")
						}
						want = append(want, "god", "quest")
						if mode == "quest" {
							want = append(want, "scale")
						}
						want = append(want, "default")
						if !slices.Equal(events, want) || v.HealthData.Cur != 20 {
							t.Fatalf("NPC caster events=%v want=%v HP=%d", events, want, v.HealthData.Cur)
						}
					})
				}
			}
		}
	}
}
