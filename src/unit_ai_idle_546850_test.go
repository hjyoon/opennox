package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

func newMonsterIdleTestWorld546850(t *testing.T) (*Server, *server.Object) {
	t.Helper()
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	if !s.Objs.Init(1) {
		t.Fatal("failed to initialize object allocation")
	}
	t.Cleanup(s.Objs.FreeObjects)

	unit := s.Objs.NewObject(&server.ObjectType{})
	update := new(server.MonsterUpdateData)
	unit.ObjClass, unit.TypeInd = object.ClassMonster, 1
	unit.UpdateData = unsafe.Pointer(update)
	unit.Buffs = 1 << server.ENCHANT_ANTI_MAGIC
	update.ScriptLookingForEnemy.Func = -1
	s.SetTickRate(30)
	return s, unit
}

func TestMonsterIdle546850UsesFullElapsedFrame(t *testing.T) {
	s, unit := newMonsterIdleTestWorld546850(t)
	update := unit.UpdateDataMonster()
	calls := 0
	unit.OnUnitIdle(func() { calls++ })
	for _, tc := range []struct {
		name                string
		start, frame, delay uint32
		wantCalls           int
	}{
		{"before delay", 12, 41, 30, 0},
		{"at delay", 12, 42, 0xabcd001e, 1},
		{"after delay", 12, 43, 30, 0},
		{"after 16-bit wrap", 12, 42 + 65536, 30, 0},
		{"after frame counter wrap", 0xfffffff0, 14, 30, 1},
		{"negative delay is sign extended", 12, 12 + 65535, 0xffff, 0},
		{"sign-extended delay matches dword", 12, 11, 0xffff, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls = 0
			update.IdleCallbackDelayFrames = tc.delay
			update.AIStackHead().Args[0] = uintptr(tc.start)
			s.SetFrame(tc.frame)
			AIActionIdle{}.Update(unit)
			if calls != tc.wantCalls {
				t.Fatalf("idle callbacks = %d, want %d", calls, tc.wantCalls)
			}
		})
	}
}

func TestMonsterIdle546850FacesOnlyAfterAnOrderedPositionChange(t *testing.T) {
	s, unit := newMonsterIdleTestWorld546850(t)
	update := unit.UpdateDataMonster()
	unit.PreviousPosition = types.Ptf(300, 300)
	unordered := math.Float32frombits(0x7fc12345)
	for _, tc := range []struct {
		name    string
		current types.Pointf
		elapsed uint32
		want    ai.ActionType
	}{
		{"unordered X and equal Y", types.Ptf(unordered, 300), 16, ai.ACTION_IDLE},
		{"unordered Y and equal X", types.Ptf(300, unordered), 16, ai.ACTION_IDLE},
		{"unordered X and different Y", types.Ptf(unordered, 301), 16, ai.ACTION_FACE_LOCATION},
		{"different X and unordered Y", types.Ptf(299, unordered), 16, ai.ACTION_FACE_LOCATION},
		{"exact half-second", types.Ptf(299, 299), 15, ai.ACTION_IDLE},
	} {
		t.Run(tc.name, func(t *testing.T) {
			update.AIStack[0] = server.AIStackItem{Action: uint32(ai.ACTION_IDLE)}
			update.ActionResetFrame = 100
			s.SetFrame(update.ActionResetFrame + tc.elapsed)
			unit.WorldPosition = tc.current
			AIActionIdle{}.Update(unit)
			action := update.AIStackHead()
			if got := action.Type(); got != tc.want {
				t.Fatalf("idle scheduled %v, want %v", got, tc.want)
			}
			if tc.want == ai.ACTION_FACE_LOCATION && action.ArgPos(0) != unit.PreviousPosition {
				t.Errorf("turn position = %v, want %v", action.ArgPos(0), unit.PreviousPosition)
			}
		})
	}
}
