package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestCastStunCEntry52C2C0PlayerClassAndLiveAttribution(t *testing.T) {
	for _, class := range []uint8{0, 1, 2, 255} {
		t.Run(player.Class(class).String(), func(t *testing.T) {
			srv := server.NewHigh(nil, nil, strman.New())
			t.Cleanup(srv.Close)
			oldServer, oldApply, oldFrame := GetServer, buffApplyExportImpl4FF380, gameFrameHook
			GetServer = func() Server { return &castConfuseLegacyServer52C1E0{srv: srv} }
			gameFrameHook = func() uint32 { return 0xfedcba98 }
			t.Cleanup(func() { GetServer, buffApplyExportImpl4FF380, gameFrameHook = oldServer, oldApply, oldFrame })
			source, freeSource := alloc.NewHigh(server.Object{})
			target, freeTarget := alloc.NewHigh(server.Object{})
			reloaded, freeReloaded := alloc.NewHigh(server.Object{})
			sourceUpdate, freeSourceUpdate := alloc.NewHigh(server.PlayerUpdateData{})
			targetUpdate, freeTargetUpdate := alloc.NewHigh(server.PlayerUpdateData{})
			reloadedUpdate, freeReloadedUpdate := alloc.NewHigh(server.PlayerUpdateData{})
			sourcePlayer, freeSourcePlayer := alloc.NewHigh(server.Player{})
			targetPlayer, freeTargetPlayer := alloc.NewHigh(server.Player{})
			reloadedPlayer, freeReloadedPlayer := alloc.NewHigh(server.Player{})
			arg, freeArg := alloc.NewHigh(server.SpellAcceptArg{})
			for _, free := range []func(){freeSource, freeTarget, freeReloaded, freeSourceUpdate, freeTargetUpdate, freeReloadedUpdate, freeSourcePlayer, freeTargetPlayer, freeReloadedPlayer, freeArg} {
				t.Cleanup(free)
			}
			*source = server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(sourceUpdate)}
			*target = server.Object{ObjClass: object.ClassPlayer | object.ClassMonster, Mass: 1000, UpdateData: unsafe.Pointer(targetUpdate)}
			*reloaded = server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(reloadedUpdate)}
			sourceUpdate.Player, targetUpdate.Player, reloadedUpdate.Player = sourcePlayer, targetPlayer, reloadedPlayer
			sourcePlayer.PlayerInd = 0xfe
			targetPlayer.Info().SetPlayerClass(player.Class(class))
			*arg = server.SpellAcceptArg{Obj: target, Pos: types.Pointf{X: -33.5, Y: 12.25}}
			if unsafe.Sizeof(uintptr(0)) > 4 {
				for _, ptr := range []unsafe.Pointer{unsafe.Pointer(source), unsafe.Pointer(target), unsafe.Pointer(reloaded), unsafe.Pointer(sourceUpdate), unsafe.Pointer(targetUpdate), unsafe.Pointer(reloadedUpdate), unsafe.Pointer(sourcePlayer), unsafe.Pointer(targetPlayer), unsafe.Pointer(reloadedPlayer), unsafe.Pointer(arg)} {
					if uintptr(ptr) <= math.MaxUint32 {
						t.Fatalf("native pointer = %p, want above 4 GiB", ptr)
					}
				}
			}
			wantBuff, calls := int32(5), 0
			if class == 0 {
				wantBuff = 4
			}
			buffApplyExportImpl4FF380 = func(unit *server.Object, buff int32, duration int16, power int8) {
				calls++
				if unit != target || buff != wantBuff || duration != 0 || power != 127 {
					t.Fatalf("buff call = %p/%d/%d/%d", unit, buff, duration, power)
				}
				arg.Obj = reloaded
			}
			if got := Nox_xxx_castStun_52C2C0(spell.SPELL_STUN, reloaded, source, target, arg, -129); got != 1 || calls != 1 {
				t.Fatalf("C entry = %d, buff calls = %d", got, calls)
			}
			if pending, index, frame := reloadedPlayer.LastAggressorState(); pending != 1 || index != 0xfe || frame != 0xfedcba98 {
				t.Fatalf("live attribution = %d/%x/%x", pending, index, frame)
			}
			if pending, index, frame := targetPlayer.LastAggressorState(); pending != 0 || index != 0 || frame != 0 {
				t.Fatalf("stale target attribution = %d/%x/%x", pending, index, frame)
			}
			if arg.Obj != reloaded || arg.Pos != (types.Pointf{X: -33.5, Y: 12.25}) {
				t.Fatal("unexpected spell argument change")
			}
		})
	}
}

func TestCastStunCEntry52C2C0DelegatesSignedDwords(t *testing.T) {
	old := castStunCall52C2C0
	t.Cleanup(func() { castStunCall52C2C0 = old })
	source, freeSource := alloc.NewHigh(server.Object{})
	arg, freeArg := alloc.NewHigh(server.SpellAcceptArg{})
	t.Cleanup(freeSource)
	t.Cleanup(freeArg)
	calls := 0
	castStunCall52C2C0 = func(gotSource *server.Object, gotArg *server.SpellAcceptArg, power int32) int32 {
		calls++
		if gotSource != source || gotArg != arg || power != math.MinInt32 {
			t.Fatalf("export = %p/%p/%d", gotSource, gotArg, power)
		}
		return math.MinInt32
	}
	if got := Nox_xxx_castStun_52C2C0(spell.ID(math.MinInt32), nil, source, nil, arg, math.MinInt32); got != math.MinInt32 || calls != 1 {
		t.Fatalf("export result/calls = %d/%d", got, calls)
	}
}

func TestCastStunCEntry52C2C0PreservesNativeMonsterTarget(t *testing.T) {
	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	oldServer, oldApply := GetServer, buffApplyExportImpl4FF380
	GetServer = func() Server { return &castConfuseLegacyServer52C1E0{srv: srv} }
	t.Cleanup(func() { GetServer, buffApplyExportImpl4FF380 = oldServer, oldApply })
	target, freeTarget := alloc.NewHigh(server.Object{})
	arg, freeArg := alloc.NewHigh(server.SpellAcceptArg{})
	t.Cleanup(freeTarget)
	t.Cleanup(freeArg)
	*target = server.Object{ObjClass: object.ClassMonster, Mass: 15, CollisionHeightMax: 1000}
	*arg = server.SpellAcceptArg{Obj: target, Pos: types.Pointf{X: -12.5, Y: 33.25}}
	wantArg := *arg
	if unsafe.Sizeof(uintptr(0)) > 4 {
		for _, ptr := range []unsafe.Pointer{unsafe.Pointer(target), unsafe.Pointer(arg)} {
			if uintptr(ptr) <= math.MaxUint32 {
				t.Fatalf("native pointer = %p, want above 4 GiB", ptr)
			}
		}
	}
	t.Logf("actual stun C entry target=%p arg=%p", target, arg)
	calls := 0
	buffApplyExportImpl4FF380 = func(unit *server.Object, buff int32, duration int16, power int8) {
		calls++
		if unit != target || buff != 5 || duration != 0 || power != -128 {
			t.Errorf("buff call = %p/%d/%d/%d, want %p/5/0/-128", unit, buff, duration, power, target)
		}
	}
	if got := Nox_xxx_castStun_52C2C0(spell.SPELL_STUN, nil, nil, nil, arg, 0x180); got != 1 || calls != 1 {
		t.Fatalf("C entry = %d, buff calls = %d, want 1/1", got, calls)
	}
	if *arg != wantArg {
		t.Fatalf("C entry changed spell argument: %+v", *arg)
	}
	arg.Obj = nil
	if got := Nox_xxx_castStun_52C2C0(spell.SPELL_STUN, nil, nil, nil, arg, 1); got != 0 || calls != 1 {
		t.Fatalf("nil target = %d, calls = %d, want 0/1", got, calls)
	}
}
