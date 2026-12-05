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

// C-owned synthetic records, not stock-map/GUI possession. The registered
// PlayerDamage dispatcher, ObserveClear/status/CameraUnlock and DamageClear/HP
// bindings are real. No test callback writes the resulting HP or attribution.
func TestPlayerDamageImpactPrefixNative4E17B0(t *testing.T) {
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
	if err := s.Types.ReadObjectType(&things.Thing{Name: "NativeImpactPrefixPlayerDamage", OnDamage: &things.ProcFunc{Name: "PlayerDamage"}}); err != nil {
		t.Fatal(err)
	}
	if !s.Objs.InitHigh(70) {
		t.Fatal("native allocator initialization")
	}
	t.Cleanup(s.Objs.FreeObjects)
	for _, observe := range []bool{false, true} {
		for _, raw := range []int{1, 5, 21} {
			t.Run(fmt.Sprintf("observe-%t/raw-%d", observe, raw), func(t *testing.T) {
				target := s.Objs.NewObject(&server.ObjectType{Damage: s.Types.ByID("NativeImpactPrefixPlayerDamage").Damage})
				source := s.Objs.NewObject(&server.ObjectType{})
				missile := s.Objs.NewObject(&server.ObjectType{})
				ud, freeUD := alloc.NewHigh(server.PlayerUpdateData{})
				player, freePlayer := alloc.NewHigh(server.Player{})
				sourceUD, freeSourceUD := alloc.NewHigh(server.MonsterUpdateData{})
				health, freeHealth := alloc.NewHigh(server.HealthData{})
				for _, free := range []func(){freeUD, freePlayer, freeSourceUD, freeHealth} {
					t.Cleanup(free)
				}
				*player = server.Player{PlayerInd: 7}
				if observe {
					player.StatusFlags, player.CameraFollowTarget = 0x22, source
				}
				*ud = server.PlayerUpdateData{Player: player, State: server.PlayerState13, ArmorAbsorptionBits: math.Float32bits(0.25), DamageCarryBits: math.Float32bits(0.5), LastHitKind: 88, LastHitCode: 77}
				*health = server.HealthData{Cur: 200, Baseline: 200, Max: 200}
				target.ObjClass, target.ObjFlags, target.UpdateData, target.HealthData, target.Material, target.TypeInd = object.ClassPlayer, 0, unsafe.Pointer(ud), health, 0x4000, 71
				source.ObjClass, source.ObjFlags, source.ObjSubClass, source.UpdateData, source.TypeInd = object.ClassMonster, 0, 0x11012, unsafe.Pointer(sourceUD), 777
				missile.ObjClass, missile.TypeInd, missile.PreviousPosition, missile.WorldPosition = object.ClassMissile, 801, types.Ptf(44, 7), types.Ptf(-20, 0)
				for _, pointer := range []unsafe.Pointer{unsafe.Pointer(target), unsafe.Pointer(source), unsafe.Pointer(missile), unsafe.Pointer(ud), unsafe.Pointer(player), unsafe.Pointer(sourceUD), unsafe.Pointer(health)} {
					if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(pointer) <= math.MaxUint32 {
						t.Fatalf("pointer=%p, want above 4 GiB", pointer)
					}
				}
				beforeSource, beforeSourceUD, beforeMissile := *source, *sourceUD, *missile
				beforeSourceUD.PendingHitFrame = 1400
				wantHP := uint16(200 - int(math.RoundToEven(0.75*float64(raw)+0.5)))
				if !target.CallDamage(source, missile, raw, object.DamageImpact) {
					t.Fatal("real native IMPACT dispatcher rejected damage")
				}
				wantStatus, wantUpdate := uint32(0), unsafe.Pointer(nil)
				if observe {
					wantStatus, wantUpdate = 0x20, legacy.Get_nox_xxx_updatePlayer_4F8100()
				}
				if health.Cur != wantHP || health.Baseline != 200 || health.Max != 200 || ud.DamageCarryBits != math.Float32bits(0.25) || ud.LastHitKind != 1 || ud.LastHitCode != 801 || player.StatusFlags != wantStatus || player.CameraFollowTarget != nil || player.ObserveTarget() != nil || target.Update != wantUpdate || target.DamageSource != missile || target.DamageOrigin != missile.PreviousPosition || target.DamageType != uint32(object.DamageImpact) || target.DamageFrame != 1400 || *source != beforeSource || *sourceUD != beforeSourceUD || *missile != beforeMissile {
					t.Fatalf("native IMPACT: HP=%d want=%d status=%x camera=%p update=%p marker=%d/%d carry=%g source-hit=%d", health.Cur, wantHP, player.StatusFlags, player.CameraFollowTarget, target.Update, ud.LastHitKind, ud.LastHitCode, math.Float32frombits(ud.DamageCarryBits), sourceUD.PendingHitFrame)
				}
				t.Logf("real C->IMPACT: target=%p update=%p player=%p source=%p missile=%p raw=%d HP=200->%d observe=%t carry=0.25 marker=1/801 status=%x", target, ud, player, source, missile, raw, wantHP, observe, player.StatusFlags)
			})
		}
	}
}
