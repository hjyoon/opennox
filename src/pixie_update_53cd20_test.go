package opennox

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func newPixieUpdateTestWorld(t *testing.T) (*Server, *server.Object, *server.PixieUpdateData) {
	t.Helper()
	s := newSpellBalanceTestServer(t, "PixieReturnTimeout: 2\n")
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	if !s.Objs.InitHigh(2) || s.Walls.InitHigh() == 0 {
		t.Fatal("Pixie world initialization")
	}
	t.Cleanup(s.Walls.Free)
	timeout := memmap.PtrUint32(0x5D4594, pixieReturnTimeoutFramesOffset_833F0C)
	previousTimeout := *timeout
	*timeout = 0
	t.Cleanup(func() { *timeout = previousTimeout })
	pixie := s.Objs.NewObject(&server.ObjectType{})
	pixie.ObjClass = object.ClassMissile
	pixie.MovementSpeed = 3.5
	update := &server.PixieUpdateData{}
	pixie.UpdateData = unsafe.Pointer(update)
	return s, pixie, update
}

func TestPixieUpdate53CD20OwnerReturnPhase(t *testing.T) {
	s, pixie, update := newPixieUpdateTestWorld(t)
	start, end := types.Ptf(300, 300), types.Ptf(420, 428)
	owner := &server.Object{ObjClass: object.ClassPlayer, WorldPosition: end}
	target := &server.Object{ObjClass: object.ClassMonster, WorldPosition: end}
	shadow := &server.Object{
		ObjClass:      object.ClassObstacle,
		ObjFlags:      object.FlagActive | object.FlagShadow,
		WorldPosition: types.Ptf(360, 364),
	}
	shadow.NextPosition = shadow.WorldPosition
	shadow.Shape.Kind = server.ShapeKindCircle
	shadow.Shape.Circle.Radius, shadow.Shape.Circle.RadiusSquared = 8, 64

	pixie.ObjOwner = owner
	update.Target = target

	for _, blocked := range []bool{false, true} {
		if blocked {
			s.Map.AddObjectToIndex(shadow)
		}
		for _, tc := range []struct {
			frame uint32
			check bool
		}{
			{7, false}, {8, true}, {15, true}, {16, false}, {23, false}, {24, true},
			{math.MaxUint32, true}, {0, false},
		} {
			for _, elapsed := range []uint32{60, 61} {
				t.Run(fmt.Sprintf("blocked=%t/frame=%d/elapsed=%d", blocked, tc.frame, elapsed), func(t *testing.T) {
					s.Map.RemoveObjectFromIndex(pixie)
					pixie.ObjFlags = object.FlagActive | object.FlagEnabled
					pixie.WorldPosition = start
					pixie.NextPosition = start
					pixie.PreviousPosition = start
					pixie.NextFacingDirection = 32
					pixie.StateFrame = tc.frame
					s.SetFrame(tc.frame)
					before := tc.frame - elapsed
					update.LastOwnerVisibleFrame = before
					if s.MapTraceVision(pixie, owner) == blocked {
						t.Fatal("owner visibility fixture")
					}
					updatePixie_53CD20(pixie)
					wantPosition, wantSeen := start, before
					if tc.check && !blocked {
						wantSeen = tc.frame
					}
					if tc.check && blocked && elapsed > 60 {
						wantPosition, wantSeen = end, tc.frame
					}
					if got := update.LastOwnerVisibleFrame; got != wantSeen {
						t.Errorf("last owner-visible frame = %d, want %d", got, wantSeen)
					}
					if pixie.WorldPosition != wantPosition || pixie.NextPosition != wantPosition || pixie.PreviousPosition != wantPosition {
						t.Errorf("Pixie current, next and previous positions = %v, %v, %v, want %v", pixie.WorldPosition, pixie.NextPosition, pixie.PreviousPosition, wantPosition)
					}
				})
			}
		}
	}
}

func TestPixieUpdate53CD20StoresOriginalMovementForce(t *testing.T) {
	s, pixie, _ := newPixieUpdateTestWorld(t)
	pixie.ObjFlags = object.FlagActive
	pixie.WorldPosition = types.Ptf(26.123, 19.987)
	pixie.ReferencePos = types.Ptf(120.675, 120.075)
	pixie.NextFacingDirection = 32
	s.SetFrame(5)
	updatePixie_53CD20(pixie)
	if got := pixie.NextFacingDirection; got != 57 {
		t.Errorf("facing = %d, want 57", got)
	}
	// GAME.EXE 0053CF0B, 0053CF1A and 0053CF21 store these raw DWORDs.
	got := [3]uint32{math.Float32bits(pixie.MovementForce.X), math.Float32bits(pixie.MovementForce.Y), math.Float32bits(pixie.LinearDrag)}
	want := [3]uint32{0x3f192e8d, 0x405cb3c3, 0x3f666666}
	if got != want {
		t.Errorf("movement force and drag = %#x, want %#x", got, want)
	}
}

func TestTeleportOwnedPixies4FD090UsesSpellRuntimeType(t *testing.T) {
	s, pixie, _ := newPixieUpdateTestWorld(t)
	spellType := memmap.PtrUint32(0x5D4594, spellRuntimePixieTypeOffset_753920)
	oldSpellType, oldNearbyType := *spellType, nearbyPixieTypeIndex_833F08
	*spellType, nearbyPixieTypeIndex_833F08 = 42, 43
	t.Cleanup(func() { *spellType, nearbyPixieTypeIndex_833F08 = oldSpellType, oldNearbyType })

	spawn, ownerPosition := types.Ptf(300, 300), types.Ptf(420, 428)
	neighbor := &server.Object{
		ObjClass:      object.ClassMissile,
		TypeInd:       43,
		WorldPosition: spawn,
		UpdateData:    unsafe.Pointer(&server.PixieUpdateData{}),
	}
	pixie.TypeInd, pixie.OwnedNext, pixie.WorldPosition = 42, neighbor, spawn
	owner := &server.Object{WorldPosition: ownerPosition, OwnedFirst: pixie}
	s.teleportOwnedPixies_4FD090(owner)
	if pixie.WorldPosition != ownerPosition || neighbor.WorldPosition != spawn {
		t.Fatalf("owned object positions = %v, %v, want %v, %v", pixie.WorldPosition, neighbor.WorldPosition, ownerPosition, spawn)
	}
}
