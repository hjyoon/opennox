package server

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestPlayerDamageNative4E17B0MissileExplosionShieldMarker(t *testing.T) {
	for _, splash := range []bool{false, true} {
		t.Run(fmt.Sprintf("splash-%t", splash), func(t *testing.T) {
			target, source, weapon, missile := damageExplosionFixture4E17B0(t, false, true, splash)
			ud := target.UpdateDataPlayer()
			ud.LastHitKind, ud.LastHitCode, ud.DamageCarryBits = 99, 77, math.Float32bits(0.4)
			ud.State, ud.Player.ArmorEquip = PlayerState16, 0x1000000
			shield := &Object{ObjClass: object.ClassArmor, ObjSubClass: 2, ObjFlags: object.FlagEquipped, HealthData: &HealthData{Cur: 10},
				Damage: unsafe.Pointer(new(byte)), InitData: unsafe.Pointer(&ModifierInitData{}), UpdateData: unsafe.Pointer(damageArmorCarryFixture4E17B0(0))}
			target.InvFirstItem = shield
			r := damageFlameRuntime4E17B0(t, 0)
			damageMeleeArmorRuntime4E17B0(&r, shield, 0.25)
			r.BlockDirection = func(got *Object, p types.Pointf) bool { return got == target && p == missile.PreviousPosition }
			r.BlockSourceExcluded = func(*Object) bool { return false }
			r.ProjectileReflect = func(got, owner *Object) {
				if got != missile || owner != target {
					t.Fatal("wrong blocked projectile")
				}
			}
			r.ClearOwner = func(got *Object) { got.ObjOwner = nil }
			r.SetOwner = func(owner, got *Object) { got.ObjOwner = owner }
			wantMarker, wantKind := uint32(1), uint32(missile.TypeInd)
			if splash {
				wantMarker, wantKind = 0, 77
			}
			r.Audio = func(id int, got *Object) {
				if id != 878 || got != target || ud.LastHitKind != wantMarker || ud.LastHitCode != wantKind {
					t.Fatal("shield attribution/audio order")
				}
			}
			r.BlockDamagePercent = func() float64 { return 0.5 }
			r.CanDamageBlockItem = func(got *Object) bool { return got == shield }
			r.PlayerSetState = func(*Object, PlayerState) bool { t.Fatal("intact shield changed state"); return false }
			r.DamageBlockItem = func(got, owner, s, w *Object, amount float32, typ object.DamageType) bool {
				if got != shield || owner != target || s != source || w != missile || amount != 4.5 || typ != object.DamageExplosion {
					t.Fatal("wrong shield wear arguments")
				}
				shield.HealthData.Cur -= 4
				return true
			}
			if h, result := PlayerDamageNative4E17B0(target, source, weapon, 9, object.DamageExplosion, r); !h || result || target.HealthData.Cur != 200 ||
				shield.HealthData.Cur != 6 || target.DamageSource != nil || ud.LastHitKind != wantMarker || ud.LastHitCode != wantKind || ud.DamageCarryBits != math.Float32bits(0.4) {
				t.Fatal("shield block reached EXPLOSION HP/armor/carry pass")
			}
		})
	}
}
