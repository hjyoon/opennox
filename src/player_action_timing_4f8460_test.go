package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestBowRecoveryUsesOriginalFrameWidth_4F8B76(t *testing.T) {
	consoleCommandTestFlags(t)
	s := &Server{Server: new(server.Server)}
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })
	s.SetTickRate(30)

	for _, tc := range []struct {
		name  string
		start uint32
		now   uint32
		want  server.PlayerState
	}{
		{"normal equality", 100, 130, server.PlayerStateBowRecovery},
		{"normal finish", 100, 131, server.PlayerStateIdle},
		{"rollover equality", 0xfffffffe, 28, server.PlayerStateBowRecovery},
		{"rollover finish", 0xfffffffe, 32, server.PlayerStateIdle},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.SetFrame(tc.now)
			update := &server.PlayerUpdateData{State: server.PlayerStateBowRecovery, Player: new(server.Player)}
			unit := &server.Object{
				ObjClass:   object.ClassPlayer,
				StateFrame: tc.start,
				UpdateData: unsafe.Pointer(update),
			}
			_, _, processControls := s.updatePlayerActionState_4F8100(unit)
			if update.State != tc.want || !processControls {
				t.Fatalf("state = %v, controls = %t, want %v with controls", update.State, processControls, tc.want)
			}
		})
	}
}

func TestPlayerAnimationDividesElapsedDWORD_4F8746(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	unit := &server.Object{StateFrame: 0xfffffffe}
	s.SetFrame(32)
	if frame := s.playerActionAnimationFrame_4F8746(unit, 2); frame != 11 {
		t.Fatalf("animation frame after rollover = %d, want 11", frame)
	}
	unit.StateFrame = 3
	s.SetFrame(1)
	if frame := s.playerActionAnimationFrame_4F8746(unit, 1); frame != 0x7fffffff {
		t.Fatalf("unsigned frame division = %#x, want 0x7fffffff", frame)
	}
}

func TestEliminationRespawnUsesSignedDeathCount_4F909F(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameModeElimination)
	mode := uint16(noxflags.GameModeElimination)
	previousLimit := uint16(legacy.GameModeScoreLimit_40A020(mode))
	dirty := memmap.PtrUint32(0x5D4594, 0x5D5360-0x5D4594)
	previousDirty := *dirty
	t.Cleanup(func() {
		legacy.SetGameModeScoreLimit_409FB0(mode, previousLimit)
		*dirty = previousDirty
	})
	legacy.SetGameModeScoreLimit_409FB0(mode, 4)

	for _, tc := range []struct {
		deaths uint32
		want   bool
	}{{3, false}, {4, true}, {0x7fffffff, true}, {0x80000000, false}, {0xffffffff, false}} {
		if got := playerReachedEliminationDeathLimit_4F906B(&server.Player{DeathCount: tc.deaths}); got != tc.want {
			t.Errorf("deaths %#x reached the limit = %t, want %t", tc.deaths, got, tc.want)
		}
	}
}
