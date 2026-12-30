package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapgenAreaDecorAgainstGameEXE(t *testing.T) {
	// The reference runs 00526950, 005268F0, and 00521CB0 with controlled
	// allocator, RNG, and placement services. Names and world coordinates
	// are synthetic, and coordinates and record bytes are compared bitwise.
	data, err := os.ReadFile("testdata/mapgen_decor_records_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type placementCase struct {
		Name              string
		Flags             uint32
		FlagsOnSecondRoll *uint32
		RoomCells         [2]int32
		RoomBounds        [4]uint32
		Extent            *[2]uint32
		Rect              [7]uint32
		Placed            bool
		Rolls             [][2]int32
		Calls             []string
	}
	var cases struct {
		RecordCases []struct {
			Name, Record             string
			InputIndex, WrittenIndex int32
		}
		PlacementCases []placementCase
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.RecordCases) != 49 || len(cases.PlacementCases) != 35 {
		t.Fatalf("reference coverage: %d names, %d placements", len(cases.RecordCases), len(cases.PlacementCases))
	}
	// These placements read the width and height from synthetic native
	// archive records via GAME.EXE 00502E70 and 00502EA0.
	extentData, err := os.ReadFile("testdata/mapgen_decor_extents_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var extents []placementCase
	if err := json.Unmarshal(extentData, &extents); err != nil {
		t.Fatal(err)
	}
	if len(extents) != 36 {
		t.Fatalf("original comparison has %d extent placements, want 36", len(extents))
	}

	t.Run("record-bytes-and-lookup", func(t *testing.T) {
		names := make([]string, len(cases.RecordCases))
		source := make([]mapgenArchiveRecord, len(names))
		for i, entry := range cases.RecordCases {
			name, err := hex.DecodeString(entry.Name)
			if err != nil || len(name) >= mapgenArchiveNameBytes {
				t.Fatalf("source name %d: length %d, decode error %v", i, len(name), err)
			}
			names[i] = string(name)
			copy(source[i].name[:], name)
			for j := len(name) + 1; j < len(source[i].name); j++ {
				source[i].name[j] = 0xa5
			}
		}
		markers := memmap.Slice(0x587000, mapgenAttachmentMarkers_5C5438)[:6]
		oldMarkers := bytes.Clone(markers)
		copy(markers, "NSEWC\x00")
		oldArchive, oldAllocate := *mapArchive, game4SupportAllocationService
		t.Cleanup(func() {
			freeMapgenAreaRecords_526A90()
			*mapArchive, game4SupportAllocationService = oldArchive, oldAllocate
			copy(markers, oldMarkers)
		})
		*mapArchive = mapArchiveState{
			archiveRecords:     &source[0],
			archiveRecordCount: uint32(len(source)),
		}
		var allocation [3]uintptr
		game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
			allocation = [3]uintptr{count, size, uintptr(mapArchive.objectRecordCursor)}
			return alloc.CallocC(count, size)
		}
		if got := allocateMapgenAreaRecords_526950(); got != uintptr(len(source)) {
			t.Fatalf("load result = %d, want %d", got, len(source))
		}
		if want := [3]uintptr{uintptr(len(source)), 64, uintptr(len(source))}; allocation != want {
			t.Errorf("allocation count, stride, published count = %v, want %v", allocation, want)
		}
		for i, entry := range cases.RecordCases {
			want, err := hex.DecodeString(entry.Record)
			if err != nil || len(want) != mapgenAreaRecordBytes {
				t.Fatalf("reference record %d: length %d, decode error %v", i, len(want), err)
			}
			record := mapgenAreaRecordAt_526AA0(int32(i))
			if record == nil {
				t.Fatalf("record %d missing", i)
			}
			if got := record[:]; !bytes.Equal(got, want) {
				t.Errorf("record %d bytes = %x, want %x", i, got, want)
			}
			if got := mapgenFindAreaRecord(names[i]); got != entry.InputIndex {
				t.Errorf("input name %q found at %d, want %d", names[i], got, entry.InputIndex)
			}
			name := alloc.GoStringS(want)
			if got := mapgenFindAreaRecord(name); got != entry.WrittenIndex {
				t.Errorf("record name %q found at %d, want %d", name, got, entry.WrittenIndex)
			}
		}
		if mapgenFindAreaRecord("rOOM1-slot-n") != -1 {
			t.Fatal("name lookup accepted a different case")
		}
	})

	for _, entry := range append(cases.PlacementCases, extents...) {
		t.Run(entry.Name, func(t *testing.T) {
			var room mapgenRoomGeometry
			for i, n := range entry.RoomCells {
				room.cellDimensions[i] = mapgenDimension(n)
			}
			for i, bits := range entry.RoomBounds {
				room.bounds[i] = legacyUint32(bits)
			}
			bounds := mapgenTestBounds(entry.RoomBounds)
			var record mapgenDecorAreaRecord
			binary.LittleEndian.PutUint32(record[60:], entry.Flags)
			const rectToken = 0x12345
			var head uint32
			var rect mapGenOccupiedRect5227B0
			foreach := legacyUint32(0x123)
			width, height := 46.0, 69.0
			if entry.Extent != nil {
				width = float64(math.Float32frombits(entry.Extent[0]))
				height = float64(math.Float32frombits(entry.Extent[1]))
			}
			var rolls [][2]int32
			calls := make([]string, 0, 6)
			placed := mapGenPlaceDecorObject521CB0(&room, &head, &foreach, 0, mapGenDecorObjectPlacement{
				allocate: func() (*mapGenOccupiedRect5227B0, uint32) {
					calls = append(calls, "allocate")
					return &rect, rectToken
				},
				release: func(*mapGenOccupiedRect5227B0) { calls = append(calls, "release") },
				width:   func(int32) float64 { return width },
				height:  func(int32) float64 { return height },
				record:  func(int32) *mapgenDecorAreaRecord { return &record },
				roll: func(minimum, maximum int32) int32 {
					calls = append(calls, "roll")
					rolls = append(rolls, [2]int32{minimum, maximum})
					if len(rolls) == 2 && entry.FlagsOnSecondRoll != nil {
						binary.LittleEndian.PutUint32(record[60:], *entry.FlagsOnSecondRoll)
					}
					return int32(len(rolls) + 2)
				},
				inside: func(r *mapGenOccupiedRect5227B0) bool {
					return mapGenOccupiedRectInside521EB0(bounds, r.bounds)
				},
				overlaps: func(r *mapGenOccupiedRect5227B0) bool {
					return mapGenOccupiedRectsIntersect521F10(head, r, nil) != nil
				},
				loadArea: func(index int32) {
					calls = append(calls, "load")
					if index != 0 {
						t.Errorf("load area index = %d, want 0", index)
					}
				},
				foreach: func(token uint32) {
					calls = append(calls, "foreach")
					if token != 0x123 {
						t.Errorf("foreach token = %#x, want 0x123", token)
					}
				},
				moveArea: func(point *types.Pointf) {
					calls = append(calls, "move")
					got := [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}
					if want := [2]uint32(entry.Rect[1:3]); got != want {
						t.Errorf("move point = %08x, want %08x", got, want)
					}
				},
			})
			var wantHead uint32
			if entry.Placed {
				wantHead = rectToken
			}
			if placed != entry.Placed || head != wantHead {
				t.Errorf("placement = %t, head = %#x, want %t and %#x", placed, head, entry.Placed, wantHead)
			}
			edges := mapgenTestBoundsBits(rect.bounds)
			words := [7]uint32{rect.transient, edges[0], edges[1], edges[2], edges[3], uint32(rect.objectIndex), rect.next}
			if words != entry.Rect {
				t.Errorf("occupied rectangle = %08x, want %08x", words, entry.Rect)
			}
			if !slices.Equal(calls, entry.Calls) || !slices.Equal(rolls, entry.Rolls) {
				t.Errorf("service calls %v with rolls %v, want %v with rolls %v", calls, rolls, entry.Calls, entry.Rolls)
			}
		})
	}
}
