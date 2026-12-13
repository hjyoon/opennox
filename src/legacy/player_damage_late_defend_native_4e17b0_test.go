//go:build cgo

package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Actual C damage dispatcher -> registered PlayerDamage -> ordered 004E1320
// helper -> production stock effects -> UnitSetHP. No effect/HP substitution;
// every object, item, init, modifier, update, player and HP record is C-owned.
// Capture only the sound boundary normally installed by the root package.
func TestPlayerDamageLateDefendNative4E17B0CDispatcher(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	srv.Audio.Init(srv)
	t.Cleanup(srv.Audio.Free)
	if !srv.Objs.InitHigh(4) {
		t.Fatal("native object allocator")
	}
	t.Cleanup(srv.Objs.FreeObjects)
	target := srv.Objs.NewObject(&server.ObjectType{})
	item := srv.Objs.NewObject(&server.ObjectType{})
	update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
	player, freePlayer := alloc.NewHigh(server.Player{})
	health, freeHealth := alloc.NewHigh(server.HealthData{})
	initData, freeInit := alloc.NewHigh(server.ModifierInitData{})
	first, freeFirst := alloc.NewHigh(server.ModifierEff{})
	second, freeSecond := alloc.NewHigh(server.ModifierEff{})
	for _, free := range []func(){freeUpdate, freePlayer, freeHealth, freeInit, freeFirst, freeSecond} {
		t.Cleanup(free)
	}
	*player = server.Player{PlayerInd: 7}
	*update = server.PlayerUpdateData{Player: player, State: server.PlayerState13}
	*health = server.HealthData{Cur: 20, Max: 20, Baseline: 20}
	*initData = server.ModifierInitData{}
	target.ObjClass, target.ObjFlags = object.ClassPlayer, 0
	target.UpdateData, target.HealthData = unsafe.Pointer(update), health
	target.Damage, target.InvFirstItem = playerDamageMeleeCallbackNative4E17B0(), item
	// This fixture captures the player-sound callback, so install it as
	// the original DefaultDamage caller does instead of relying on the old
	// source-less slice's unconditional player-sound call.
	target.DamageSound = defaultDamageWorldRuntime4E0B30(srv).PlayerDamageSoundC
	// Class zero, no item HP/update/damage: only equipped flags gate 004E1320.
	item.ObjClass, item.ObjFlags, item.InitData = 0, object.FlagEquipped, unsafe.Pointer(initData)
	fns := playerDamageLateDefendFunctionsNative4E1320()
	*first = server.ModifierEff{Defend: server.ModifierEffFnc{Callback: fns.armorMultiplier, FloatArg: 0.5}}
	*second = server.ModifierEff{Defend: server.ModifierEffFnc{Callback: fns.grip}, DefendCollide: server.ModifierEffFnc{IntArg: 0}}
	initData.Modifiers[2], initData.Modifiers[3] = first, second
	oldSound := Nox_xxx_soundPlayerDamageSound_5328B0
	t.Cleanup(func() { Nox_xxx_soundPlayerDamageSound_5328B0 = oldSound })
	soundCalls := 0
	Nox_xxx_soundPlayerDamageSound_5328B0 = func(got, source *server.Object) int {
		if got != target || source != nil {
			t.Fatal("player damage sound boundary arguments")
		}
		soundCalls++
		return 0
	}
	for _, ptr := range []unsafe.Pointer{unsafe.Pointer(target), unsafe.Pointer(item), unsafe.Pointer(update), unsafe.Pointer(player), unsafe.Pointer(health), unsafe.Pointer(initData), unsafe.Pointer(first), unsafe.Pointer(second)} {
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(ptr) <= math.MaxUint32 {
			t.Fatalf("native pointer=%p, want >4 GiB", ptr)
		}
	}
	if !objectDamageDispatchCallNative(target, nil, nil, 7, object.DamagePoison) {
		t.Fatal("registered PlayerDamage rejected poison")
	}
	if health.Cur != 19 || target.DamageFrame != 1400 || target.DamageType != uint32(object.DamagePoison) ||
		update.LastHitKind != 2 || update.LastHitCode != uint32(object.DamagePoison) || target.PendingSyncMask != math.MaxUint32 {
		t.Fatalf("ordered C dispatch: HP=%d marker=%d/%d frame=%d", health.Cur, update.LastHitKind, update.LastHitCode, target.DamageFrame)
	}
	// A zero overwritten by Inversion must reach the HP tail as zero, not
	// be raised to the original pre-Defend minimum of one.
	second.Defend.Callback, second.DefendCollide.IntArg = fns.inversion, 0
	if !objectDamageDispatchCallNative(target, nil, nil, 7, object.DamagePoison) || health.Cur != 19 || soundCalls != 2 {
		t.Fatalf("late zero was skipped/clamped: HP=%d", health.Cur)
	}
	t.Logf("C dispatcher retained >4GiB PlayerDamage/item/modifier records: target=%p item=%p first=%p second=%p HP=20->19->19", target, item, first, second)
}
