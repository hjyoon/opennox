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

// Real C dispatcher -> registered PlayerDamage -> real armor lookup,
// EquipDamage/ArmorDamage -> DefaultDamage -> UnitSetHP. Neither unit damage,
// armor damage nor HP services are replaced. Every object and referenced
// record is C-owned above 4 GiB on a 64-bit host.
func TestPlayerDamageArmedExplosionNative4E17B0CProductionHP(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	srv.Audio.Init(srv)
	t.Cleanup(srv.Audio.Free)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	for _, proc := range []string{"PlayerDamage", "ArmorDamage"} {
		if err := srv.Types.ReadObjectType(&things.Thing{Name: "NativeArmedExplosion" + proc, OnDamage: &things.ProcFunc{Name: proc}}); err != nil {
			t.Fatal(err)
		}
	}
	if !srv.Objs.InitHigh(256) {
		t.Fatal("C-owned object allocator")
	}
	t.Cleanup(srv.Objs.FreeObjects)
	for _, playerSource := range []bool{false, true} {
		for _, playerTarget := range []bool{false, true} {
			for _, attack := range []string{"Sword", "Wand", "Hammer"} {
				for _, gate := range []string{"ordinary", "invulnerable", "dead", "no-update"} {
					t.Run(fmt.Sprintf("player-source-%t/player-target-%t/%s/%s", playerSource, playerTarget, attack, gate), func(t *testing.T) {
						v, a, w, armor := srv.Objs.NewObject(&server.ObjectType{}), srv.Objs.NewObject(&server.ObjectType{}), srv.Objs.NewObject(&server.ObjectType{}), srv.Objs.NewObject(&server.ObjectType{})
						pu, freePU := alloc.NewHigh(server.PlayerUpdateData{})
						mu, freeMU := alloc.NewHigh(server.MonsterUpdateData{})
						apu, freeAPU := alloc.NewHigh(server.PlayerUpdateData{})
						amu, freeAMU := alloc.NewHigh(server.MonsterUpdateData{})
						info, freeInfo := alloc.NewHigh(server.Player{})
						ainfo, freeAInfo := alloc.NewHigh(server.Player{})
						hp, freeHP := alloc.NewHigh(server.HealthData{})
						ahp, freeAHP := alloc.NewHigh(server.HealthData{})
						init, freeInit := alloc.NewHigh(server.ModifierInitData{})
						ainit, freeAInit := alloc.NewHigh(server.ModifierInitData{})
						use, freeUse := alloc.NewHigh(server.WandUseData{})
						au, freeAU := alloc.NewHigh(server.WeaponArmorUpdateData{})
						def, freeDef := alloc.NewHigh(server.Modifier{})
						for _, free := range []func(){freePU, freeMU, freeAPU, freeAMU, freeInfo, freeAInfo, freeHP, freeAHP, freeInit, freeAInit, freeUse, freeAU, freeDef} {
							t.Cleanup(free)
						}
						*info, *ainfo = server.Player{PlayerInd: 9}, server.Player{PlayerInd: 10}
						*pu = server.PlayerUpdateData{Player: info, State: server.PlayerState13, ArmorAbsorptionBits: math.Float32bits(.5), LastHitKind: 99, LastHitCode: 77}
						*mu = server.MonsterUpdateData{ArmorAbsorptionBits: math.Float32bits(.5), LastHitKind: 99, LastHitCode: 77}
						*apu = server.PlayerUpdateData{Player: ainfo, State: server.PlayerState13}
						*hp, *ahp = server.HealthData{Cur: 2000, Max: 2000, Baseline: 2000}, server.HealthData{Cur: 100, Max: 100, Baseline: 100}
						v.TypeInd, v.ObjClass, v.ObjSubClass, v.ObjFlags, v.Material, v.UpdateData = 1343, object.Class(2097154), 69650, object.Flags(16777732), 0x4000, unsafe.Pointer(mu)
						if playerTarget {
							v.TypeInd, v.ObjClass, v.ObjSubClass, v.UpdateData = 713, object.Class(2621444), 0, unsafe.Pointer(pu)
						}
						v.HealthData, v.Damage, v.InvFirstItem = hp, srv.Types.ByID("NativeArmedExplosionPlayerDamage").Damage, armor
						a.TypeInd, a.ObjClass, a.ObjSubClass, a.ObjFlags, a.UpdateData = 1343, object.Class(2097154), 69778, object.Flags(16777732), unsafe.Pointer(amu)
						if playerSource {
							a.TypeInd, a.ObjClass, a.ObjSubClass, a.UpdateData = 713, object.Class(2621444), 0, unsafe.Pointer(apu)
						}
						a.PreviousPosition = types.Ptf(32.5, -18.25)
						w.TypeInd, w.ObjClass, w.ObjSubClass, w.ObjFlags, w.InitData = 1174, object.Class(85458944), 256, object.Flags(17301776), unsafe.Pointer(init)
						w.PreviousPosition = types.Ptf(20, 9)
						if attack == "Wand" {
							w.TypeInd, w.ObjClass, w.ObjSubClass, w.UseData.Ptr, use.Flags = 777, object.ClassWand, 0x10000, unsafe.Pointer(use), 2
						}
						if attack == "Hammer" {
							w.TypeInd, w.ObjClass, w.ObjSubClass = 777, object.ClassWeapon, 0x4000
						}
						armor.TypeInd, armor.ObjClass, armor.ObjFlags, armor.Material = 301, object.ClassArmor, object.FlagEquipped|object.FlagEnabled, 0x4000
						armor.InitData, armor.UpdateData, armor.HealthData, armor.InvHolder, armor.Damage = unsafe.Pointer(ainit), unsafe.Pointer(au), ahp, v, srv.Types.ByID("NativeArmedExplosionArmorDamage").Damage
						*def = server.Modifier{TypeInd: 301, DamageCoefficientOrArmor: .5}
						beforeDef := srv.Modif.ArmorDefinitions_611C6C
						srv.Modif.ArmorDefinitions_611C6C = def
						defer func() { srv.Modif.ArmorDefinitions_611C6C = beforeDef }()
						v.TeamVal.ID, a.TeamVal.ID = 2, 1
						if !srv.IsEnemyTo(v, a) {
							t.Fatal("real hostile service")
						}
						switch gate {
						case "invulnerable":
							v.Buffs |= 1 << server.ENCHANT_INVULNERABLE
						case "dead":
							v.ObjFlags |= object.FlagDead
						case "no-update":
							v.ObjFlags |= object.FlagNoUpdate
						}
						for _, ptr := range []unsafe.Pointer{unsafe.Pointer(v), unsafe.Pointer(a), unsafe.Pointer(w), unsafe.Pointer(armor), unsafe.Pointer(pu), unsafe.Pointer(mu), unsafe.Pointer(apu), unsafe.Pointer(amu), unsafe.Pointer(info), unsafe.Pointer(ainfo), unsafe.Pointer(hp), unsafe.Pointer(ahp), unsafe.Pointer(init), unsafe.Pointer(ainit), unsafe.Pointer(use), unsafe.Pointer(au), unsafe.Pointer(def)} {
							if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(ptr) <= math.MaxUint32 {
								t.Fatalf("C-owned record=%p, want >4 GiB", ptr)
							}
						}
						var hpSteps, armorSteps [3]uint16
						for hit := range 3 {
							result := objectDamageDispatchCallNative(v, a, w, 3, object.DamageExplosion)
							marker, kind, carry := mu.LastHitKind, mu.LastHitCode, mu.DamageCarryBits
							if playerTarget {
								marker, kind, carry = pu.LastHitKind, pu.LastHitCode, pu.DamageCarryBits
							}
							if gate == "ordinary" {
								if !result || hp.Cur != []uint16{1999, 1997, 1996}[hit] || ahp.Cur != []uint16{98, 97, 95}[hit] ||
									carry != math.Float32bits([]float32{.5, 0, .5}[hit]) || au.DurabilityCarryBits != 0 || marker != 1 || kind != uint32(w.TypeInd) ||
									v.DamageSource != w || v.DamageOrigin != a.PreviousPosition || v.DamageType != 7 || v.DamageFrame != 1400 || v.PendingSyncMask != math.MaxUint32 || (!playerSource && amu.PendingHitFrame != 1400) {
									t.Fatalf("real C hit=%d result=%t HP=%d armor=%d marker=%d/%d carry=%08x item-carry=%08x", hit, result, hp.Cur, ahp.Cur, marker, kind, carry, au.DurabilityCarryBits)
								}
							} else if result != (gate == "invulnerable") || hp.Cur != 2000 || ahp.Cur != 100 || carry != 0 || marker != 99 || kind != 77 || v.DamageSource != nil || v.DamageFrame != 0 || amu.PendingHitFrame != 0 {
								t.Fatalf("early %s changed HP/armor/prefix or return: %t %d/%d %d/%d", gate, result, hp.Cur, ahp.Cur, marker, kind)
							}
							hpSteps[hit], armorSteps[hit] = hp.Cur, ahp.Cur
						}
						t.Logf("C-owned >4 GiB C->registered PlayerDamage->real armor lookup/EquipDamage/ArmorDamage->DefaultDamage->UnitSetHP player-source=%t player-target=%t weapon=%s gate=%s actual damage=3/type=7 HP=2000->%v armor=100->%v", playerSource, playerTarget, attack, gate, hpSteps, armorSteps)
					})
				}
			}
		}
	}
}
