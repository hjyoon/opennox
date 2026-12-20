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
