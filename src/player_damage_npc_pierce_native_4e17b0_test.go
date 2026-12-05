package opennox

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

// This is a synthetic NPC/armor fixture, not a stock-map assertion. It uses
// the registered production PlayerDamage callback, actual C armor-definition
// lookup, native armor/HP damage and the real facing test. No damage, armor,
// ownership, health or durability callback is substituted. All records and
// links crossing those C boundaries are C-owned native-width allocations.
// The outgoing owner-HP transport alone is captured to verify the wire packet.
func TestPlayerDamageNPCPierceNative4E17B0HPAndDurability(t *testing.T) {
	handles.InitHigh()
	t.Cleanup(handles.Release)
	base := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(base.Close)
	s := &Server{Server: base}
	oldServer, oldGetServer := noxServer, legacy.GetServer
	noxServer, legacy.GetServer = s, func() legacy.Server { return s }
	t.Cleanup(func() { noxServer, legacy.GetServer = oldServer, oldGetServer })
	oldGame, oldEngine, oldGameplay := noxflags.GetGame(), noxflags.GetEngine(), noxflags.GetGamePlay()
	noxflags.UnsetGame(oldGame)
	noxflags.UnsetEngine(oldEngine)
	noxflags.UnsetGamePlay(oldGameplay)
	noxflags.SetGamePlay(noxflags.GameplayFlag1)
	// NPCs must take damage even when the player-only GodMode flag is set.
	noxflags.SetEngine(noxflags.EngineGodMode)
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.UnsetEngine(noxflags.GetEngine())
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGame(oldGame)
		noxflags.SetEngine(oldEngine)
		noxflags.SetGamePlay(oldGameplay)
	})
	s.SetFrame(1400)
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	s.FreeObjectTypes()
	t.Cleanup(s.FreeObjectTypes)
	for _, callback := range []string{"PlayerDamage", "ArmorDamage"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: "NativeNPCPierce" + callback, OnDamage: &things.ProcFunc{Name: callback}}); err != nil {
			t.Fatal(err)
		}
	}
	if !s.Objs.InitHigh(80) {
		t.Fatal("native allocator initialization")
	}
	t.Cleanup(s.Objs.FreeObjects)
	for _, playerSource := range []bool{false, true} {
		for _, pure := range []bool{false, true} {
			for _, defense := range []string{"none", "ordinary rear", "Reflect Shield rear"} {
				t.Run(fmt.Sprintf("player-source-%t/pure-%t/%s", playerSource, pure, defense), func(t *testing.T) {
					newObject := func(callback string, ind uint16) *server.Object {
						def := &server.ObjectType{}
						if callback != "" {
							def.Damage = s.Types.ByID("NativeNPCPierce" + callback).Damage
						}
						obj := s.Objs.NewObject(def)
						obj.TypeInd, obj.ObjFlags = ind, 0
						return obj
					}
					target, source, arrow := newObject("PlayerDamage", 71), newObject("", 72), newObject("", 529)
					item, owner := newObject("ArmorDamage", 74), newObject("", 75)
					ud, freeUD := alloc.NewHigh(server.MonsterUpdateData{})
					sourceUD, freeSourceUD := alloc.NewHigh(server.MonsterUpdateData{})
					sourcePlayerUD, freeSourcePlayerUD := alloc.NewHigh(server.PlayerUpdateData{})
					sourcePlayer, freeSourcePlayer := alloc.NewHigh(server.Player{})
					playerUD, freePlayerUD := alloc.NewHigh(server.PlayerUpdateData{})
					player, freePlayer := alloc.NewHigh(server.Player{})
					initData, freeInit := alloc.NewHigh(server.ModifierInitData{})
					weaponInit, freeWeaponInit := alloc.NewHigh(server.ModifierInitData{})
					itemUD, freeItemUD := alloc.NewHigh(server.WeaponArmorUpdateData{})
					npcHP, freeHP := alloc.NewHigh(server.HealthData{})
					itemHP, freeItemHP := alloc.NewHigh(server.HealthData{})
					armorDef, freeDef := alloc.NewHigh(server.Modifier{})
					for _, free := range []func(){freeUD, freeSourceUD, freeSourcePlayerUD, freeSourcePlayer, freePlayerUD, freePlayer, freeInit, freeWeaponInit, freeItemUD, freeHP, freeItemHP, freeDef} {
						t.Cleanup(free)
					}
					*ud = server.MonsterUpdateData{ArmorAbsorptionBits: math.Float32bits(0.25), LastHitKind: 99, LastHitCode: 77, ElectricHitTicks: 0x34}
					*sourceUD, *playerUD, *player, *initData, *itemUD = server.MonsterUpdateData{}, server.PlayerUpdateData{}, server.Player{}, server.ModifierInitData{}, server.WeaponArmorUpdateData{}
					*sourcePlayer, *sourcePlayerUD = server.Player{PlayerInd: 8}, server.PlayerUpdateData{Player: sourcePlayer, State: server.PlayerState13, ArmorAbsorptionBits: math.Float32bits(0.125)}
					*npcHP, *itemHP = server.HealthData{Cur: 60, Max: 60}, server.HealthData{Cur: 3, Max: 3}
					*armorDef = server.Modifier{TypeInd: uint32(item.TypeInd), DamageCoefficientOrArmor: 0.25}
					previousArmorDef := s.Modif.ArmorDefinitions_611C6C
					s.Modif.ArmorDefinitions_611C6C = armorDef
					t.Cleanup(func() { s.Modif.ArmorDefinitions_611C6C = previousArmorDef })
					target.ObjClass, target.ObjSubClass, target.Material = object.ClassMonster, 0x11012, 0x4000
					target.UpdateData, target.HealthData = unsafe.Pointer(ud), npcHP
					source.ObjClass, source.UpdateData = object.ClassMonster, unsafe.Pointer(sourceUD)
					if playerSource {
						source.ObjClass, source.UpdateData = object.ClassPlayer, unsafe.Pointer(sourcePlayerUD)
					}
					source.PreviousPosition = types.Ptf(44, 7)
					owner.ObjClass, owner.UpdateData, playerUD.Player = object.ClassPlayer, unsafe.Pointer(playerUD), player
					// Model a player-owned NPC. GameplayFlag1 admits ranged damage
					// from either unit source; only a hostile MONSTER source has
					// the monster hit-time latch, never a PLAYER update.
					target.ObjOwner, owner.OwnedFirst = owner, target
					player.PlayerInd, target.NetCode = 7, 0x1234
					ownerReports := 0
					previousSend := s.NetSendPacketXxx
					s.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
						wantPacket := [4]byte{65, 0x34, 0x12, byte(npcHP.Cur >> 1)}
						if recipient != 7 || len(packet) != 4 || [4]byte(packet) != wantPacket || related != nil || remove != 1 || sequence != 1 {
							t.Fatalf("native owner HP report: recipient=%d packet=%x related=%p remove=%d sequence=%d", recipient, packet, related, remove, sequence)
						}
						ownerReports++
						return 1
					}
					t.Cleanup(func() { s.NetSendPacketXxx = previousSend })
					arrow.ObjClass, arrow.ObjSubClass = object.Class(0x05200001), 0x10
					arrow.InitData = unsafe.Pointer(weaponInit)
					if pure {
						arrow.ObjClass = object.ClassMissile
					}
					arrow.ObjOwner = source
					arrow.PreviousPosition, arrow.WorldPosition = types.Ptf(-20, 0), types.Ptf(20, 0)
					arrow.HorizontalVelocity, arrow.FacingDirection = types.Ptf(4, 0), 0
					item.ObjClass, item.ObjSubClass, item.ObjFlags = object.ClassArmor, 2, object.FlagEquipped
					item.HealthData, item.UpdateData, item.InitData = itemHP, unsafe.Pointer(itemUD), unsafe.Pointer(initData)
					target.InvFirstItem, item.InvHolder = item, target
					ud.AIStack[0].Action = uint32(ai.ACTION_GUARD)
					if defense == "ordinary rear" {
						ud.ArmorEquipFlags, ud.AIStack[0].Action = 0x1000000, uint32(ai.ACTION_BLOCK_ATTACK)
						if legacy.Nox_server_testTwoPointsAndDirection_4E6E50(target.WorldPosition, int16(target.FacingDirection), arrow.PreviousPosition)&1 != 0 {
							t.Fatal("ordinary shield fixture is not a rear attack")
						}
					} else if defense == "Reflect Shield rear" {
						target.Buffs = 1 << server.ENCHANT_REFLECTIVE_SHIELD
						arrow.WorldPosition, arrow.PreviousPosition = types.Ptf(-20, 0), types.Ptf(20, 0)
						if legacy.Nox_server_testTwoPointsAndDirection_4E6E50(target.WorldPosition, int16(target.FacingDirection), arrow.WorldPosition)&1 != 0 {
							t.Fatal("Reflect Shield fixture is not a rear attack")
						}
					}
					if !playerSource && !s.IsEnemyTo(target, source) {
						t.Fatal("fixture monster must be hostile to the player-owned NPC")
					}
					for _, pointer := range []unsafe.Pointer{unsafe.Pointer(target), unsafe.Pointer(source), unsafe.Pointer(arrow), unsafe.Pointer(item), unsafe.Pointer(owner), target.UpdateData, source.UpdateData, arrow.InitData, item.UpdateData, item.InitData, owner.UpdateData, unsafe.Pointer(player), unsafe.Pointer(sourcePlayer), unsafe.Pointer(sourcePlayerUD), unsafe.Pointer(npcHP), unsafe.Pointer(itemHP), unsafe.Pointer(armorDef)} {
						if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(pointer) <= math.MaxUint32 {
							t.Fatalf("pointer=%p, want above 4 GiB", pointer)
						}
					}
					beforeSource, beforeSourcePlayerUD, beforeSourcePlayer := *source, *sourcePlayerUD, *sourcePlayer
					beforeArrow, beforeAction, beforeBuffs := *arrow, ud.AIStack[0], target.Buffs
					beforeDeleted := s.Objs.PendingDeletionList
					for hit, carry := range []float32{0.25, 0.5, 0.75} {
						if !target.CallDamage(source, arrow, 3, object.DamageImpale) {
							t.Fatalf("registered hit %d rejected", hit)
						}
						wantHP, wantArmor := []uint16{58, 56, 54}[hit], []uint16{2, 1, 0}[hit]
						wantPos := source.PreviousPosition
						if pure {
							wantPos = arrow.PreviousPosition
						}
						wantInventory, wantHolder, wantDeleted := item, target, beforeDeleted
						if wantArmor == 0 {
							wantInventory, wantHolder, wantDeleted = nil, nil, item
							if !item.Flags().Has(object.FlagDestroyed) || item.Flags().Has(object.FlagEquipped) || item.NextPendingDeletion != beforeDeleted || item.DeletionMarkedFrame != 1400 {
								t.Fatalf("broken armor flags=%x deleted=%d/%p, want frame 1400/previous head %p", item.ObjFlags, item.DeletionMarkedFrame, item.NextPendingDeletion, beforeDeleted)
							}
						}
						if npcHP.Cur != wantHP || itemHP.Cur != wantArmor || ud.DamageCarryBits != math.Float32bits(carry) || itemUD.DurabilityCarryBits != 0 ||
							ud.LastHitKind != 1 || ud.LastHitCode != uint32(arrow.TypeInd) || ud.ElectricHitTicks != 0x34 || !ud.StatusFlags.Has(object.MonStatusInjured) ||
							target.DamageSource != arrow || target.DamageType != 3 || target.DamageFrame != 1400 || target.DamageOrigin != wantPos || target.PendingSyncMask != math.MaxUint32 ||
							item.DamageSource != arrow || item.DamageType != 3 || item.DamageFrame != 1400 || (!playerSource && sourceUD.PendingHitFrame != 1400) ||
							(playerSource && (*source != beforeSource || *sourcePlayerUD != beforeSourcePlayerUD || *sourcePlayer != beforeSourcePlayer)) ||
							*arrow != beforeArrow || ud.AIStack[0] != beforeAction || target.Buffs != beforeBuffs || target.InvFirstItem != wantInventory || item.InvHolder != wantHolder || target.ObjOwner != owner || owner.OwnedFirst != target || ownerReports != hit+1 || s.Objs.PendingDeletionList != wantDeleted {
							t.Fatalf("hit=%d HP=%d armor=%d carry=%g NPC marker=%d/%d item source=%p", hit, npcHP.Cur, itemHP.Cur, math.Float32frombits(ud.DamageCarryBits), ud.LastHitKind, ud.LastHitCode, item.DamageSource)
						}
					}
					t.Logf("registered NPC PIERCE player-source=%t: target=%p arrow=%p armor=%p native definition=%p HP=60->58->56->54 armor=3->2->1->0 carry=0.25,0.5,0.75", playerSource, target, arrow, item, armorDef)
				})
			}
		}
	}
}
