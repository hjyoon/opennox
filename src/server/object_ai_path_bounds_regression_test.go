package server

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestAIPathIndexObjectOutsideGridRegression(t *testing.T) {
	paths := &serverAIPaths{obstacleGeneration_81AE88: 77}
	obj := aiPathCircleObject50AFA0(object.ClassObstacle, 0, -1, 1)
	paths.IndexObject(obj)
	if cell := paths.MapIndex(0, 1); cell.ObstacleGeneration != 0 || cell.Flags != 0 {
		t.Fatalf("outside obstacle changed the border cell: %+v", cell)
	}
}

func TestAIPathIndexNegativeRowDoesNotMarkOppositeBorder(t *testing.T) {
	s := newElevatorStateServer(t)
	paths := &serverAIPaths{s: s, obstacleGeneration_81AE88: 73}
	obj := aiPathCircleObject50AFA0(object.ClassObstacle, 0, 1, 0)
	obj.WorldPosition = types.Ptf(34.5, -20.7)
	obj.NextPosition = obj.WorldPosition
	obj.Shape.Circle.Radius, obj.Shape.Circle.RadiusSquared = 4, 16
	obj.UpdateColliderAtCurrentPosition_4E7290()
	if row := aiPathGridCell50AFA0(obj.CollisionBoundsMin.Y); row != -1 {
		t.Fatalf("fixture starts at row %d, want -1", row)
	}

	// GAME.EXE folds the unchecked (1, -1) lookup into cell (0, 255).
	alias := paths.MapIndex(0, aiMapIndexSize-1)
	paths.IndexObject(obj)
	if *alias != (AIMapIndexNode{}) {
		t.Fatalf("dynamic index changed opposite border: %+v", *alias)
	}

	obj.ObjClass = object.ClassImmobile
	s.Objs.List = obj
	paths.RebuildPathMapIndex_50AFA0()
	if *alias != (AIMapIndexNode{}) {
		t.Fatalf("grid rebuild changed opposite border: %+v", *alias)
	}
}
