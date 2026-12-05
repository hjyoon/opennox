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
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Synthetic C-owned DefaultDamage records, not PlayerDamage's still-separate
// ray entry or stock-map/GUI ray placement. C dispatch, the registered adapter,
// PlayerSetState, DamageClear and UnitSetHP are production implementations.
// No test callback supplies HP, animation state or hit attribution.
func TestDefaultDamagePlayerZapRayNative4E0B30HPAndHurt(t *testing.T) {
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
	if err := s.Types.ReadObjectType(&things.Thing{Name: "NativePlayerZapRayDefault", OnDamage: &things.ProcFunc{Name: "DefaultDamage"}}); err != nil {
		t.Fatal(err)
	}
	if !s.Objs.InitHigh(180) {
		t.Fatal("native ray allocator initialization")
	}
	t.Cleanup(s.Objs.FreeObjects)
	for _, owner := range []string{"world", "Player", "NPC"} {
		for _, state := range []server.PlayerState{server.PlayerState13, server.PlayerState1, server.PlayerState15} {
			for _, raw := range []int{-7, 0, 1, 19, 20, 500} {
				t.Run(fmt.Sprintf("%s/state-%d/raw-%d", owner, state, raw), func(t *testing.T) {
					target := s.Objs.NewObject(&server.ObjectType{Damage: s.Types.ByID("NativePlayerZapRayDefault").Damage})
					unit, ray := s.Objs.NewObject(&server.ObjectType{}), s.Objs.NewObject(&server.ObjectType{})
					ud, freeUD := alloc.NewHigh(server.PlayerUpdateData{})
					player, freePlayer := alloc.NewHigh(server.Player{})
					sourceUD, freeSourceUD := alloc.NewHigh(server.PlayerUpdateData{})
					sourcePlayer, freeSourcePlayer := alloc.NewHigh(server.Player{})
					npcUD, freeNPCUD := alloc.NewHigh(server.MonsterUpdateData{})
					health, freeHealth := alloc.NewHigh(server.HealthData{})
					for _, free := range []func(){freeUD, freePlayer, freeSourceUD, freeSourcePlayer, freeNPCUD, freeHealth} {
						t.Cleanup(free)
					}
					*player = server.Player{PlayerInd: 7, ArmorEquip: 0x405, WeaponEquip: 0x400}
					*ud = server.PlayerUpdateData{Player: player, State: state, LastHitCode: 77, LastHitKind: 88, ElectricZapFrames: 0x1122, ElectricZapPadding: 0xabcd, ArmorAbsorptionBits: math.Float32bits(0.75), DamageCarryBits: math.Float32bits(0.125)}
					*sourcePlayer = server.Player{PlayerInd: 9}
					*sourceUD = server.PlayerUpdateData{Player: sourcePlayer, State: server.PlayerState13}
					*npcUD = server.MonsterUpdateData{ElectricHitTicks: 66, DamageCarryBits: math.Float32bits(0.25)}
					*health = server.HealthData{Cur: 2000, Baseline: 2000, Max: 2000}
					target.TypeInd, target.ObjClass, target.ObjFlags, target.Material, target.UpdateData, target.HealthData = 71, object.ClassPlayer, 0, 0x4000, unsafe.Pointer(ud), health
					ray.TypeInd, ray.ObjClass, ray.ObjFlags, ray.PreviousPosition = 801, object.ClassLight|object.ClassSimple|object.ClassImmobile|object.ClassVisibleEnable, object.FlagAirborne, types.Ptf(44, 7)
					source := ray
					switch owner {
					case "Player":
						unit.TypeInd, unit.ObjClass, unit.UpdateData = 777, object.ClassPlayer, unsafe.Pointer(sourceUD)
						source, ray.ObjOwner = unit, unit
					case "NPC":
						unit.TypeInd, unit.ObjClass, unit.ObjSubClass, unit.UpdateData = 778, object.ClassMonster, 0x11012, unsafe.Pointer(npcUD)
						source, ray.ObjOwner = unit, unit
					}
					for _, pointer := range []unsafe.Pointer{unsafe.Pointer(target), unsafe.Pointer(unit), unsafe.Pointer(ray), unsafe.Pointer(ud), unsafe.Pointer(player), unsafe.Pointer(sourceUD), unsafe.Pointer(sourcePlayer), unsafe.Pointer(npcUD), unsafe.Pointer(health)} {
						if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(pointer) <= math.MaxUint32 {
							t.Fatalf("native ray pointer=%p, want >4 GiB", pointer)
						}
					}
					if ray.FindOwnerChainPlayer() != source {
						t.Fatal("native ray terminal owner")
					}
					beforeUnit, beforeRay, beforeSourceUD, beforeSourcePlayer, beforePlayer := *unit, *ray, *sourceUD, *sourcePlayer, *player
					if !target.CallDamage(source, ray, raw, object.DamageZapRay) {
						t.Fatal("real C DefaultDamage ray dispatch returned false")
					}
					wantState, wantHP := state, uint16(2000-raw)
					if state == server.PlayerState13 && raw >= 20 {
						wantState = server.PlayerStateRecoil
					}
					if health.Cur != wantHP || health.Max != 2000 || health.Baseline != 2000 || target.PendingSyncMask != math.MaxUint32 || target.DamageSource != ray || target.DamageOrigin != ray.PreviousPosition || target.DamageType != 16 || target.DamageFrame != 1400 || ud.State != wantState || ud.LastHitCode != 77 || ud.LastHitKind != 88 || ud.ElectricZapFrames != 0x1122 || ud.ElectricZapPadding != 0xabcd || ud.ArmorAbsorptionBits != math.Float32bits(0.75) || ud.DamageCarryBits != math.Float32bits(0.125) || *player != beforePlayer || *unit != beforeUnit || *ray != beforeRay || *sourceUD != beforeSourceUD || *sourcePlayer != beforeSourcePlayer || npcUD.ElectricHitTicks != 66 || npcUD.DamageCarryBits != math.Float32bits(0.25) {
						t.Fatalf("native default Player ray HP=%d want=%d state=%d want=%d marker=%d/%d armor/carry=%g/%g", health.Cur, wantHP, ud.State, wantState, ud.LastHitKind, ud.LastHitCode, math.Float32frombits(ud.ArmorAbsorptionBits), math.Float32frombits(ud.DamageCarryBits))
					}
					if wantState == server.PlayerStateRecoil && (ud.PreviousState != state || ud.RecoilStartFrame != 1400 || target.StateFrame != 1400) {
						t.Fatal("real PlayerSetState animation/frame stores")
					}
					if owner == "NPC" && s.IsEnemyTo(target, source) && npcUD.PendingHitFrame != 1400 {
						t.Fatal("native NPC source first-hit latch")
					}
					t.Logf("C->DefaultDamage->PlayerSetState/UnitSetHP: target=%p update=%p player=%p source=%p ray=%p owner=%s raw=%d HP=2000->%d state=%d->%d markers=88/77 armor=0.75 carry=0.125", target, ud, player, source, ray, owner, raw, wantHP, state, wantState)
				})
			}
		}
	}
}
