package server

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func newDirectedVisionMap(t *testing.T) *Server {
	t.Helper()
	s := &Server{}
	s.Map.Init()
	s.Walls.byPos = make([]*Wall, wallsPerBucket*WallGridSize)
	t.Cleanup(s.Map.Free)
	return s
}

func directedVisionUnit(pos types.Pointf) *Object {
	u := &Object{ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive, WorldPosition: pos, NextPosition: pos}
	u.Shape.Kind = ShapeKindCircle
	u.Shape.Circle.Radius, u.Shape.Circle.RadiusSquared = 4, 16
	return u
}

func TestMapTraceVision537110VisitsLaterCandidatesAfterOcclusion(t *testing.T) {
	s := newDirectedVisionMap(t)
	s.Map.rectQueryGenerations[0] = 13
	// Register these circles in the order used by the original run. The
	// blocker occupies the first candidate-list position along the scan.
	far := indexRectProbe_517C10(&s.Map, types.Ptf(396.6, 393.04), 3)
	observer := indexRectProbe_517C10(&s.Map, types.Ptf(270, 280), 4)
	target := indexRectProbe_517C10(&s.Map, types.Ptf(425, 437), 4)
	blocker := indexRectProbe_517C10(&s.Map, types.Ptf(293.25, 303.55), 6)
	middle := indexRectProbe_517C10(&s.Map, types.Ptf(346.4, 355.36), 4)
	objects := []*Object{far, observer, target, blocker, middle}
	for _, obj := range objects {
		obj.ObjFlags |= object.FlagShadow
	}

	if s.MapTraceVision(observer, target) {
		t.Fatal("vision passed through the first circle")
	}
	for _, obj := range objects {
		if want := [2]uint32{14, 0}; obj.RectVisitGenerations != want {
			t.Errorf("object at %v: generations=%v want=%v", obj.Pos(), obj.RectVisitGenerations, want)
		}
	}
}

func TestMapTraceVisionDoorCoordinateSpills(t *testing.T) {
	// These positions cross binary32 precision boundaries when the door
	// offsets are applied. The expected words are from GAME.EXE.
	position := types.Ptf(math.Float32frombits(0x417fffff), math.Float32frombits(0x43ffffff))
	endpoint := openDoorSightEndpoint_537136(position, DoorSize(5))
	if got, want := [2]uint32{math.Float32bits(endpoint.X), math.Float32bits(endpoint.Y)}, [2]uint32{0x4197ffff, 0x43f87fff}; got != want {
		t.Errorf("open door endpoint = %#x, want %#x", got, want)
	}
	edge := closedDoorSightEdge_537279(position, DoorSize(0))
	got := [4]uint32{math.Float32bits(edge.Min.X), math.Float32bits(edge.Min.Y), math.Float32bits(edge.Max.X), math.Float32bits(edge.Max.Y)}
	if want := [4]uint32{0x4196ffff, 0x4400b7ff, 0xc0e00004, 0x43f47ffe}; got != want {
		t.Errorf("closed door edge = %#x, want %#x", got, want)
	}
}

func TestMapTraceVisionDirectedIndexedObstacles(t *testing.T) {
	for _, descending := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			for _, kind := range []string{"box-on-ray", "box-off-ray", "box-not-shadow", "circle-on-ray", "circle-off-ray", "circle-unordered-radius", "door-on-ray", "door-off-ray", "door-open-subclass", "unsupported-shape"} {
				t.Run(fmt.Sprintf("descending-%t/reverse-%t/%s", descending, reverse, kind), func(t *testing.T) {
					s := newDirectedVisionMap(t)
					from, to := types.Ptf(300, 300), types.Ptf(428, 396)
					if descending {
						from.Y, to.Y = to.Y, from.Y
					}
					point := from.Add(to.Sub(from).Mul(0.25))
					want := true
					it := &Object{ObjClass: object.ClassObstacle, ObjFlags: object.FlagActive | object.FlagShadow, WorldPosition: point, NextPosition: point}
					it.Shape.Kind = ShapeKindBox
					it.Shape.Box.Width, it.Shape.Box.Height = 16, 16
					it.Shape.Box.Calc()
					switch kind {
					case "box-on-ray":
						want = false
					case "box-off-ray":
						it.WorldPosition.Y = 696 - point.Y
					case "box-not-shadow":
						it.ObjFlags &^= object.FlagShadow
					case "circle-on-ray", "circle-off-ray", "circle-unordered-radius":
						it.Shape.Kind = ShapeKindCircle
						it.Shape.Circle.Radius, it.Shape.Circle.RadiusSquared = 8, 64
						want = kind == "circle-off-ray"
						if want {
							it.WorldPosition.Y = 696 - point.Y
						}
						if kind == "circle-unordered-radius" {
							it.Shape.Circle.RadiusSquared = math.Float32frombits(0x7fc00001)
						}
					case "door-on-ray", "door-off-ray", "door-open-subclass":
						it.ObjClass = object.ClassDoor
						var dir byte = 8
						if descending {
							dir = 16
						}
						dims := DoorSize(dir)
						it.WorldPosition = point.Sub(types.Ptf(float32(dims.X)*0.4375, float32(dims.Y)*0.4375))
						data := new([4]uint32)
						data[3] = uint32(dir)
						it.UpdateData = unsafe.Pointer(data)
						it.Shape.Kind = ShapeKindCircle
						it.Shape.Circle.Radius, it.Shape.Circle.RadiusSquared = 32, 1024
						want = kind != "door-on-ray"
						if kind == "door-off-ray" {
							it.WorldPosition.Y = 696 - point.Y - float32(dims.Y)*0.4375
						}
						if kind == "door-open-subclass" {
							it.ObjSubClass = 4
						}
					case "unsupported-shape":
						it.Shape.Kind = ShapeKindNone
					}
					it.NextPosition = it.WorldPosition
					u, target := directedVisionUnit(from), directedVisionUnit(to)
					if reverse {
						u, target = target, u
					}
					s.Map.AddObjectToIndex(u)
					s.Map.AddObjectToIndex(target)
					s.Map.AddObjectToIndex(it)
					if !s.MapTraceRayAt(u.WorldPosition, target.WorldPosition, nil, nil, 9) {
						t.Fatal("empty wall map fixture is blocked")
					}
					if got := s.MapTraceVision(u, target); got != want {
						t.Fatalf("indexed visibility=%t want=%t source=%v target=%v obstacle=%v shape=%v", got, want, u.WorldPosition, target.WorldPosition, it.WorldPosition, it.Shape.Kind)
					}
					if got := s.CanInteract(u, target, 0); got != want {
						t.Fatalf("CanInteract=%t want=%t", got, want)
					}
				})
			}
		}
	}
}

func TestCanInteractPreservesBlindAndInvisibilityGates(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		sourceBuff, targetBuff uint32
		flags                  int
		want                   bool
	}{
		{"ordinary", 0, 0, 0, true}, {"blinded", 1 << ENCHANT_BLINDED, 0, 0, false},
		{"invisible-target", 0, 1 << ENCHANT_INVISIBLE, 0, false}, {"explicit-invisible-admission", 0, 1 << ENCHANT_INVISIBLE, 1, true},
		{"blind-still-excluded", 1 << ENCHANT_BLINDED, 1 << ENCHANT_INVISIBLE, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newDirectedVisionMap(t)
			u, target := directedVisionUnit(types.Ptf(300, 412)), directedVisionUnit(types.Ptf(412, 300))
			u.Buffs, target.Buffs = tc.sourceBuff, tc.targetBuff
			if got := s.CanInteract(u, target, tc.flags); got != tc.want {
				t.Fatalf("CanInteract=%t want=%t", got, tc.want)
			}
		})
	}
}
