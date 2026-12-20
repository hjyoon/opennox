package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"
)

func TestMapgenPrefabCandidatesAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00526550 builds a chain of at most six nearby rooms. The
	// fixture records the head and the next field of every input room.
	data, err := os.ReadFile("testdata/mapgen_prefab_candidates_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name      string
		Direction int32
		Marker    [2]int32
		Rooms     []struct {
			Grid, Size [2]int32
			Kind       uint32
			OldLink    int
		}
		First int
		Links []int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 92 {
		t.Fatalf("original comparison has %d candidate searches, want 92", len(cases))
	}
	for _, entry := range cases {
		t.Run(fmt.Sprintf("%s-direction-%d", entry.Name, entry.Direction), func(t *testing.T) {
			list := mapgenRooms
			mapgenRooms = mapgenRoomList{}
			rooms := make([]mapgenRankedRoom, len(entry.Rooms))
			t.Cleanup(func() {
				mapgenRooms = list
				for i := range rooms {
					forgetMapgenPointer(unsafe.Pointer(&rooms[i]))
				}
			})
			tokens := make([]uint32, len(rooms))
			byToken := map[uint32]int{0: -1}
			byRoom := map[*mapgenRankedRoom]int{nil: -1}
			for i := len(rooms) - 1; i >= 0; i-- {
				input := entry.Rooms[i]
				room := &rooms[i]
				room.kind = legacyUint32(input.Kind)
				for axis := range input.Grid {
					room.grid[axis] = legacyUint32(input.Grid[axis])
					room.cellDimensions[axis] = mapgenDimension(input.Size[axis])
				}
				if !mapgenRooms.add((*mapgenRoomListNode)(unsafe.Pointer(room)), mapgenRegisterListedRoom) {
					t.Fatal("could not register candidate room")
				}
				token := mapgenRankedRoomToken(room)
				tokens[i] = token
				byToken[token], byRoom[room] = i, i
			}
			for i := range rooms {
				rooms[i].prefabNext = tokens[entry.Rooms[i].OldLink]
			}
			marker := mapgenPrefabExit5262F0{mapgenPrefabIntPoint5262F0: mapgenPrefabIntPoint5262F0{x: entry.Marker[0], y: entry.Marker[1]}}
			first := mapgenClosestPrefabRooms(marker, legacyInt32(entry.Direction))
			index, ok := byRoom[first]
			if !ok {
				t.Fatalf("unexpected candidate head %p", first)
			}
			links := make([]int, len(rooms))
			for i, room := range rooms {
				link, ok := byToken[room.prefabNext]
				if !ok {
					t.Fatalf("candidate %d points to unknown token %#x", i, room.prefabNext)
				}
				links[i] = link
			}
			if index != entry.First || !slices.Equal(links, entry.Links) {
				t.Errorf("first room %d, links %v; want %d, %v", index, links, entry.First, entry.Links)
			}
		})
	}
}
