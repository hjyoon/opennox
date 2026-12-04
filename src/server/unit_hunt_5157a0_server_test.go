package server

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestUnitHuntNative5157A0StackAndUnrelatedFlags(t *testing.T) {
	s := NewHigh(nil, nil, strman.New())
	t.Cleanup(s.Close)
	if !s.Objs.InitHigh(1) {
		t.Fatal("cannot initialize server object allocator")
	}
	t.Cleanup(s.Objs.FreeObjects)
	unit := s.Objs.NewObject(&ObjectType{})
	update, free := alloc.NewHigh(MonsterUpdateData{})
	t.Cleanup(free)
	unit.ObjClass, unit.UpdateData = object.ClassMonster, unsafe.Pointer(update)
	if unsafe.Sizeof(uintptr(0)) == 8 &&
		(uintptr(unsafe.Pointer(unit)) <= math.MaxUint32 || uintptr(unit.UpdateData) <= math.MaxUint32) {
		t.Fatalf("native pointers below 4 GiB: object=%p update=%p", unit, update)
	}
	s.SetFrame(901)
	for _, flags := range []object.Flags{0, object.FlagNoUpdate, object.FlagDestroyed} {
		unit.ObjFlags = flags
		*update = MonsterUpdateData{
			AIStackIndex: 1, DetailedPathCount: 2, DetailedPathIndex: 67, WaypointCount: 74, WaypointIndex: 91,
			AnimationFrameCount: 7, AnimationFrame: 1, AnimationFrameTicks: 2, AnimationFinished: 3,
			MoveProgressFrame: 124, ActionResetFrame: 137,
		}
		update.AIStack[0] = AIStackItem{Action: uint32(ai.ACTION_WAIT), Args: [4]uintptr{1, 2, 3, 4}}
		update.AIStack[1].Action = uint32(ai.DEPENDENCY_TIME)
		s.AI.StackChanged = false
		s.UnitHunt5157A0(unit)
		if update.AIStackIndex != 0 || update.AIStack[0].Type() != ai.ACTION_HUNT ||
			update.AIStack[0].Args != ([4]uintptr{1, 2, 3, 4}) || update.AIStack[0].Started != 0 || !s.AI.StackChanged {
			t.Fatalf("flags=%#x stack=%+v index=%d changed=%t", flags, update.AIStack[0], update.AIStackIndex, s.AI.StackChanged)
		}
		if update.DetailedPathCount != 0 || update.DetailedPathIndex != 0 || update.WaypointCount != 0 || update.WaypointIndex != 0 ||
			update.AnimationFrameCount != 7 || update.AnimationFrame != 0 || update.AnimationFrameTicks != 0 || update.AnimationFinished != 0 ||
			update.MoveProgressFrame != 901 || update.ActionResetFrame != 901 {
			t.Fatal("Hunt did not preserve the real action-reset state")
		}
	}
}

func TestUnitHuntNative5157A0GatesBeforeUpdateData(t *testing.T) {
	UnitHunt5157A0(nil)
	UnitHunt5157A0(&Object{ObjClass: object.ClassPlayer})
	UnitHunt5157A0(&Object{ObjClass: object.ClassMonster, ObjFlags: object.FlagDead})
}

func TestUnitHuntNative5157A0DoesNotHideMissingUpdateData(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("eligible monster's missing UpdateData fault was hidden")
		}
	}()
	UnitHunt5157A0(&Object{ObjClass: object.ClassMonster})
}

func TestUnitHuntNativeLayout5157A0(t *testing.T) {
	wantSize, wantClass, wantFlags := uintptr(780), uintptr(8), uintptr(16)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantSize, wantClass, wantFlags = 928, 12, 20
	}
	if unsafe.Sizeof(Object{}) != wantSize || unsafe.Offsetof(Object{}.ObjClass) != wantClass ||
		unsafe.Offsetof(Object{}.ObjFlags) != wantFlags {
		t.Fatalf("%s/%s native Object layout: size=%d class=%d flags=%d", runtime.GOOS, runtime.GOARCH,
			unsafe.Sizeof(Object{}), unsafe.Offsetof(Object{}.ObjClass), unsafe.Offsetof(Object{}.ObjFlags))
	}
}
