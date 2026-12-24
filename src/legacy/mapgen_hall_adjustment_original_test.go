package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapgenHallAdjustmentAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00523A10 adjusts the record, updates its position, and
	// checks actual occupancy in the synthetic grid.
	data, err := os.ReadFile("testdata/mapgen_hall_shorten_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name          string
		Kind          uint32
		Before, After [12]uint32
		Target        [4]uint32
		Occupied      [][2]int
		TargetMissing bool
		Accepted      bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 149 {
		t.Fatalf("original comparison has %d cases, want 149", len(cases))
	}

	const half = 8
	var cells [2 * half][2 * half]mapgenGridCell
	rows := make([]*mapgenGridCell, len(cells))
	for x := range cells {
		rows[x] = &cells[x][0]
	}
	oldGrid := legacyMapgenLayout.grid
	legacyMapgenLayout.grid = mapgenGridStorage{mapgenGridView: mapgenGridView{rows: rows, offset: half}}
	defer func() { legacyMapgenLayout.grid = oldGrid }()

	target, release := alloc.New(mapgenRoomGeometry{kind: 1})
	defer release()
	targetPointer := unsafe.Pointer(target)
	targetToken := registerMapgenPointer(targetPointer)
	defer forgetMapgenPointer(targetPointer)

	for index, entry := range cases {
		t.Run(fmt.Sprintf("%03d-%s-kind-%d", index, entry.Name, entry.Kind), func(t *testing.T) {
			hall := mapgenRoomGeometry{kind: legacyUint32(entry.Kind)}
			for axis := range hall.grid {
				hall.grid[axis] = legacyUint32(entry.Before[axis])
				hall.cellDimensions[axis] = mapgenDimension(entry.Before[2+axis])
				hall.position[axis] = legacyUint32(entry.Before[4+axis])
				hall.dimensions[axis] = legacyUint32(entry.Before[6+axis])
			}
			for edge := range hall.bounds {
				hall.bounds[edge] = legacyUint32(entry.Before[8+edge])
				target.bounds[edge] = legacyUint32(entry.Target[edge])
			}
			for _, pair := range entry.Occupied {
				cell := &cells[pair[0]+half][pair[1]+half]
				cell.room = targetToken
				t.Cleanup(func() { cell.room = 0 })
			}

			targetArgument := target
			if entry.TargetMissing {
				targetArgument = nil
			}
			if got := mapgenAdjustHall(&hall, targetArgument); got != entry.Accepted {
				t.Errorf("room accepted = %t, want %t", got, entry.Accepted)
			}
			geometry := [12]uint32{
				uint32(hall.grid[0]), uint32(hall.grid[1]),
				uint32(hall.cellDimensions[0]), uint32(hall.cellDimensions[1]),
				uint32(hall.position[0]), uint32(hall.position[1]),
				uint32(hall.dimensions[0]), uint32(hall.dimensions[1]),
				uint32(hall.bounds[0]), uint32(hall.bounds[1]),
				uint32(hall.bounds[2]), uint32(hall.bounds[3]),
			}
			if geometry != entry.After {
				t.Errorf("room record = %08x, want %08x", geometry, entry.After)
			}
		})
	}
}
