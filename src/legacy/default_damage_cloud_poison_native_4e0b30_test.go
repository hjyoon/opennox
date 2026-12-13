//go:build cgo

package legacy

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Synthetic C-owned records exercise the real C dispatcher, registered
// DefaultDamage adapter and UnitDamageClear/UnitSetHP. They are not stock GUI
// cloud placement; no injected callback supplies HP or hit attribution.
func TestDefaultDamageCloudPoisonNative4E0B30CRecords(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	srv.Audio.Init(srv)
	t.Cleanup(srv.Audio.Free)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	if err := srv.Types.ReadObjectType(&things.Thing{Name: "NativeCloudPoisonDefault", OnDamage: &things.ProcFunc{Name: "DefaultDamage"}}); err != nil {
		t.Fatal(err)
	}
	if !srv.Objs.InitHigh(300) {
		t.Fatal("cloud damage allocator")
	}
	t.Cleanup(srv.Objs.FreeObjects)
	for _, owner := range []string{"self", "imaginary", "Player", "NPC"} {
		for _, subclass := range []uint32{1, 2, 0x10, 0x10202, 0x400, 0x800, 0x200, 0xe00} {
			for _, raw := range []int32{3, 10, 19} {
				t.Run(fmt.Sprintf("%s/subclass-%x/raw-%d", owner, subclass, raw), func(t *testing.T) {
					v := srv.Objs.NewObject(&server.ObjectType{Damage: srv.Types.ByID("NativeCloudPoisonDefault").Damage})
					a, w := srv.Objs.NewObject(&server.ObjectType{}), srv.Objs.NewObject(&server.ObjectType{})
					ud, freeUD := alloc.NewHigh(server.MonsterUpdateData{})
					npcUD, freeNPCUD := alloc.NewHigh(server.MonsterUpdateData{})
					player, freePlayer := alloc.NewHigh(server.Player{})
					playerUD, freePlayerUD := alloc.NewHigh(server.PlayerUpdateData{})
					health, freeHealth := alloc.NewHigh(server.HealthData{})
					for _, free := range []func(){freeUD, freeNPCUD, freePlayer, freePlayerUD, freeHealth} {
						t.Cleanup(free)
					}
					*ud = server.MonsterUpdateData{LastHitKind: 99, LastHitCode: 77, ElectricHitTicks: 88, DamageCarryBits: math.Float32bits(0.125)}
					*npcUD = server.MonsterUpdateData{ElectricHitTicks: 66, DamageCarryBits: math.Float32bits(0.25)}
					*player = server.Player{PlayerInd: 9}
					*playerUD = server.PlayerUpdateData{Player: player, State: server.PlayerState13}
					*health = server.HealthData{Cur: 2000, Baseline: 2000, Max: 2000}
					v.TypeInd, v.ObjClass, v.ObjSubClass, v.ObjFlags, v.Material = 71, object.ClassMonster, object.SubClass(subclass), 0, 0x4000
					v.UpdateData, v.HealthData, v.DamageFrame, v.DamageOrigin = unsafe.Pointer(ud), health, 77, types.Ptf(31, 47)
					v.Buffs = 1<<22 | 1<<26
					w.TypeInd, w.ObjClass, w.PreviousPosition = 1221, 0x190008, types.Ptf(44, 7)
					a.TypeInd = 1399
					switch owner {
					case "self":
						a = w
					case "imaginary":
						w.ObjOwner = a
					case "Player":
						a.ObjClass, a.UpdateData, w.ObjOwner = object.ClassPlayer, unsafe.Pointer(playerUD), a
					case "NPC":
						a.ObjClass, a.ObjSubClass, a.UpdateData, w.ObjOwner = object.ClassMonster, 0x11012, unsafe.Pointer(npcUD), a
					}
					for _, pointer := range []unsafe.Pointer{unsafe.Pointer(v), unsafe.Pointer(a), unsafe.Pointer(w), unsafe.Pointer(ud), unsafe.Pointer(npcUD), unsafe.Pointer(player), unsafe.Pointer(playerUD), unsafe.Pointer(health)} {
						if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(pointer) <= math.MaxUint32 {
							t.Fatalf("cloud damage pointer=%p, want >4 GiB", pointer)
						}
					}
					if w.FindOwnerChainPlayer() != a {
						t.Fatal("cloud terminal owner")
					}
					beforeSource, beforeCloud, beforePlayer, beforePlayerUD := *a, *w, *player, *playerUD
					beforeSync := v.PendingSyncMask
					if !objectDamageDispatchCallNative(v, a, w, raw, object.DamagePoison) {
						t.Fatal("native poison return")
					}
					wantHP := uint16(2000 - raw)
					marker, markerType := uint32(1), uint32(1221)
					if owner == "self" {
						marker, markerType = 2, 5
					}
					if subclass&0x200 != 0 {
						wantHP = 2000
						if v.DamageSource != nil || v.DamageFrame != 77 || v.DamageType != 0 || v.DamageOrigin != types.Ptf(31, 47) || v.PendingSyncMask != beforeSync || ud.LastHitKind != 0 || ud.LastHitCode != 77 || ud.StatusFlags != 0 {
							t.Fatal("native poison immunity prefix")
						}
					} else if v.DamageSource != w || v.DamageFrame != 1400 || v.DamageType != 5 || v.DamageOrigin != w.PreviousPosition || v.PendingSyncMask != math.MaxUint32 || ud.LastHitKind != marker || ud.LastHitCode != markerType ||
						!ud.StatusFlags.Has(object.MonStatusInjured) || ud.StatusFlags.Has(object.MonStatusOnFire) {
						t.Fatalf("native poison tail attribution=%p frame=%d latch=%d/%d status=%x", v.DamageSource, v.DamageFrame, ud.LastHitKind, ud.LastHitCode, ud.StatusFlags)
					}
					if health.Cur != wantHP || health.Baseline != 2000 || health.Max != 2000 || ud.DamageCarryBits != math.Float32bits(0.125) || ud.ElectricHitTicks != 88 ||
						*a != beforeSource || *w != beforeCloud || *player != beforePlayer || *playerUD != beforePlayerUD || npcUD.DamageCarryBits != math.Float32bits(0.25) || npcUD.ElectricHitTicks != 66 ||
						!v.HasEnchant(22) || !v.HasEnchant(26) {
						t.Fatalf("native cloud poison HP=%d want=%d", health.Cur, wantHP)
					}
					if owner == "NPC" && subclass&0x200 == 0 && srv.IsEnemyTo(v, a) && npcUD.PendingHitFrame != 1400 {
						t.Fatal("native source combat latch")
					}
					if (owner != "NPC" || subclass&0x200 != 0) && npcUD.PendingHitFrame != 0 {
						t.Fatal("unrelated source combat latch")
					}
					t.Logf("C->DefaultDamage->UnitSetHP: target=%p update=%p source=%p cloud=%p owner=%s subclass=%x raw=%d HP=2000->%d", v, ud, a, w, owner, subclass, raw, wantHP)
				})
			}
		}
	}
}
