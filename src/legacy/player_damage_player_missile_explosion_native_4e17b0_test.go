//go:build cgo

package legacy

import (
	"fmt"
	"math"
	"runtime"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestPlayerDamagePlayerMissileExplosionNativeCallback4E17B0(t *testing.T) {
	_ = npcReflectLegacyServer4E17B0(t)
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool {
		t.Fatal("below-threshold EXPLOSION requested hurt state")
		return false
	}
	t.Cleanup(func() { Nox_xxx_playerSetState_4FA020 = oldSetState })
	for _, splash := range []bool{false, true} {
		t.Run(fmt.Sprintf("splash-%t", splash), func(t *testing.T) {
			var pin runtime.Pinner
			defer pin.Unpin()
			npc, target := npcReflectLegacyObjects4E17B0(t, &pin)
			npc.Buffs = 0
			target.Damage = playerDamageMeleeCallbackNative4E17B0()
			ud := target.UpdateDataPlayer()
			ud.ArmorAbsorptionBits, ud.DamageCarryBits = math.Float32bits(0.5), math.Float32bits(0.25)
			missile := &server.Object{TypeInd: 697, ObjClass: object.ClassMissile, ObjOwner: npc, PreviousPosition: types.Ptf(23, 9)}
			pin.Pin(missile)
			source, weapon := npc, missile
			raw, wantHP, wantCarry := int32(8), uint16(196), math.Float32bits(0.25)
			if splash {
				source, weapon = missile, nil
				ud.ArmorAbsorptionBits, ud.DamageCarryBits = 0x3e6b851d, 0x3f4cccc0
				raw, wantHP, wantCarry = 7, 194, 0x3e428f20
			}
			wantMarker, wantType := uint32(1), uint32(missile.TypeInd)
			if splash {
				wantMarker, wantType = 2, 7
			}
			if !objectDamageDispatchCallNative(target, source, weapon, raw, object.DamageExplosion) || target.HealthData.Cur != wantHP ||
				target.PendingSyncMask != math.MaxUint32 || target.DamageSource != missile || target.DamageOrigin != missile.PreviousPosition || target.DamageType != 7 || target.DamageFrame != 1400 ||
				ud.LastHitKind != wantMarker || ud.LastHitCode != wantType || ud.DamageCarryBits != wantCarry {
				t.Fatalf("C->PlayerDamage->DefaultDamage EXPLOSION HP=%d sync=%x source=%p marker=%d/%d carry=%#x", target.HealthData.Cur, target.PendingSyncMask, target.DamageSource, ud.LastHitKind, ud.LastHitCode, ud.DamageCarryBits)
			}
			t.Logf("C->PlayerDamage->DefaultDamage->UnitSetHP: NPC=%p target=%p missile=%p HP=200->%d", npc, target, missile, wantHP)
			runtime.KeepAlive(target)
			runtime.KeepAlive(npc)
			runtime.KeepAlive(missile)
		})
	}
}
