package server

import (
	"fmt"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestMapTraceObstaclesDirectedIndexedGeometry(t *testing.T) {
	for _, descending := range []bool{false, true} {
		for _, reverse := range []bool{false, true} {
			for _, kind := range []string{"box-on-ray", "box-off-ray", "circle-on-ray", "circle-off-ray", "no-collide", "allow-overlap", "door", "unsupported-shape"} {
				t.Run(fmt.Sprintf("descending-%t/reverse-%t/%s", descending, reverse, kind), func(t *testing.T) {
					s := newDirectedVisionMap(t)
					from, to := types.Ptf(300, 300), types.Ptf(428, 396)
					if descending {
						from.Y, to.Y = to.Y, from.Y
					}
					point := from.Add(to.Sub(from).Mul(0.25))
					it := &Object{ObjClass: object.ClassObstacle | object.ClassImmobile, ObjFlags: object.FlagActive, WorldPosition: point, NextPosition: point}
					it.Shape.Kind = ShapeKindBox
					it.Shape.Box.Width, it.Shape.Box.Height = 16, 16
					it.Shape.Box.Calc()
					want := false
					switch kind {
					case "box-off-ray", "circle-off-ray":
						it.WorldPosition.Y = 696 - point.Y
						want = true
					case "no-collide":
						it.ObjFlags |= object.FlagNoCollide
						want = true
					case "allow-overlap":
						it.ObjFlags |= object.FlagAllowOverlap
						want = true
					case "door":
						it.ObjClass |= object.ClassDoor
						want = true
					case "unsupported-shape":
						it.Shape.Kind = ShapeKindNone
						want = true
					}
					if kind == "circle-on-ray" || kind == "circle-off-ray" {
						it.Shape.Kind = ShapeKindCircle
						it.Shape.Circle.Radius, it.Shape.Circle.RadiusSquared = 8, 64
					}
					it.NextPosition = it.WorldPosition
					s.Map.AddObjectToIndex(it)
					if reverse {
						from, to = to, from
					}
					if got := s.MapTraceObstacles(directedVisionUnit(from), from, to); got != want {
						t.Fatalf("ranged path clear=%t want=%t from=%v to=%v obstacle=%v", got, want, from, to, it.WorldPosition)
					}
				})
			}
		}
	}
}

func TestMapTraceObstacles50B580UsesOriginalBoxCorners(t *testing.T) {
	for _, tc := range []struct {
		name      string
		width     float32
		from, to  types.Pointf
		wantClear bool
	}{
		{"north corner blocks", 16, types.Ptf(280, 395.6864013671875), types.Ptf(320, 421.6864013671875), false},
		{"south corner is clear", 30, types.Ptf(284.94964599609375, 449.2633056640625), types.Ptf(324.94964599609375, 423.2633056640625), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := newDirectedVisionMap(t)
			center := types.Ptf(300, 420)
			box := &Object{
				ObjClass: object.ClassObstacle | object.ClassImmobile, ObjFlags: object.FlagActive | object.FlagShadow,
				WorldPosition: center, NextPosition: center,
			}
			box.Shape.Kind = ShapeKindBox
			box.Shape.Box.Width, box.Shape.Box.Height = tc.width, 16
			box.Shape.Box.Calc()
			world.Map.AddObjectToIndex(box)
			for _, line := range []types.Rectf{{Min: tc.from, Max: tc.to}, {Min: tc.to, Max: tc.from}} {
				observer, target := directedVisionUnit(line.Min), directedVisionUnit(line.Max)
				if got := world.MapTraceObstacles(observer, line.Min, line.Max); got != tc.wantClear {
					t.Errorf("ranged path from %v to %v clear = %t, want %t", line.Min, line.Max, got, tc.wantClear)
				}
				if got := world.MapTraceVision(observer, target); got != tc.wantClear {
					t.Errorf("sight from %v to %v clear = %t, want %t", line.Min, line.Max, got, tc.wantClear)
				}
			}
		})
	}
}
