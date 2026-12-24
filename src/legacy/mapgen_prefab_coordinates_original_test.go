package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenPrefabCoordinatesAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00526260 writes the two start coordinates, advances the
	// cursor, centers both axes, and returns the full Y cell from _ftol.
	// 00526100 passes the computed prefab dimensions to the room allocator.
	data, err := os.ReadFile("testdata/mapgen_prefab_coordinates_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Positions []struct {
			Name, Alias   string
			Slot, Extent  [2]uint32
			Cursor, Index uint32
			Position      [2]uint32
			Return        int64
			Next          uint32
			OutputExtent  [2]uint32
			OutputSlots   [10]uint32
		}
		Sizes []struct {
			Name    string
			Size    [2]uint32
			Markers uint32
			Cells   [2]int32
		}
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if len(reference.Positions) != 59 || len(reference.Sizes) != 45 {
		t.Fatalf("original comparison has %d positions and %d sizes, want 59 and 45", len(reference.Positions), len(reference.Sizes))
	}

	slots := mapgenPrefabStartCells()
	order := (*[5]uint32)(memmap.PtrOff(0x5D4594, mapgenPrefabStartOrderOffset_833AB8))
	cursor := memmap.PtrUint32(0x5D4594, mapgenPrefabStartCursorOffset_833ACC)
	savedOrder, savedCursor := *order, *cursor
	var savedSlots [10]uint32
	for i, slot := range slots {
		savedSlots[i] = *slot
	}
	t.Cleanup(func() {
		*order, *cursor = savedOrder, savedCursor
		for i, slot := range slots {
			*slot = savedSlots[i]
		}
	})

	for i, entry := range reference.Positions {
		t.Run(fmt.Sprintf("position/%s-%d", entry.Name, i), func(t *testing.T) {
			for j, slot := range slots {
				*slot = math.Float32bits(float32(100 + 13*j))
			}
			*order = [5]uint32{0, 1, 2, 3, 4}
			order[entry.Cursor], *cursor = entry.Index, entry.Cursor
			slot := 2 * entry.Index
			*slots[slot], *slots[slot+1] = entry.Slot[0], entry.Slot[1]
			room := mapgenRoomGeometry{dimensions: [2]legacyUint32{legacyUint32(entry.Extent[0]), legacyUint32(entry.Extent[1])}}
			var point mapgenWaypointPoint
			dest := &point
			switch entry.Alias {
			case "none":
			case "extent":
				dest = (*mapgenWaypointPoint)(unsafe.Pointer(&room.dimensions[0]))
			case "extent-y":
				dest = (*mapgenWaypointPoint)(unsafe.Pointer(&room.dimensions[1]))
			case "slot-y":
				dest = (*mapgenWaypointPoint)(unsafe.Pointer(slots[slot+1]))
			case "cursor":
				dest = (*mapgenWaypointPoint)(unsafe.Pointer(cursor))
			default:
				t.Fatalf("unknown output alias %q", entry.Alias)
			}
			y := legacyMapgenLayout.positionPrefabRoom_526260(&room, dest)
			position := mapgenWaypointBits(*dest)
			extent := [2]uint32{uint32(room.dimensions[0]), uint32(room.dimensions[1])}
			var outputSlots [10]uint32
			for j, slot := range slots {
				outputSlots[j] = *slot
			}
			if position != entry.Position || y != entry.Return || *cursor != entry.Next ||
				extent != entry.OutputExtent || outputSlots != entry.OutputSlots {
				t.Errorf("position %08x, cell %d, cursor %d, extent %08x, starts %08x; want %08x, %d, %d, %08x, %08x",
					position, y, *cursor, extent, outputSlots, entry.Position, entry.Return, entry.Next, entry.OutputExtent, entry.OutputSlots)
			}
		})
	}
	for i, entry := range reference.Sizes {
		t.Run(fmt.Sprintf("size/%s-%d", entry.Name, i), func(t *testing.T) {
			var cells [2]int32
			for axis, size := range entry.Size {
				cells[axis] = int32(mapgenPrefabRoomCells(math.Float32frombits(size), entry.Markers))
			}
			if cells != entry.Cells {
				t.Errorf("allocation cells %v, want %v", cells, entry.Cells)
			}
		})
	}
}
