package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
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
			_, _, processControls := s.updatePlayerActionState_4F847B(unit)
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

func TestPlayerFootstepAnimationFramesMatchOriginal_4F8CC2(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	previousServer := noxServer
	noxServer = &Server{Server: new(server.Server)}
	noxServer.SetFrame(100)
	t.Cleanup(func() { noxServer = previousServer })

	// These frame pairs were read from the run and walk branches of GAME.EXE.
	for _, tc := range []struct {
		name              string
		frame, netCode    uint32
		delay, count      int
		current, previous uint32
	}{
		{"run step", 1, 1, 0, 12, 2, 1},
		{"walk step", 2, 1, 0, 12, 3, 2},
		{"no new frame between steps", 19, 0, 1, 12, 9, 9},
		{"unsigned high bit", 0x80000000, 31, 0, 13, 3, 2},
		{"run clock wraps", 0xfffffffd, 5, 0, 12, 2, 1},
		{"walk clock wraps", 0xfffffffe, 5, 0, 12, 3, 2},
		{"previous frame wraps to max", 0xffffffff, 1, 3, 13, 0, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.SetFrame(tc.frame)
			current, previous := s.playerFootstepAnimationFrames_4F8CC2(tc.netCode, tc.delay, tc.count)
			if current != tc.current || previous != tc.previous {
				t.Fatalf("animation frames = (%d, %d), want (%d, %d)", current, previous, tc.current, tc.previous)
			}
		})
	}
}

func TestPlayerDirectionalForcesMatchOriginal_4F8E10And4F9290(t *testing.T) {
	// The reference values are the binary32 stores from GAME.EXE after startup.
	for _, tc := range []struct {
		direction      server.Dir16
		speed          float32
		force          types.Pointf
		movement, jump [2]uint32
	}{
		{0, 2.5, types.Ptf(1, -2), [2]uint32{0x40600000, 0xc0000000}, [2]uint32{0x40a00000, 0}},
		{1, 1.4, types.Ptf(0.1, -0.2), [2]uint32{0x3fbff22e, 0xbe299e21}, [2]uint32{0x40332561, 0x3d8cbaae}},
		{37, 2.45, types.Ptf(1.3, 3.8), [2]uint32{0x4033ab16, 0x40b76807}, [2]uint32{0x4040efc6, 0x407739b6}},
		{96, 2.3, types.Ptf(-3.8, 0.15), [2]uint32{0xc0ada49f, 0x3fe35f4a}, [2]uint32{0xc0502c17, 0x40502c17}},
		{191, 1.625, types.Ptf(-1.2, 3.1), [2]uint32{0xbf9eb45f, 0x3fbcdcd5}, [2]uint32{0xbda358af, 0xc04feff6}},
		{255, 1.35, types.Ptf(-1.7, 1.8), [2]uint32{0xbeb3687f, 0x3fe228c5}, [2]uint32{0x402cbf7a, 0xbd87b404}},
	} {
		unit := &server.Object{
			NextFacingDirection: tc.direction,
			FacingDirection:     tc.direction,
			MovementSpeed:       tc.speed,
			MovementForce:       tc.force,
		}
		accumulatePlayerMovementForce_4F8E10(unit)
		if got := [2]uint32{math.Float32bits(unit.MovementForce.X), math.Float32bits(unit.MovementForce.Y)}; got != tc.movement {
			t.Errorf("movement force at direction %d = %08x, want %08x", tc.direction, got, tc.movement)
		}
		setPlayerJumpMovementForce_4F9290(unit)
		if got := [2]uint32{math.Float32bits(unit.MovementForce.X), math.Float32bits(unit.MovementForce.Y)}; got != tc.jump {
			t.Errorf("jump force at direction %d = %08x, want %08x", tc.direction, got, tc.jump)
		}
	}
}

func TestEliminationRespawnUsesSignedDeathCount_4F909F(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameModeElimination)
	mode := uint16(noxflags.GameModeElimination)
	s := &Server{Server: server.New(nil, nil, nil)}
	t.Cleanup(s.Server.Close)
	legacy.SetGameModeScoreLimitInWorld_409FB0(s.Server, mode, 4)

	for _, tc := range []struct {
		deaths uint32
		want   bool
	}{{3, false}, {4, true}, {0x7fffffff, true}, {0x80000000, false}, {0xffffffff, false}} {
		if got := s.playerReachedEliminationDeathLimit_4F906B(&server.Player{DeathCount: tc.deaths}); got != tc.want {
			t.Errorf("deaths %#x reached the limit = %t, want %t", tc.deaths, got, tc.want)
		}
	}
}
