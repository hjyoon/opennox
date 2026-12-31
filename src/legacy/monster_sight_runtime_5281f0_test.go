package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

type sightTestWorld5281F0 struct {
	Server
	world  *server.Server
	script sightTestScript5281F0
}

func (s *sightTestWorld5281F0) S() *server.Server { return s.world }
func (s *sightTestWorld5281F0) NoxScriptC() NoxScript {
	return &s.script
}

type sightTestScriptBase5281F0 = NoxScript

type sightTestScript5281F0 struct {
	sightTestScriptBase5281F0
	visit func(*server.ScriptCallback, *server.Object, *server.Object, server.ScriptEventType)
}

func (s *sightTestScript5281F0) ScriptCallback(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) unsafe.Pointer {
	s.visit(block, caller, trigger, event)
	return nil
}

func TestMonsterSightCandidateInput5286D0(t *testing.T) {
	previous := GetServer
	t.Cleanup(func() { GetServer = previous })
	GetServer = func() Server {
		t.Fatal("discarded candidate reached the server")
		return nil
	}
	monster := &server.Object{ObjClass: object.ClassMonster}
	player := &server.Object{ObjClass: object.ClassPlayer}
	considerMonsterSightCandidate_5286D0(nil, monster)
	considerMonsterSightCandidate_5286D0(player, nil)
	considerMonsterSightCandidate_5286D0(monster, player)
	considerMonsterSightCandidate_5286D0(monster, monster)
	considerMonsterSightCandidate_5286D0(&server.Object{ObjClass: object.ClassObstacle}, monster)
	for _, flag := range []object.Flags{object.FlagDead, object.FlagDestroyed} {
		player.ObjFlags = flag
		considerMonsterSightCandidate_5286D0(player, monster)
	}
}

func TestMonsterSightReadsClockAfterLossAndAcquisition_5281F0(t *testing.T) {
	world := new(server.Server)
	world.Map.Init()
	t.Cleanup(world.Map.Free)
	if world.Walls.Init() == 0 {
		t.Fatal("initialize the test map's wall index")
	}
	t.Cleanup(world.Walls.Free)
	world.SetTickRate(30)
	const rngSeed = 177
	world.Rand.Logic = prand.New(rngSeed)

	owner := &server.Object{ObjClass: object.ClassPlayer, TypeInd: 1, TeamVal: server.ObjectTeam{ID: 1}}
	rival := &server.Object{ObjClass: object.ClassPlayer, TypeInd: 1, TeamVal: server.ObjectTeam{ID: 2}}
	newMonster := func(netCode uint32, position types.Pointf, controller *server.Object) *server.Object {
		unit := &server.Object{
			ObjClass: object.ClassMonster, ObjFlags: object.FlagActive, TypeInd: 2, NetCode: netCode,
			WorldPosition: position, NextPosition: position, PreviousPosition: position, ObjOwner: controller,
			HealthData: &server.HealthData{Cur: 50, Max: 50}, UpdateData: unsafe.Pointer(new(server.MonsterUpdateData)),
		}
		unit.Shape.Kind = server.ShapeKindCircle
		unit.Shape.Circle.Radius, unit.Shape.Circle.RadiusSquared = 4, 16
		return unit
	}
	observer := newMonster(10, types.Ptf(300, 300), owner)
	hidden := newMonster(11, types.Ptf(428, 396), rival)
	visible := newMonster(12, types.Ptf(365, 240), owner)
	blocker := &server.Object{
		ObjClass: object.ClassObstacle, ObjFlags: object.FlagActive | object.FlagShadow,
		WorldPosition: types.Ptf(364, 348), NextPosition: types.Ptf(364, 348),
	}
	blocker.Shape.Kind = server.ShapeKindCircle
	blocker.Shape.Circle.Radius, blocker.Shape.Circle.RadiusSquared = 16, 256
	for _, indexed := range []*server.Object{observer, hidden, visible, blocker} {
		world.Map.AddObjectToIndex(indexed)
	}
	if !world.IsEnemyTo(observer, hidden) || world.IsEnemyTo(observer, visible) ||
		world.CanInteract(observer, hidden, 0) || !world.CanInteract(observer, visible, 0) {
		t.Fatal("fixture must have one occluded enemy and one visible ally")
	}

	update := observer.UpdateDataMonster()
	update.StatusFlags = object.MonStatusAlert
	update.NextEnemyScanFrame = 100
	update.NextEnemySightSoundFrame = 1000
	update.AppendSightTarget_5287B0(hidden)
	update.CurrentEnemy = hidden

	outer := &sightTestWorld5281F0{world: world}
	var calls []server.ScriptEventType
	outer.script.visit = func(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
		calls = append(calls, event)
		if trigger != observer {
			t.Fatalf("trigger = %p, want observing pet %p", trigger, observer)
		}
		switch event {
		case server.NoxEventMonsterLostEnemy:
			if block != &update.ScriptLostEnemy || caller != hidden || update.CurrentEnemy != hidden {
				t.Fatal("the lost event must run before clearing the current enemy")
			}
			visible.ObjOwner = rival
			world.SetFrame(100)
		case server.NoxEventMonsterSeeEnemy:
			if block != &update.ScriptEnemySighted || caller != visible || update.CurrentEnemy != nil {
				t.Fatal("the sighted event must run before selecting the new enemy")
			}
			world.SetFrame(107)
		default:
			t.Fatalf("unexpected script event %v", event)
		}
	}
	before := GetServer
	GetServer = func() Server { return outer }
	t.Cleanup(func() { GetServer = before })

	world.SetFrame(60)
	UpdateMonsterSight_5281F0(observer)
	if len(calls) != 0 || update.CurrentEnemy != hidden {
		t.Fatal("the periodic line trace must wait past exactly two seconds")
	}
	world.SetFrame(61)
	UpdateMonsterSight_5281F0(observer)
	if len(calls) != 2 || calls[0] != server.NoxEventMonsterLostEnemy || calls[1] != server.NoxEventMonsterSeeEnemy {
		t.Fatalf("script events = %v, want loss followed by acquisition", calls)
	}
	if update.CurrentEnemy != visible || update.PreviousEnemyNetCode != hidden.NetCode {
		t.Fatal("the pet did not switch from the occluded enemy to the newly hostile unit")
	}
	originalRand := prand.New(rngSeed)
	if deadline := 107 + uint32(originalRand.IntClamp(5, 10)); update.LastEnemyScanFrame != 107 ||
		update.LastSightTraceFrame != 107 || update.NextEnemyScanFrame != deadline {
		t.Fatalf("scan/trace/deadline = %d/%d/%d, want 107/107/%d",
			update.LastEnemyScanFrame, update.LastSightTraceFrame, update.NextEnemyScanFrame, deadline)
	}
	if world.Rand.Logic.Index() != originalRand.Index() {
		t.Fatal("the new enemy must consume only the original scan delay draw")
	}

	visible.Buffs |= 1 << server.ENCHANT_CHARMING
	world.SetFrame(108)
	UpdateMonsterSight_5281F0(observer)
	if update.CurrentEnemy != nil || !update.HasSightTarget_528950(visible) || len(calls) != 2 {
		t.Fatal("pending Charm must exclude the visible target without a lost-sight event")
	}
}
