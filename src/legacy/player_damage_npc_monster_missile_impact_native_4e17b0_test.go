//go:build cgo

package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// C-owned native-width records traverse the real C damage dispatcher and
// registered PlayerDamage -> DefaultDamage -> UnitSetHP. No replacement HP,
// damage, attribution or armor callback supplies the result.
func TestPlayerDamageNPCMonsterSimpleMissileImpactNative4E17B0CRecords(t *testing.T) {
	// The adjacent original-machine-code oracle supplies the exact shared
	// physical numeric inputs under startup FPCW0xe3f; host RoundToEven is a
	// separate diagnostic control and does not model the game startup mode.
	originalBytes, err := os.ReadFile("../server/testdata/npc_physical_carry_ci_original_4e17b0.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Rows []struct {
			Name    string `json:"name"`
			Mode    string `json:"mode"`
			Raw     int32  `json:"raw"`
			Armor   uint32 `json:"armor_bits32"`
			Initial uint32 `json:"initial_carry_bits32"`
			Damage  int32  `json:"damage_bits32"`
			Carry   uint32 `json:"carry_bits32"`
		} `json:"rows"`
	}
	if err = json.Unmarshal(originalBytes, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Rows) != 32 {
		t.Fatal("incomplete original physical numeric controls")
	}
	srv := npcReflectLegacyServer4E17B0(t)
	srv.Audio.Init(srv)
	t.Cleanup(srv.Audio.Free)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	if err := srv.Types.ReadObjectType(&things.Thing{Name: "NativeStoneImpactNPC", OnDamage: &things.ProcFunc{Name: "PlayerDamage"}}); err != nil {
		t.Fatal(err)
	}
	if !srv.Objs.InitHigh(100) {
		t.Fatal("native stone allocator")
	}
	t.Cleanup(srv.Objs.FreeObjects)
	for _, absorption := range []float32{0, .25, 1} {
		for _, raw := range []int32{1, 3, 19} {
			t.Run(fmt.Sprintf("armor-%g/raw-%d", absorption, raw), func(t *testing.T) {
				v := srv.Objs.NewObject(&server.ObjectType{Damage: srv.Types.ByID("NativeStoneImpactNPC").Damage})
				a, w := srv.Objs.NewObject(&server.ObjectType{}), srv.Objs.NewObject(&server.ObjectType{})
				u, freeU := alloc.NewHigh(server.MonsterUpdateData{})
				au, freeAU := alloc.NewHigh(server.MonsterUpdateData{})
				hp, freeHP := alloc.NewHigh(server.HealthData{})
				t.Cleanup(freeU)
				t.Cleanup(freeAU)
				t.Cleanup(freeHP)
				*u = server.MonsterUpdateData{ArmorAbsorptionBits: math.Float32bits(absorption), DamageCarryBits: math.Float32bits(.125), LastHitKind: 99, LastHitCode: 77, ElectricHitTicks: 88}
				*au = server.MonsterUpdateData{ElectricHitTicks: 66, DamageCarryBits: math.Float32bits(.375)}
				*hp = server.HealthData{Cur: 2000, Baseline: 2000, Max: 2000}
				v.TypeInd, v.ObjClass, v.ObjSubClass, v.Material = 71, object.ClassMonster|object.ClassComplex, 0x11012, 0x4000
				v.UpdateData, v.HealthData, v.DamageFrame = unsafe.Pointer(u), hp, 77
				a.TypeInd, a.ObjClass, a.ObjSubClass, a.UpdateData = 1339, object.ClassMonster|object.ClassComplex, 0x70001, unsafe.Pointer(au)
				a.PreviousPosition = types.Ptf(101, 103)
				w.TypeInd, w.ObjClass, w.ObjSubClass, w.ObjOwner = 525, object.ClassSimple|object.ClassMissile, 0, a
				w.PreviousPosition = types.Ptf(17, 19)
				for _, p := range []unsafe.Pointer{unsafe.Pointer(v), unsafe.Pointer(a), unsafe.Pointer(w), unsafe.Pointer(u), unsafe.Pointer(au), unsafe.Pointer(hp)} {
					if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(p) <= math.MaxUint32 {
						t.Fatalf("native record=%p, want >4GiB", p)
					}
				}
				beforeA, beforeAU, beforeW := *a, *au, *w
				var effective int32
				var carry uint32
				found := false
				for _, row := range original.Rows {
					if row.Name == fmt.Sprintf("stone-armor-%g-raw-%d", absorption, raw) && row.Mode == "actual-startup" {
						if row.Raw != raw || row.Armor != math.Float32bits(absorption) || row.Initial != math.Float32bits(.125) {
							t.Fatal("original physical numeric input mismatch")
						}
						effective, carry, found = row.Damage, row.Carry, true
						break
					}
				}
				if !found {
					t.Fatal("missing original physical numeric input")
				}
				if !objectDamageDispatchCallNative(v, a, w, raw, object.DamageImpact) || hp.Cur != uint16(2000-effective) || hp.Baseline != 2000 || hp.Max != 2000 ||
					u.DamageCarryBits != carry || u.ArmorAbsorptionBits != math.Float32bits(absorption) || u.LastHitKind != 1 || u.LastHitCode != 525 || u.ElectricHitTicks != 88 ||
					!u.StatusFlags.Has(object.MonStatusInjured) || v.DamageSource != w || v.DamageOrigin != w.PreviousPosition || v.DamageType != 11 || v.DamageFrame != 1400 ||
					*a != beforeA || *au != beforeAU || *w != beforeW {
					t.Fatalf("C->NPC stone raw=%d armor=%g HP=%d effective=%d carry=%g marker=%d/%d source/projectile unchanged=%t/%t/%t", raw, absorption, hp.Cur, effective, math.Float32frombits(u.DamageCarryBits), u.LastHitKind, u.LastHitCode, *a == beforeA, *au == beforeAU, *w == beforeW)
				}
			})
		}
	}
}
