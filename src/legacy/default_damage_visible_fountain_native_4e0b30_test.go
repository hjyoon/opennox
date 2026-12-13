//go:build cgo

package legacy

import (
	"bytes"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// These synthetic records retain the reported visible LavaFountain plus demon
// type/class/subclass/flags. All C-dispatch records are C-owned above 4 GiB.
// Registered production damage callbacks and UnitSetHP are not substituted.
func TestVisibleFountainNative4E0B30CRecords(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	srv.Audio.Init(srv)
	t.Cleanup(srv.Audio.Free)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	const id = "NativeVisibleFountainDefault"
	if err := srv.Types.ReadObjectType(&things.Thing{Name: id, OnDamage: &things.ProcFunc{Name: "DefaultDamage"}}); err != nil {
		t.Fatal(err)
	}
	if !srv.Objs.InitHigh(64) {
		t.Fatal("native fountain object allocator")
	}
	t.Cleanup(srv.Objs.FreeObjects)
	oldLog := srv.Log
	t.Cleanup(func() { srv.Log = oldLog })
	for _, target := range []struct {
		name       string
		typ        uint16
		class      object.Class
		subclass   object.SubClass
		flags      object.Flags
		playerPath bool
	}{
		{"MeleeDemon", 1338, 2621442, 332802, 554172932, false},
		{"EmberDemon", 1337, 2621442, 332802, 554172932, false},
		{"ordinary-monster", 2273, 2097154, 66050, 16777732, false},
		{"NPC-DefaultDamage", 1343, 2097154, 0x11012, 16777732, false},
		{"NPC-PlayerDamage", 1343, 2097154, 0x11012, 16777732, true},
		{"NewPlayer", 713, 2621444, 0, 16777732, true},
	} {
		for _, immune := range []bool{false, true} {
			if target.name == "NewPlayer" && immune {
				continue // The 0x400 immunity is a monster subclass bit.
			}
			t.Run(fmt.Sprintf("%s/fire-immune-%t", target.name, immune), func(t *testing.T) {
				var diagnostics bytes.Buffer
				srv.Log = slog.New(slog.NewTextHandler(&diagnostics, nil))
				v, a, w := spellMissileImpactCRecords4E17B0(t, srv, "self")
				if a != w {
					t.Fatal("native fountain source/weapon identity")
				}
				v.TypeInd, v.ObjClass, v.ObjSubClass, v.ObjFlags = target.typ, target.class, target.subclass, target.flags
				v.DamageFrame, v.DamageOrigin, v.Buffs = 77, types.Ptf(31, 47), 0
				v.Damage = srv.Types.ByID(id).Damage
				if target.playerPath {
					v.Damage = playerDamageMeleeCallbackNative4E17B0()
				}
				w.TypeInd, w.ObjClass, w.ObjSubClass, w.ObjFlags = 788, 12582912, 0, 16777748
				w.PreviousPosition, w.ObjOwner = types.Ptf(17, 19), nil
				var carry, marker, markerType *uint32
				var ud *server.MonsterUpdateData
				if v.Class().Has(object.ClassPlayer) {
					u := v.UpdateDataPlayer()
					u.ArmorAbsorptionBits, u.DamageCarryBits, u.LastHitKind, u.LastHitCode = math.Float32bits(.5), math.Float32bits(.25), 99, 91
					carry, marker, markerType = &u.DamageCarryBits, &u.LastHitKind, &u.LastHitCode
				} else {
					u, freeU := alloc.NewHigh(server.MonsterUpdateData{})
					t.Cleanup(freeU)
					*u = server.MonsterUpdateData{LastHitKind: 99, LastHitCode: 91, ElectricHitTicks: 88, ArmorAbsorptionBits: math.Float32bits(.5), DamageCarryBits: math.Float32bits(.25)}
					v.UpdateData, ud = unsafe.Pointer(u), u
					carry, marker, markerType = &u.DamageCarryBits, &u.LastHitKind, &u.LastHitCode
					v.ObjSubClass &^= 0x400
					if immune {
						v.ObjSubClass |= 0x400
					}
					if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(v.UpdateData) <= math.MaxUint32 {
						t.Fatal("native monster update is not C-owned above 4 GiB")
					}
				}
				beforeW, beforeSync := *w, v.PendingSyncMask
				hp := []uint16{v.HealthData.Cur}
				for hit := 1; hit <= 3; hit++ {
					wantHP, wantMarker, wantType := uint16(60-hit*3), uint32(2), uint32(1)
					if immune {
						wantHP, wantMarker = 60, 0
						if !target.playerPath {
							wantType = 91
						}
					}
					result := objectDamageDispatchCallNative(v, w, w, 3, object.DamageFlame)
					hp = append(hp, v.HealthData.Cur)
					if strings.Contains(diagnostics.String(), "native branch is not ported") {
						t.Fatalf("reported shape remains unsupported: %s", diagnostics.String())
					}
					if !result || v.HealthData.Cur != wantHP || v.HealthData.Max != 60 || v.HealthData.Baseline != 60 ||
						*carry != math.Float32bits(.25) || *marker != wantMarker || *markerType != wantType || *w != beforeW {
						t.Fatalf("native fountain hit=%d HP=%d/%d marker=%d/%d type=%d/%d result=%t", hit, v.HealthData.Cur, wantHP, *marker, wantMarker, *markerType, wantType, result)
					}
					if immune {
						if v.DamageSource != nil || v.DamageFrame != 77 || v.DamageType != 0 || v.DamageOrigin != types.Ptf(31, 47) || v.PendingSyncMask != beforeSync {
							t.Fatal("immune fountain hit entered HP attribution/synchronization")
						}
					} else if v.DamageSource != w || v.DamageFrame != 1400 || v.DamageType != 1 || v.DamageOrigin != w.PreviousPosition || v.PendingSyncMask != math.MaxUint32 {
						t.Fatal("native fountain lost HP attribution/synchronization")
					}
					if ud != nil && (!ud.StatusFlags.Has(object.MonStatusOnFire) || ud.StatusFlags.Has(object.MonStatusInjured) == immune ||
						ud.DamageCarryBits != math.Float32bits(.25) || ud.ArmorAbsorptionBits != math.Float32bits(.5) || ud.ElectricHitTicks != 88) {
						t.Fatal("native fountain monster status/armor/carry changed")
					}
					if ud == nil && (v.UpdateDataPlayer().State != server.PlayerState13 || v.UpdateDataPlayer().ArmorAbsorptionBits != math.Float32bits(.5)) {
						t.Fatal("small world FLAME changed player hurt state/absorption")
					}
				}
				t.Logf("C-owned >4 GiB C->registered damage->DefaultDamage->UnitSetHP: target=%s type=%d class=%d subclass=%d flags=%d source=weapon=%p source_type=788 source_class=12582912 source_flags=16777748 damage=3 damage_type=1 immune=%t HP=%v", target.name, v.TypeInd, uint32(v.ObjClass), uint32(v.ObjSubClass), uint32(v.ObjFlags), w, immune, hp)
			})
		}
	}
}
