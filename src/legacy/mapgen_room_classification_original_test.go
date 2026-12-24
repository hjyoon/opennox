package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"
)

func TestMapgenRoomClassificationAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00525AF0 classified these room lists with its gameplay x87 mode.
	data, err := os.ReadFile("testdata/mapgen_room_classification_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                       string
		Distances, Kinds           []uint32
		Order, Sorted              []int
		Root, Farthest             int
		Max                        uint32
		Normalized, Buckets, Flags []uint32
		Visits                     []int
		Links                      [][2]int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 42 {
		t.Fatalf("original capture has %d classifications, want 42", len(cases))
	}
	oldList, oldRank, oldArchive, oldWords := legacyMapgenLayout.rooms, legacyMapgenLayout.ranking, *mapArchive, legacyWords
	t.Cleanup(func() {
		legacyMapgenLayout.rooms, legacyMapgenLayout.ranking, *mapArchive, legacyWords = oldList, oldRank, oldArchive, oldWords
	})
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			rooms := make([]mapgenRoomRecord, len(sample.Distances))
			tokens := make([]uint32, len(rooms))
			indices := map[*mapgenRoomRecord]int{nil: -1}
			tokenIndices := map[uint32]int{0: -1}
			for i := range rooms {
				room := &rooms[i]
				room.kind = legacyUint32(sample.Kinds[i])
				room.distance = math.Float32frombits(sample.Distances[i])
				room.normalized = math.Float32frombits(0xdeadbeef)
				room.flags, room.bucket = 0x10, 0x22334455
				tokens[i] = mapgenRoomToken(room)
				if tokens[i] == 0 {
					t.Fatalf("failed to register room %d", i)
				}
				indices[room], tokenIndices[tokens[i]] = i, i
				t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(room)) })
			}
			first := sample.Order[0]
			legacyMapgenLayout.rooms = mapgenRoomList{head: &rooms[first], token: tokens[first]}
			for rank, i := range sample.Order {
				node := &rooms[i]
				if rank > 0 {
					node.listPrev = tokens[sample.Order[rank-1]]
				}
				if rank+1 < len(rooms) {
					node.listNext = tokens[sample.Order[rank+1]]
				}
			}
			previous := sample.Root
			for i := range rooms {
				if i != sample.Root {
					rooms[previous].links[0][0] = tokens[i]
					rooms[previous].counts[0] = 1
					previous = i
				}
			}

			farthest := legacyMapgenLayout.classifyRooms(&rooms[sample.Root])
			if i, ok := indices[farthest]; !ok || i != sample.Farthest || mapArchive.farthestRoom != tokens[sample.Farthest] {
				t.Errorf("farthest room = %d, token %#x, want %d and %#x", i, mapArchive.farthestRoom, sample.Farthest, tokens[sample.Farthest])
			}
			if maxDistance := math.Float32bits(legacyMapgenLayout.ranking.maxDistance); maxDistance != sample.Max ||
				uint32(legacyWords.mapgenMaximumRoomDistanceBits_833AB0) != sample.Max {
				t.Errorf("maximum distance = %08x, stored %08x, want %08x", maxDistance, legacyWords.mapgenMaximumRoomDistanceBits_833AB0, sample.Max)
			}
			var sorted []int
			for room := legacyMapgenLayout.ranking.head; room != nil; room = mapgenNextSortedRoom(room) {
				i, ok := indices[room]
				if !ok || len(sorted) == len(rooms) {
					t.Fatal("invalid sorted room list")
				}
				sorted = append(sorted, i)
			}
			if !slices.Equal(sorted, sample.Sorted) {
				t.Errorf("sorted rooms = %v, want %v", sorted, sample.Sorted)
			}
			for i, room := range rooms {
				if got := math.Float32bits(room.normalized); got != sample.Normalized[i] {
					t.Errorf("room %d normalized distance = %08x, want %08x", i, got, sample.Normalized[i])
				}
				if room.bucket != sample.Buckets[i] || room.flags != sample.Flags[i] || int(room.visit) != sample.Visits[i] {
					t.Errorf("room %d bucket/flags/visits = %d/%#x/%d, want %d/%#x/%d",
						i, room.bucket, room.flags, room.visit, sample.Buckets[i], sample.Flags[i], sample.Visits[i])
				}
				prev, prevOK := tokenIndices[room.sortedPrev]
				next, nextOK := tokenIndices[room.sortedNext]
				if got := [2]int{prev, next}; !prevOK || !nextOK || got != sample.Links[i] {
					t.Errorf("room %d sorted neighbors = %v, want %v", i, got, sample.Links[i])
				}
			}
		})
	}
}
