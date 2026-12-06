package opennox

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type classicObjectActionFixture struct {
	*classicScriptOwnershipFixture
	updates                  map[string]*server.MonsterUpdateData
	definition               *server.MonsterDef
	waypoint, linkedWaypoint *server.Waypoint
}

func newClassicObjectActionFixture(t *testing.T) *classicObjectActionFixture {
	t.Helper()
	f := &classicObjectActionFixture{
		classicScriptOwnershipFixture: newClassicScriptOwnershipFixture(t),
		updates:                       make(map[string]*server.MonsterUpdateData),
		definition: &server.MonsterDef{
			MeleeAttackRange: 42.25,
			MissileThingName: [64]byte{'A'},
		},
	}
	registerClassicMapTargetTestGroups(t, f.engine, []classicMapTargetTestGroup{
		{21, server.MapGroupGroups, "MissingThenObjects", []uint32{1888, 12, 8}},
		{22, server.MapGroupGroups, "WaypointsThenObjects", []uint32{13, 8}},
	})
	oldEngineFlag := noxflags.GetEngine() & noxflags.EngineShowAI
	noxflags.UnsetEngine(noxflags.EngineShowAI)
	t.Cleanup(func() { noxflags.SetEngine(oldEngineFlag) })
	oldMoverType := legacy.GetMoverTypeIndex_81B128()
	legacy.SetMoverTypeIndex_81B128(777)
	t.Cleanup(func() { legacy.SetMoverTypeIndex_81B128(oldMoverType) })
	oldSightFrame := server.MonsterSightScanOverrideFrame_833B18()
	t.Cleanup(func() { server.SetMonsterSightScanOverrideFrame_833B18(oldSightFrame) })
	for i, name := range []string{"destroyed", "first", "second", "parent_a", "parent_b", "ancestor", "unowned", "matching_extent"} {
		unit := f.objects[name]
		unit.TypeInd = uint16(100 + i)
		unit.WorldPosition = types.Ptf(300.5+float32(i)*11.25, -400.25-float32(i)*17.5)
	}
	for _, name := range []string{"first", "second", "matching_extent"} {
		unit := f.objects[name]
		update, free := alloc.NewHigh(server.MonsterUpdateData{})
		t.Cleanup(free)
		unit.ObjClass, unit.UpdateData = object.ClassMonster, unsafe.Pointer(update)
		f.updates[name] = update
	}
	f.objects["second"].ObjFlags = object.FlagDead
	linked, freeLinked := alloc.NewHigh(server.Waypoint{})
	*linked = server.Waypoint{
		Index: 0x80000008, WorldPosition: types.Ptf(-681.25, 219.125), LinkCount: 1,
	}
	t.Cleanup(freeLinked)
	first, freeFirst := alloc.NewHigh(server.Waypoint{})
	*first = server.Waypoint{
		Index: 0x80000007, WorldPosition: types.Ptf(280.25, -310.5), WpNext: linked,
	}
	t.Cleanup(freeFirst)
	f.waypoint, f.linkedWaypoint, f.engine.WPs.List = first, linked, first
	t.Cleanup(func() { f.engine.WPs.List = nil })
	return f
}

func (f *classicObjectActionFixture) invoke(t *testing.T, builtin asm.Builtin, operands ...uint32) {
	t.Helper()
	f.invokeWithOffset(t, image.Pt(33, -61), builtin, operands...)
}

func (f *classicObjectActionFixture) invokeWithOffset(t *testing.T, offset image.Point, builtin asm.Builtin, operands ...uint32) {
	t.Helper()
	legacy.ClearScriptObjectCache_511E20()
	f.engine.SetFrame(901)
	f.engine.AI.StackChanged = false
	server.SetMonsterSightScanOverrideFrame_833B18(77)
	for _, update := range f.updates {
		*update = server.MonsterUpdateData{
			AIStackIndex: 0, MoveProgressFrame: 51, ActionResetFrame: 93, RoamFlags: 0xdeadbea5, MonsterDef: f.definition,
		}
		update.AIStack[0] = server.AIStackItem{Action: uint32(ai.ACTION_WAIT), Args: [4]uintptr{101, 102, 103, 104}}
		update.AIStack[1] = server.AIStackItem{Args: [4]uintptr{201, 202, 0xabcdef00, 204}}
	}
	vm := &f.engine.Server.NoxScriptVM
	qualifier := fmt.Sprintf("ActionProbe%%Action%%%d%%%d", offset.X, offset.Y)
	program := classicBuiltinTestProgram(qualifier, "", builtin, 0, operands...)
	if err := vm.ReadScript(bytes.NewReader(program)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		for vm.OperandStackDepth() != 0 {
			vm.PopU32()
		}
	}()
	const sentinel uint32 = 0xaabbccdd
	vm.PushU32(sentinel)
	if err := vm.CallByIndex(0, f.objects["parent_a"], f.objects["destroyed"]); err != nil {
		t.Fatal(err)
	}
	if got := vm.OperandStackDepth(); got != 1 || vm.PopU32() != sentinel {
		t.Fatalf("builtin %d changed the prior operand stack", builtin)
	}
}

func TestClassicGroupActionsUseDirectExtentWords(t *testing.T) {
	f := newClassicObjectActionFixture(t)
	for _, tc := range []struct {
		name    string
		builtin asm.Builtin
		args    []uint32
		action  ai.ActionType
	}{
		{"waypoint", asm.BuiltinGroupMove, []uint32{0x80000007}, ai.ACTION_FAR_MOVE_TO},
		{"direction", asm.BuiltinGroupLookAtDirection, []uint32{5}, ai.ACTION_FACE_LOCATION},
		{"position", asm.BuiltinGroupWalk, []uint32{math.Float32bits(12.25), math.Float32bits(-8.5)}, ai.ACTION_FAR_MOVE_TO},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.invoke(t, tc.builtin, append([]uint32{10}, tc.args...)...)
			if f.updates["first"].AIStackHead().Type() != ai.ACTION_WAIT ||
				f.updates["matching_extent"].AIStackHead().Type() != tc.action {
				t.Fatalf("group %d did not act on the object's matching extent", 10)
			}
			if tc.builtin == asm.BuiltinGroupWalk {
				if got := f.updates["matching_extent"].AIStackHead().ArgPos(0); got != types.Ptf(12.25, -8.5) {
					t.Errorf("GroupWalk destination = %v", got)
				}
			}
		})
	}
	f.invoke(t, asm.BuiltinGroupLookAtDirection, 8, 2)
	if f.updates["first"].AIStackIndex != 2 || f.updates["second"].AIStackIndex != 0 {
		t.Fatal("GroupLookAtDirection skipped a duplicate or issued an action to a dead member")
	}
	for _, action := range f.updates["first"].AIStack[1:3] {
		if x, y := action.ArgU32(0), action.ArgU32(1); x != 0x439f6918 || y != 0xc3d46918 {
			t.Errorf("GroupLookAtDirection coordinates = %#08x/%#08x, want the GAME.EXE gameplay words", x, y)
		}
	}
}

func TestClassicGroupActionsTraverseMixedGroups(t *testing.T) {
	f := newClassicObjectActionFixture(t)
	for _, tc := range []struct {
		name    string
		builtin asm.Builtin
		args    []uint32
		action  ai.ActionType
	}{
		{"wander", asm.BuiltinGroupWander, nil, ai.ACTION_ROAM},
		{"hunt", asm.BuiltinCreatureGroupHunt, nil, ai.ACTION_HUNT},
		{"idle", asm.BuiltinCreatureGroupIdle, nil, ai.ACTION_IDLE},
		{"follow", asm.BuiltinCreatureGroupFollow, []uint32{61}, ai.ACTION_ESCORT},
		{"attack", asm.BuiltinGroupAttack, []uint32{61}, ai.ACTION_FIGHT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.invoke(t, tc.builtin, append([]uint32{22}, tc.args...)...)
			if f.updates["first"].AIStackHead().Type() != tc.action ||
				f.updates["second"].AIStackHead().Type() != ai.ACTION_WAIT {
				t.Error("mixed group did not apply the action to the live monster")
			}
		})
	}
	f.invoke(t, asm.BuiltinCreatureGroupFollow, 21, 1200)
	if f.engine.AI.StackChanged {
		t.Error("an absent follow target changed the action stack")
	}
}

func TestClassicScriptWalkPreservesSignedPositionOffset(t *testing.T) {
	f := newClassicObjectActionFixture(t)
	f.invokeWithOffset(t, image.Pt(16777217, -16777217), asm.BuiltinWalk, 21,
		math.Float32bits(-16777216), math.Float32bits(16777216))
	if got := f.updates["first"].AIStackHead().ArgPos(0); got != types.Ptf(1, -1) {
		t.Errorf("Walk destination = %v, want (1, -1)", got)
	}
}

func TestClassicScriptFollowAndAttackResolveActorFirst(t *testing.T) {
	f := newClassicObjectActionFixture(t)
	for _, builtin := range []asm.Builtin{asm.BuiltinCreatureFollow, asm.BuiltinAttack} {
		f.invoke(t, builtin, 1200, 61)
		if legacy.FindCachedScriptObject_511C50(61) != nil {
			t.Errorf("builtin %d resolved the target of an absent actor", builtin)
		}
	}
}

func TestClassicCombatGroupsVisitRemainingObjectMembers(t *testing.T) {
	f := newClassicObjectActionFixture(t)
	const pauseFrames = 0x80000001
	for _, tc := range []struct {
		name       string
		builtin    asm.Builtin
		args       []uint32
		action     ai.ActionType
		wantLevels [4]float32
	}{
		{
			name: "guard", builtin: asm.BuiltinCreatureGroupGuard, action: ai.ACTION_GUARD,
			args: []uint32{math.Float32bits(114.5), math.Float32bits(83.25), math.Float32bits(17.5), math.Float32bits(-24.125), math.Float32bits(233.375)},
		},
		{
			name: "aggression", builtin: asm.BuiltinGroupAggressionLevel, action: ai.ACTION_WAIT,
			args: []uint32{math.Float32bits(0.625)}, wantLevels: [4]float32{0.625, 0.625},
		},
		{
			name: "melee", builtin: asm.BuiltinGroupHitLocation, action: ai.ACTION_MOVE_TO,
			args: []uint32{math.Float32bits(43.125), math.Float32bits(-35.75)},
		},
		{
			name: "missile", builtin: asm.BuiltinGroupHitFarLocation, action: ai.ACTION_MISSILE_ATTACK,
			args: []uint32{math.Float32bits(81.125), math.Float32bits(95.25)},
		},
		{
			name: "retreat", builtin: asm.BuiltinGroupRetreatLevel, action: ai.ACTION_WAIT,
			args: []uint32{math.Float32bits(0.375)}, wantLevels: [4]float32{2: 0.375},
		},
		{
			name: "resume", builtin: asm.BuiltinGroupResumeLevel, action: ai.ACTION_WAIT,
			args: []uint32{math.Float32bits(0.75)}, wantLevels: [4]float32{3: 0.75},
		},
		{name: "run away", builtin: asm.BuiltinGroupRunAway, args: []uint32{61, 15}, action: ai.ACTION_FLEE},
		{name: "pause", builtin: asm.BuiltinGroupPauseObject, args: []uint32{pauseFrames}, action: ai.ACTION_WAIT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, group := range []uint32{21, 22} {
				f.invoke(t, tc.builtin, append([]uint32{group}, tc.args...)...)
				update := f.updates["first"]
				if got := update.AIStackHead().Type(); got != tc.action {
					t.Errorf("group %d action = %v, want %v", group, got, tc.action)
				}
				levels := [4]float32{update.Aggression, update.ConfiguredAggression, update.RetreatLevel, update.ResumeLevel}
				if levels != tc.wantLevels {
					t.Errorf("group %d levels = %v, want %v", group, levels, tc.wantLevels)
				}
				if tc.builtin == asm.BuiltinGroupPauseObject && update.AIStackHead().ArgU32(0) != f.engine.Frame()+pauseFrames {
					t.Errorf("group %d lost the unsigned pause duration", group)
				}
			}
		})
	}
}

func TestClassicRunAwaySkipsLookupWithoutThreat(t *testing.T) {
	f := newClassicObjectActionFixture(t)
	f.invoke(t, asm.BuiltinRunAway, 21, 1200, 23)
	if legacy.FindCachedScriptObject_511C50(21) != nil || f.engine.AI.StackChanged {
		t.Error("RunAway looked up or changed the actor of an absent threat")
	}
	f.invoke(t, asm.BuiltinGroupRunAway, 21, 1200, 23)
	if f.engine.AI.StackChanged {
		t.Error("GroupRunAway changed a group member without a threat")
	}
}

func TestClassicZombieGroupsVisitRemainingObjectMembers(t *testing.T) {
	f := newClassicObjectActionFixture(t)
	zombie, update := f.objects["first"], f.updates["first"]
	predicates := f.engine.TypePredicateRuntime534A10()
	predicates.Write(1, uint32(zombie.TypeInd))
	predicates.Write(2, 1000)
	f.engine.SetFrame(901)
	for _, group := range []uint32{21, 22} {
		zombie.ObjFlags = object.FlagDead | object.FlagNoCollide
		zombie.HealthData = &server.HealthData{Max: 115}
		*update = server.MonsterUpdateData{
			AIStack: [24]server.AIStackItem{{Action: uint32(ai.ACTION_DEAD)}},
		}
		f.classicScriptOwnershipFixture.run(t, asm.BuiltinZombieGroupStayDown, group)
		if !update.StatusFlags.Has(object.MonStatusStayDead) {
			t.Errorf("group %d skipped the zombie's stay-dead flag", group)
		}
		f.classicScriptOwnershipFixture.run(t, asm.BuiltinRaiseZombieGroup, group)
		if update.StatusFlags.Has(object.MonStatusStayDead) || zombie.Flags().HasAny(object.FlagDead|object.FlagNoCollide) ||
			update.AIStackHead().Type() != ai.ACTION_GET_UP || zombie.HealthData.Cur != 115 || zombie.HealthData.Baseline != 115 {
			t.Errorf("group %d did not raise the zombie through the classic builtin", group)
		}
	}
}
