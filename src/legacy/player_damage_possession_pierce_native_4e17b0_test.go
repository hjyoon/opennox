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

func TestPlayerDamagePossessionPierceNativeCallback4E17B0(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	oldObserve, oldSetState := Nox_xxx_playerObserveClear_4DDEF0, Nox_xxx_playerSetState_4FA020
	t.Cleanup(func() { Nox_xxx_playerObserveClear_4DDEF0, Nox_xxx_playerSetState_4FA020 = oldObserve, oldSetState })
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool {
		t.Fatal("below-threshold PIERCE hurt state")
		return false
	}
	for _, playerSource := range []bool{false, true} {
		for _, pure := range []bool{false, true} {
			t.Run(fmt.Sprintf("player-source-%t/pure-%t", playerSource, pure), func(t *testing.T) {
				var pin runtime.Pinner
				defer pin.Unpin()
				targetPlayer, newPlayer, sourcePlayer := &server.Player{PlayerInd: 7, StatusFlags: 2}, &server.Player{PlayerInd: 7, StatusFlags: 2}, &server.Player{PlayerInd: 8}
				cached := &server.PlayerUpdateData{Player: targetPlayer, State: server.PlayerState13, ArmorAbsorptionBits: math.Float32bits(0.25), DamageCarryBits: math.Float32bits(0.125), LastHitKind: 88, LastHitCode: 77}
				live := &server.PlayerUpdateData{Player: newPlayer, State: server.PlayerState13, ArmorAbsorptionBits: math.Float32bits(0.5), DamageCarryBits: math.Float32bits(0.5), LastHitKind: 31, LastHitCode: 33}
				sourceUD, sourcePlayerUD := &server.MonsterUpdateData{}, &server.PlayerUpdateData{Player: sourcePlayer, State: server.PlayerState13}
				target := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(cached), HealthData: &server.HealthData{Cur: 60, Max: 60}, Material: 0x4000, Damage: playerDamageMeleeCallbackNative4E17B0()}
				source := &server.Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(sourceUD), PreviousPosition: types.Ptf(44, 7)}
				if playerSource {
					source.ObjClass, source.UpdateData = object.ClassPlayer, unsafe.Pointer(sourcePlayerUD)
				}
				arrow := &server.Object{TypeInd: 529, ObjClass: object.Class(0x05200001), ObjSubClass: 0x10, PreviousPosition: types.Ptf(20, 0), ObjOwner: source, InitData: unsafe.Pointer(&server.ModifierInitData{})}
				if pure {
					arrow.ObjClass = object.ClassMissile
				}
				targetPlayer.CameraFollowTarget, newPlayer.CameraFollowTarget = source, arrow
				for _, pointer := range []unsafe.Pointer{unsafe.Pointer(target), unsafe.Pointer(source), unsafe.Pointer(arrow), unsafe.Pointer(cached), unsafe.Pointer(live), source.UpdateData, unsafe.Pointer(targetPlayer), unsafe.Pointer(newPlayer), unsafe.Pointer(sourcePlayer), unsafe.Pointer(sourcePlayerUD), unsafe.Pointer(target.HealthData), arrow.InitData} {
					pin.Pin(pointer)
					if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(pointer) <= math.MaxUint32 {
						t.Fatalf("pointer=%p, want above 4 GiB", pointer)
					}
				}
				observed := 0
				Nox_xxx_playerObserveClear_4DDEF0 = func(v *server.Object) {
					if v != target || observed != 0 || target.UpdateDataPlayer() != cached || cached.LastHitKind != 0 || cached.LastHitCode != 77 {
						t.Fatal("C entry possession-prefix order/repetition")
					}
					observed++
					cached.ArmorAbsorptionBits = math.Float32bits(0.9)
					target.UpdateData = unsafe.Pointer(live)
				}
				beforeSource, beforePlayerUD, beforePlayer, beforeArrow := *source, *sourcePlayerUD, *sourcePlayer, *arrow
				// Real C dispatcher -> registered PlayerDamage -> DefaultDamage ->
				// UnitSetHP. Only the external ObserveClear service is intercepted.
				if !objectDamageDispatchCallNative(target, source, arrow, 5, object.DamageImpale) || observed != 1 || target.HealthData.Cur != 56 || cached.DamageCarryBits != math.Float32bits(0.125) || cached.LastHitKind != 1 || cached.LastHitCode != 529 || live.DamageCarryBits != math.Float32bits(0.25) || live.LastHitKind != 31 || live.LastHitCode != 33 || target.DamageSource != arrow || target.DamageType != 3 || target.DamageFrame != srv.Frame() || *source != beforeSource || *sourcePlayerUD != beforePlayerUD || *sourcePlayer != beforePlayer || *arrow != beforeArrow {
					t.Fatalf("C possession: observe=%d HP=%d cached/live marker=%d/%d carry=%g", observed, target.HealthData.Cur, cached.LastHitKind, live.LastHitKind, math.Float32frombits(live.DamageCarryBits))
				}
				t.Logf("C->possessed player PIERCE: target=%p cached=%p live=%p source=%p missile=%p HP=60->56", target, cached, live, source, arrow)
				runtime.KeepAlive(target)
				runtime.KeepAlive(source)
				runtime.KeepAlive(arrow)
			})
		}
	}
}
