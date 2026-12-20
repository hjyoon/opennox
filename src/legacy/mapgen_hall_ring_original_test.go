package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"unsafe"
)

func TestMapgenHallRingAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004D4FCD–004D52DC builds the ring and spur. The fixture
	// substitutes zeroed room memory, the CRT draw, and the grid stamping
	// service and records the original geometry and room graph.
	type hall struct {
		Kind                      uint32
		Cells, Point, Grid, Size  [2]uint32
		Bounds                    [4]uint32
		Neighbors                 [4][]int
		Next, Previous, Expansion int
	}
	type ring struct {
		Root, Track, Head, PreviousBack, Result int
		Allocations                             int
		FinalSeed                               uint32
	}
	data, err := os.ReadFile("testdata/mapgen_hall_ring_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Seed         uint32
		FailureAfter int
		ring
		Rooms []hall
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 8 {
		t.Fatalf("original comparison has %d rings, want 8", len(cases))
	}
	InitBlobData()
	totalRooms := 0
	for _, entry := range cases {
		totalRooms += len(entry.Rooms)
		t.Run(fmt.Sprintf("%08x-after-%d", entry.Seed, entry.FailureAfter), func(t *testing.T) {
			priorList, priorGrid := mapgenRooms, mapgenGrid
			priorHeadWord := legacyWords.mapgenRoomListHeadToken_833A9C
			priorRoot, priorTrack := mapArchive.startingRoomToken_74EFD8, mapArchive.hallTrackingHead
			priorAllocate, priorRelease := game4SupportAllocationService, game4SupportReleaseService
			legacyCRTRand.Lock()
			priorSeed := legacyCRTRand.state
			legacyCRTRand.state = entry.Seed
			legacyCRTRand.Unlock()

			var previous mapgenRankedRoom
			rooms := make([]mapgenRankedRoom, len(entry.Rooms))
			t.Cleanup(func() {
				mapgenRooms, mapgenGrid = priorList, priorGrid
				legacyWords.mapgenRoomListHeadToken_833A9C = priorHeadWord
				mapArchive.startingRoomToken_74EFD8, mapArchive.hallTrackingHead = priorRoot, priorTrack
				game4SupportAllocationService, game4SupportReleaseService = priorAllocate, priorRelease
				legacyCRTRand.Lock()
				legacyCRTRand.state = priorSeed
				legacyCRTRand.Unlock()
				forgetMapgenPointer(unsafe.Pointer(&previous))
				for i := range rooms {
					forgetMapgenPointer(unsafe.Pointer(&rooms[i]))
				}
			})
			previousNode := (*mapgenRoomListNode)(unsafe.Pointer(&previous))
			previousToken := mapgenRegisterListedRoom(previousNode)
			if previousToken == 0 {
				t.Fatal("could not register previous room")
			}
			mapgenRooms = mapgenRoomList{head: previousNode, token: previousToken}
			legacyWords.mapgenRoomListHeadToken_833A9C = legacyUint32(previousToken)
			mapArchive.startingRoomToken_74EFD8, mapArchive.hallTrackingHead = previousToken, previousToken
			mapgenGrid = mapgenGridStorage{}

			allocations := 0
			game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
				if count != 1 || size != mapgenRoomRecordSize {
					t.Fatalf("unexpected room allocation %d × %d bytes", count, size)
				}
				index := allocations
				allocations++
				if index == entry.FailureAfter {
					return nil
				}
				if index >= len(rooms) {
					t.Fatalf("allocated more than %d rooms", len(rooms))
				}
				return unsafe.Pointer(&rooms[index])
			}
			game4SupportReleaseService = func(room unsafe.Pointer) {
				t.Fatalf("room %p released during ring construction", room)
			}

			theme := mapgenStartingRoomTheme{mode: 1}
			result := makeMapgenStartingRoom((*mapgenDecorByte)(unsafe.Pointer(&theme)))
			byAddress := map[unsafe.Pointer]int{nil: 0, unsafe.Pointer(previousNode): -1}
			for i := range rooms {
				byAddress[unsafe.Pointer(&rooms[i])] = i + 1
			}
			identify := func(address unsafe.Pointer) int {
				i, ok := byAddress[address]
				if !ok {
					t.Fatalf("unexpected room address %p", address)
				}
				return i
			}
			identifyRef := func(token uint32) int {
				if token == 0 {
					return 0
				}
				address := resolveMapgenPointer(uintptr(token))
				if address == nil {
					t.Fatalf("unresolved room token %#x", token)
				}
				return identify(address)
			}
			legacyCRTRand.Lock()
			finalSeed := legacyCRTRand.state
			legacyCRTRand.Unlock()
			gotRing := ring{
				Root:         identifyRef(mapArchive.startingRoomToken_74EFD8),
				Track:        identifyRef(mapArchive.hallTrackingHead),
				Head:         identify(unsafe.Pointer(mapgenRooms.head)),
				PreviousBack: identifyRef(previousNode.prev),
				Result:       identify(unsafe.Pointer(result)),
				Allocations:  allocations,
				FinalSeed:    finalSeed,
			}
			if gotRing != entry.ring || identifyRef(uint32(legacyWords.mapgenRoomListHeadToken_833A9C)) != entry.Head {
				t.Errorf("hall ring { %+v }, want { %+v }", gotRing, entry.ring)
			}
			for i, want := range entry.Rooms {
				room := &rooms[i]
				raw := unsafe.Pointer(room)
				node := (*mapgenRoomListNode)(raw)
				record := (*mapgenRoomLinkRecord)(raw)
				got := hall{
					Kind:      uint32(room.kind),
					Next:      identifyRef(node.next),
					Previous:  identifyRef(node.prev),
					Expansion: identifyRef(record.expansionNext),
				}
				for axis := range got.Point {
					got.Cells[axis] = uint32(room.cellDimensions[axis])
					got.Point[axis] = uint32(room.position[axis])
					got.Grid[axis] = uint32(room.grid[axis])
					got.Size[axis] = uint32(room.dimensions[axis])
				}
				for axis, bound := range room.bounds {
					got.Bounds[axis] = uint32(bound)
				}
				for direction, count := range record.counts {
					got.Neighbors[direction] = make([]int, count)
					for j, token := range record.links[direction][:count] {
						got.Neighbors[direction][j] = identifyRef(token)
					}
				}
				if got.Point != want.Point {
					t.Errorf("room %d coordinates %08x, want %08x", i, got.Point, want.Point)
					// Other geometry fields are calculated from these coordinates.
					got.Point, got.Grid, got.Bounds = want.Point, want.Grid, want.Bounds
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("room %d record { %+v }, want { %+v }", i, got, want)
				}
			}
		})
	}
	if totalRooms != 295 {
		t.Fatalf("original comparison has %d halls, want 295", totalRooms)
	}
}
