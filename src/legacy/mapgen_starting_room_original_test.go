package legacy

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenStartingRoomAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004D4F40–004D4FCC handles the regular starting room.
	// The fixture replaces room allocation and grid stamping; the position,
	// bounds, list links and expansion root are written by the original code.
	type snapshot struct {
		Root, Tracking, List                  int
		RoomNext, PreviousBack, ExpansionNext int
		Point, Grid                           [2]uint32
		Bounds                                [4]uint32
	}
	data, err := os.ReadFile("testdata/mapgen_starting_room_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name       string
		Cell, Mode int32
		Height     uint32
		Failure    bool
		snapshot
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 132 {
		t.Fatalf("original comparison has %d branches, want 132", len(cases))
	}
	for _, entry := range cases {
		t.Run(entry.Name, func(t *testing.T) {
			savedList := mapgenRooms
			savedListWord := legacyWords.mapgenRoomListHeadToken_833A9C
			savedRoot, savedTracking := mapArchive.startingRoomToken_74EFD8, mapArchive.hallTrackingHead
			var previous, room mapgenRankedRoom
			t.Cleanup(func() {
				mapgenRooms = savedList
				legacyWords.mapgenRoomListHeadToken_833A9C = savedListWord
				mapArchive.startingRoomToken_74EFD8, mapArchive.hallTrackingHead = savedRoot, savedTracking
				forgetMapgenPointer(unsafe.Pointer(&previous))
				forgetMapgenPointer(unsafe.Pointer(&room))
			})
			previousNode := (*mapgenRoomListNode)(unsafe.Pointer(&previous))
			previousToken := mapgenRegisterListedRoom(previousNode)
			if previousToken == 0 {
				t.Fatal("could not register previous room")
			}
			mapgenRooms = mapgenRoomList{head: previousNode, token: previousToken}
			legacyWords.mapgenRoomListHeadToken_833A9C = legacyUint32(previousToken)
			mapArchive.startingRoomToken_74EFD8 = previousToken
			mapArchive.hallTrackingHead = previousToken

			room.kind = 1
			room.dimensions = [2]legacyUint32{0x42821b8f, legacyUint32(entry.Height)}
			raw := unsafe.Pointer(&room)
			record := (*mapgenRoomLinkRecord)(raw)
			record.expansionNext = previousToken
			theme := mapgenStartingRoomTheme{mode: legacyInt32(entry.Mode), anchorCellY: legacyInt32(entry.Cell)}
			preparations := 0
			placed := buildMapgenStartingRoom((*mapgenDecorByte)(unsafe.Pointer(&theme)),
				func(fields *mapgenRoomThemeDimensions) *mapgenRankedRoom {
					preparations++
					if unsafe.Pointer(fields) != unsafe.Pointer(&theme) {
						t.Fatalf("prepared a different theme at %p", fields)
					}
					if mapArchive.hallTrackingHead != 0 || mapArchive.startingRoomToken_74EFD8 != previousToken ||
						mapgenRooms.head != previousNode {
						t.Fatal("room preparation observed a different tracking head, root or list")
					}
					if entry.Failure {
						return nil
					}
					return &room
				})
			if preparations != 1 {
				t.Fatalf("prepared %d rooms, want 1", preparations)
			}
			expectedRoom := (*mapgenDecorFloat)(raw)
			if entry.Failure {
				expectedRoom = nil
			}
			if placed != expectedRoom {
				t.Fatalf("returned %p, want %p", placed, expectedRoom)
			}
			identify := func(token uint32) int {
				switch resolveMapgenPointer(uintptr(token)) {
				case nil:
					return 0
				case raw:
					return 1
				case unsafe.Pointer(&previous):
					return 2
				default:
					t.Fatalf("unexpected room token %#x", token)
					return -1
				}
			}
			if mapgenRooms.token != uint32(legacyWords.mapgenRoomListHeadToken_833A9C) {
				t.Fatal("list word and actual list head disagree")
			}
			got := snapshot{
				Root:          identify(mapArchive.startingRoomToken_74EFD8),
				Tracking:      identify(mapArchive.hallTrackingHead),
				List:          identify(mapgenRooms.token),
				RoomNext:      identify((*mapgenRoomListNode)(raw).next),
				PreviousBack:  identify(previousNode.prev),
				ExpansionNext: identify(record.expansionNext),
			}
			for axis := range got.Point {
				got.Point[axis] = uint32(room.position[axis])
				got.Grid[axis] = uint32(room.grid[axis])
			}
			for i, bound := range room.bounds {
				got.Bounds[i] = uint32(bound)
			}
			if got.Point != entry.Point {
				t.Errorf("room position %08x, want %08x", got.Point, entry.Point)
			} else if got.Grid != entry.Grid || got.Bounds != entry.Bounds {
				t.Errorf("room geometry grid %08x bounds %08x, want %08x %08x",
					got.Grid, got.Bounds, entry.Grid, entry.Bounds)
			}
			if got.Root != entry.Root || got.Tracking != entry.Tracking || got.List != entry.List ||
				got.RoomNext != entry.RoomNext || got.PreviousBack != entry.PreviousBack ||
				got.ExpansionNext != entry.ExpansionNext {
				t.Errorf("room links root=%d track=%d list=%d next=%d prev=%d expand=%d, want %d %d %d %d %d %d",
					got.Root, got.Tracking, got.List, got.RoomNext, got.PreviousBack, got.ExpansionNext,
					entry.Root, entry.Tracking, entry.List, entry.RoomNext, entry.PreviousBack, entry.ExpansionNext)
			}
		})
	}
}
