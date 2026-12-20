package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"
)

type mapgenPrefabReplacementEvent struct {
	Kind             string
	Room, PrefabRoom uint32
	Point            [2]uint32
	Cells            [2]int32
}

type mapgenPrefabReplacementRoomCase struct {
	Name                     string
	Changes                  map[string]uint32
	Origin, Size             [2]uint32
	InitialFlags, FinalFlags [5]uint32
	Events                   []mapgenPrefabReplacementEvent
	Room                     uint32
	Result                   int32
}

func TestMapgenPrefabReplacementRereadsRoomAgainstGameEXE(t *testing.T) {
	// The original 005266F0 rereads the prefab's room after removal,
	// positioning and list insertion, before using it for the next operation.
	data, err := os.ReadFile("testdata/mapgen_prefab_replacement_live_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenPrefabReplacementRoomCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 9 {
		t.Fatalf("original replacement cases=%d, want 9", len(samples))
	}
	total := 0
	for _, sample := range samples {
		total += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) { testMapgenPrefabReplacementRoom(t, sample) })
	}
	if total != 45 {
		t.Errorf("original replacement calls=%d, want 45", total)
	}
	t.Run("cleared-references-keep-usable-records", func(t *testing.T) {
		sample := samples[0]
		sample.Changes = map[string]uint32{"remove": 0, "position": 0}
		sample.Room = 0
		sample.Events = slices.Clone(sample.Events)
		for _, index := range [...]int{1, 2, 4} {
			sample.Events[index].PrefabRoom = 0
		}
		testMapgenPrefabReplacementRoom(t, sample)
	})
	t.Run("cleared-reference-after-list", func(t *testing.T) {
		sample := samples[0]
		sample.Changes = map[string]uint32{"position": 4, "list": 0}
		sample.Room = 0
		sample.Events = slices.Clone(sample.Events)
		sample.Events[4].Room, sample.Events[4].PrefabRoom = 4, 4
		testMapgenPrefabReplacementRoom(t, sample)
	})
}

func testMapgenPrefabReplacementRoom(t *testing.T, sample mapgenPrefabReplacementRoomCase) {
	t.Helper()
	var rooms [5]mapgenRankedRoom
	var tokens [6]uint32
	ids := map[uint32]uint32{0: 0}
	addresses := make(map[unsafe.Pointer]uint32, len(rooms))
	for i := range rooms {
		r := &rooms[i]
		id := uint32(i + 1)
		token := mapgenRankedRoomToken(r)
		tokens[id] = token
		ids[token] = id
		addresses[unsafe.Pointer(r)] = id
		r.flags = sample.InitialFlags[i]
		r.position = [2]legacyUint32{
			legacyUint32(math.Float32bits(500 * float32(id))),
			legacyUint32(math.Float32bits(-210 * float32(id))),
		}
		t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(r)) })
	}
	rooms[0].position = [2]legacyUint32{legacyUint32(sample.Origin[0]), legacyUint32(sample.Origin[1])}
	prefab := mapgenThemePrefabRecord{
		width: math.Float32frombits(sample.Size[0]), height: math.Float32frombits(sample.Size[1]),
		placed: 1, maxMarkerCount: 3, room: tokens[1],
	}
	var theme [mapgenThemeWordCount]legacyUint32
	theme[20] = legacyUint32(registerMapgenPointer(unsafe.Pointer(&prefab)))
	t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&prefab)) })

	var events []mapgenPrefabReplacementEvent
	record := func(event mapgenPrefabReplacementEvent) {
		event.PrefabRoom = ids[prefab.room]
		events = append(events, event)
		if next, ok := sample.Changes[event.Kind]; ok {
			prefab.room = tokens[next]
		}
	}
	result := mapgenConnectPlacedPrefabs((*mapgenDecorByte)(unsafe.Pointer(&theme)), mapgenPrefabReplacementAccess{
		remove: func(room *mapgenRoomListNode) int32 {
			record(mapgenPrefabReplacementEvent{Kind: "remove", Room: addresses[unsafe.Pointer(room)]})
			return 1
		},
		release: func(room *mapgenRoomListNode) {
			record(mapgenPrefabReplacementEvent{Kind: "release", Room: addresses[unsafe.Pointer(room)]})
		},
		allocate: func(width, height int32) *mapgenRankedRoom {
			record(mapgenPrefabReplacementEvent{Kind: "allocate", Cells: [2]int32{width, height}})
			return &rooms[1]
		},
		position: func(room *legacyUint32, point *mapgenWaypointPoint) {
			record(mapgenPrefabReplacementEvent{Kind: "position", Room: addresses[unsafe.Pointer(room)], Point: mapgenWaypointBits(*point)})
		},
		list: func(room *legacyUint32) {
			record(mapgenPrefabReplacementEvent{Kind: "list", Room: addresses[unsafe.Pointer(room)]})
		},
	}, func(*mapgenThemePrefabRecord, legacyInt32, *mapgenRankedRoom) bool {
		t.Fatal("replacement attempted to connect a room without any exit marker")
		return false
	})
	if result != (sample.Result != 0) || ids[prefab.room] != sample.Room {
		t.Errorf("result=%t, prefab room=%d, want %d/%d", result, ids[prefab.room], sample.Result, sample.Room)
	}
	if !slices.Equal(events, sample.Events) {
		t.Errorf("calls=%+v, want %+v", events, sample.Events)
	}
	for i := range rooms {
		if rooms[i].flags != sample.FinalFlags[i] {
			t.Errorf("flags for room %d=%#x, want %#x", i+1, rooms[i].flags, sample.FinalFlags[i])
		}
	}
}
