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

func TestPlayerDamagePlayerPierceNativeCallback4E17B0(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool {
		t.Fatal("below-threshold PIERCE requested hurt state")
		return false
	}
	t.Cleanup(func() { Nox_xxx_playerSetState_4FA020 = oldSetState })
	for _, playerSource := range []bool{false, true} {
		for _, pure := range []bool{false, true} {
			t.Run(fmt.Sprintf("player-source-%t/pure-%t", playerSource, pure), func(t *testing.T) {
				var pin runtime.Pinner
				defer pin.Unpin()
				targetPlayer, sourcePlayer := &server.Player{PlayerInd: 7}, &server.Player{PlayerInd: 8}
				ud := &server.PlayerUpdateData{Player: targetPlayer, State: server.PlayerState13, ArmorAbsorptionBits: math.Float32bits(0.25), ElectricZapFrames: 0x1234, ElectricZapPadding: 0xabcd}
				sourceUD := &server.MonsterUpdateData{}
				sourcePlayerUD := &server.PlayerUpdateData{Player: sourcePlayer, State: server.PlayerState13}
				target := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(ud), HealthData: &server.HealthData{Cur: 60, Max: 60}, Material: 0x4000, Damage: playerDamageMeleeCallbackNative4E17B0()}
				source := &server.Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(sourceUD), PreviousPosition: types.Ptf(44, 7)}
				if playerSource {
					source.ObjClass, source.UpdateData = object.ClassPlayer, unsafe.Pointer(sourcePlayerUD)
				}
				arrow := &server.Object{TypeInd: 529, ObjClass: object.Class(0x05200001), ObjSubClass: 0x10, PreviousPosition: types.Ptf(20, 0), ObjOwner: source, InitData: unsafe.Pointer(&server.ModifierInitData{})}
				if pure {
					arrow.ObjClass = object.ClassMissile
				}
				for _, pointer := range []unsafe.Pointer{unsafe.Pointer(target), unsafe.Pointer(source), unsafe.Pointer(arrow), target.UpdateData, source.UpdateData, unsafe.Pointer(targetPlayer), unsafe.Pointer(sourcePlayer), unsafe.Pointer(sourcePlayerUD), unsafe.Pointer(target.HealthData), arrow.InitData} {
					pin.Pin(pointer)
					if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(pointer) <= math.MaxUint32 {
						t.Fatalf("pointer=%p, want above 4 GiB", pointer)
					}
				}
				beforeSource, beforePlayerUD, beforePlayer, beforeArrow := *source, *sourcePlayerUD, *sourcePlayer, *arrow
				for hit, carry := range []float32{0.25, 0.5, 0.75} {
					// Actual C dispatcher -> registered PlayerDamage -> DefaultDamage
					// -> UnitSetHP. No HP or damage callback is replaced.
					if !objectDamageDispatchCallNative(target, source, arrow, 3, object.DamageImpale) || target.HealthData.Cur != []uint16{58, 56, 54}[hit] ||
						ud.DamageCarryBits != math.Float32bits(carry) || ud.LastHitKind != 1 || ud.LastHitCode != 529 || ud.ElectricZapFrames != 0x1234 || ud.ElectricZapPadding != 0xabcd || ud.State != server.PlayerState13 ||
						target.DamageSource != arrow || target.DamageType != 3 || target.DamageFrame != srv.Frame() || target.PendingSyncMask != math.MaxUint32 ||
						(playerSource && (*source != beforeSource || *sourcePlayerUD != beforePlayerUD || *sourcePlayer != beforePlayer)) || *arrow != beforeArrow {
						t.Fatalf("C entry hit=%d HP=%d marker=%d/%d carry=%g", hit, target.HealthData.Cur, ud.LastHitKind, ud.LastHitCode, math.Float32frombits(ud.DamageCarryBits))
					}
				}
				t.Logf("C->player PlayerDamage: target=%p source=%p missile=%p HP=60->58->56->54", target, source, arrow)
				runtime.KeepAlive(target)
				runtime.KeepAlive(source)
				runtime.KeepAlive(arrow)
			})
		}
	}
}
