package legacy

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

type mapgenRoomHallPositionRecord struct {
	Point, Extent [2]uint32
	Cells         [2]int32
}

func (record mapgenRoomHallPositionRecord) setGeometry(room *mapgenRoomGeometry) {
	for axis := range record.Point {
		room.position[axis] = legacyUint32(record.Point[axis])
		room.dimensions[axis] = legacyUint32(record.Extent[axis])
		room.cellDimensions[axis] = mapgenDimension(record.Cells[axis])
	}
}

func TestMapgenInvalidHallKindUsesParentCoordinates(t *testing.T) {
	// For each of these kinds GAME.EXE reaches the placement call without
	// writing either coordinate. Q44 keeps the deterministic Go fallback.
	for _, kind := range []legacyUint32{0, 1, 6, 255, 0xffffffff} {
		parent, child := mapgenRoomGeometry{}, mapgenRoomGeometry{}
		parent.position[0] = legacyUint32(math.Float32bits(17))
		origin := mapgenWaypointPoint{x: 17, y: 0}
		if got := mapgenPositionBeyond(kind, &parent, &child); got != origin {
			t.Errorf("straight kind %d: position %+v, want %+v", kind, got, origin)
		}
		for _, attach := range []bool{false, true} {
			if got := mapgenPositionAlongSide(kind, &parent, &child, attach); got != origin {
				t.Errorf("turn kind %d left %t: position %+v, want %+v", kind, attach, got, origin)
			}
			parent.cellDimensions[1], child.cellDimensions[1] = 6, 3
			want := mapgenWaypointPoint{x: 17, y: mapgenCellSize}
			if attach {
				parent.cellDimensions[1], child.cellDimensions[1] = 3, 6
				want.y = -want.y
			}
			draws := 0
			got := positionMapgenRoomAndHall_4D54A7(kind, &parent, &child, attach, func(lo, hi int32) int32 {
				draws++
				if lo != 0 || hi != 3 {
					t.Fatalf("offset range %d..%d, want 0..3", lo, hi)
				}
				return 1
			})
			if draws != 1 || got != want {
				t.Errorf("kind %d attach %t: %d rolls, position %+v, want one roll and %+v", kind, attach, draws, got, want)
			}
		}
	}
}

func TestMapgenRoomHallPositionOrderAgainstGameEXE(t *testing.T) {
	// The original routines at 004D54A7 and 004D5693 draw the X offset
	// before reading the vertical extent. Horizontal layouts fix X first.
	data, err := os.ReadFile("testdata/mapgen_room_hall_position_order_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Name                    string
		Kind                    uint32
		Attach                  bool
		Parent, Child           mapgenRoomHallPositionRecord
		AfterParent, AfterChild mapgenRoomHallPositionRecord
		Range                   [2]int32
		Draw                    int32
		Position                [2]uint32
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 48 {
		t.Fatalf("original placements=%d, want 48", len(samples))
	}
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			var parent, child mapgenRoomGeometry
			sample.Parent.setGeometry(&parent)
			sample.Child.setGeometry(&child)
			draws := 0
			position := positionMapgenRoomAndHall_4D54A7(legacyUint32(sample.Kind), &parent, &child, sample.Attach,
				func(low, high int32) int32 {
					draws++
					if got := [2]int32{low, high}; got != sample.Range {
						t.Errorf("lateral draw range=%v, want %v", got, sample.Range)
					}
					sample.AfterParent.setGeometry(&parent)
					sample.AfterChild.setGeometry(&child)
					return sample.Draw
				})
			if got := [2]uint32{math.Float32bits(float32(position.x)), math.Float32bits(float32(position.y))}; got != sample.Position {
				t.Errorf("position=%08x, want %08x", got, sample.Position)
			}
			if draws != 1 {
				t.Errorf("lateral draws=%d, want 1", draws)
			}
		})
	}
}
