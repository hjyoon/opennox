package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/server"
)

func TestMonsterIdle546850UsesFullElapsedFrame(t *testing.T) {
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
