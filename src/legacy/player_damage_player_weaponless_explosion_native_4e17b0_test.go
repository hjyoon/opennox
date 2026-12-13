//go:build cgo

package legacy

import (
	"math"
	"runtime"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestPlayerDamagePlayerWeaponlessExplosionNativeCallback4E17B0(t *testing.T) {
	_ = npcReflectLegacyServer4E17B0(t)
	oldState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool {
		t.Fatal("small weapon-less EXPLOSION requested hurt state")
		return false
	}
	t.Cleanup(func() { Nox_xxx_playerSetState_4FA020 = oldState })
	for _, kind := range []string{"none", "npc", "self"} {
		t.Run(kind, func(t *testing.T) {
			var pin runtime.Pinner
			defer pin.Unpin()
			npc, target := npcReflectLegacyObjects4E17B0(t, &pin)
			npc.Buffs = 0
			target.Damage = playerDamageMeleeCallbackNative4E17B0()
			ud := target.UpdateDataPlayer()
			ud.LastHitKind, ud.LastHitCode, ud.DamageCarryBits, ud.ArmorAbsorptionBits = 99, 77, math.Float32bits(0.25), math.Float32bits(0.5)
			var source *server.Object
			if kind == "npc" {
				source = npc
			}
			if kind == "self" {
				source = target
			}
			wantPos := types.Pointf{}
			if source != nil {
				source.PreviousPosition = types.Ptf(23, 9)
				wantPos = source.PreviousPosition
			}
			wantHealth := []uint16{196, 191, 187}
			for hit, wantHP := range wantHealth {
				wantCarry := float32(0.75)
				if hit == 1 {
					wantCarry = 0.25
				}
				if !objectDamageDispatchCallNative(target, source, nil, 9, object.DamageExplosion) || target.HealthData.Cur != wantHP ||
					target.PendingSyncMask != math.MaxUint32 || target.DamageSource != source || target.DamageOrigin != wantPos || target.DamageType != 7 || target.DamageFrame != 1400 ||
					ud.LastHitKind != 2 || ud.LastHitCode != 7 || ud.DamageCarryBits != math.Float32bits(wantCarry) || ud.ArmorAbsorptionBits != math.Float32bits(0.5) {
					t.Fatalf("C->PlayerDamage weapon-less EXPLOSION hit=%d HP=%d sync=%x source=%p marker=%d/%d carry=%#x",
						hit, target.HealthData.Cur, target.PendingSyncMask, target.DamageSource, ud.LastHitKind, ud.LastHitCode, ud.DamageCarryBits)
				}
			}
			t.Logf("C->PlayerDamage->DefaultDamage->UnitSetHP: target=%p source=%p HP=200->%d->%d->%d; live fractional carry", target, source, wantHealth[0], wantHealth[1], wantHealth[2])
			runtime.KeepAlive(target)
			runtime.KeepAlive(npc)
		})
	}
}
