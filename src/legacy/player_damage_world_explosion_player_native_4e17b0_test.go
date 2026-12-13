//go:build cgo

package legacy

import (
	"fmt"
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerDamageWorldExplosionPlayerNativeCallback4E17B0(t *testing.T) {
	_ = npcReflectLegacyServer4E17B0(t)
	for variant := 0; variant < 2; variant++ {
		t.Run(fmt.Sprintf("barrel-%d", variant+1), func(t *testing.T) {
			var pin runtime.Pinner
			defer pin.Unpin()
			npc, target := npcReflectLegacyObjects4E17B0(t, &pin)
			target.Damage = playerDamageMeleeCallbackNative4E17B0()
			source := &server.Object{TypeInd: uint16(773 + variant), ObjClass: object.ClassSimple | object.ClassLight, ObjFlags: object.FlagNoCollide, PreviousPosition: types.Ptf(23, -9)}
			pin.Pin(source)
			if source.UpdateData != nil || (unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(source)) <= math.MaxUint32) {
				t.Fatal("world source must retain high address without AI data")
			}
			ud := target.UpdateDataPlayer()
			ud.LastHitKind, ud.LastHitCode, ud.DamageCarryBits, ud.ArmorAbsorptionBits = 99, 77, math.Float32bits(.25), math.Float32bits(.5)
			for hit, wantHP := range []uint16{196, 191, 187} {
				wantCarry := float32(.75)
				if hit == 1 {
					wantCarry = .25
				}
				if !objectDamageDispatchCallNative(target, source, nil, 9, object.DamageExplosion) || target.HealthData.Cur != wantHP || target.PendingSyncMask != math.MaxUint32 ||
					target.DamageSource != source || target.DamageOrigin != source.PreviousPosition || target.DamageType != 7 || target.DamageFrame != 1400 || ud.LastHitKind != 2 || ud.LastHitCode != 7 || ud.DamageCarryBits != math.Float32bits(wantCarry) {
					t.Fatalf("C->PlayerDamage barrel hit=%d HP=%d/%d marker=%d/%d carry=%x/%x source=%p/%p sync=%x", hit, target.HealthData.Cur, wantHP, ud.LastHitKind, ud.LastHitCode, ud.DamageCarryBits, math.Float32bits(wantCarry), target.DamageSource, source, target.PendingSyncMask)
				}
			}
			t.Logf("C->PlayerDamage->DefaultDamage->UnitSetHP: world source=%p no UpdateData HP=200->196->191->187 carry=verified", source)
			runtime.KeepAlive(source)
			runtime.KeepAlive(target)
			runtime.KeepAlive(npc)
		})
	}
}
