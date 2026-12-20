package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenPrefabFinalizationAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00526830 traverses the placed prefabs, removes markers,
	// applies inventory rules and places the resulting staged area.
	type event struct {
		Call           string
		Area           int32
		Object, Choice uint32
		Point          [2]uint32
	}
	data, err := os.ReadFile("testdata/mapgen_prefab_finalization_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name    string
		Markers [4]uint32
		Types   []uint16
		Rooms   [][2]uint32
		Prefabs []struct {
			Area                       int32
			Placed, Choice, Room, Next uint32
		}
		Changes []struct {
			Call               string
			Object             uint32
			Markers            *[4]uint32
			Choice, Room, Next *uint32
		}
		SelectResult, PlaceResult int32
		Events                    []event
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 16 {
		t.Fatalf("original comparison has %d cases, want 16", len(cases))
	}
	totalEvents := 0
	for _, sample := range cases {
		totalEvents += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) {
			register := func(pointer unsafe.Pointer) uint32 {
				t.Cleanup(func() { forgetMapgenPointer(pointer) })
				return registerMapgenPointer(pointer)
			}
			rooms, freeRooms := alloc.Make[mapgenRankedRoom](nil, len(sample.Rooms))
			t.Cleanup(freeRooms)
			roomTokens := make([]uint32, len(rooms)+1)
			for i, point := range sample.Rooms {
				room := &rooms[i]
				room.position = [2]legacyUint32{legacyUint32(point[0]), legacyUint32(point[1])}
				roomTokens[i+1] = register(unsafe.Pointer(room))
			}
			choices, freeChoices := alloc.Make[byte](nil, 4)
			t.Cleanup(freeChoices)
			choiceTokens := make([]uint32, len(choices)+1)
			choiceIndex := make(map[uintptr]uint32)
			for i := range choices {
				pointer := unsafe.Pointer(&choices[i])
				choiceTokens[i+1] = register(pointer)
				choiceIndex[uintptr(pointer)] = uint32(i + 1)
				choiceIndex[uintptr(choiceTokens[i+1])] = uint32(i + 1)
			}
			prefabs, freePrefabs := alloc.Make[mapgenThemePrefabRecord](nil, len(sample.Prefabs)+1)
			t.Cleanup(freePrefabs)
			prefabTokens := make([]uint32, len(prefabs))
			for i := 1; i < len(prefabs); i++ {
				prefabTokens[i] = register(unsafe.Pointer(&prefabs[i]))
			}
			byArea := make(map[int32]*mapgenThemePrefabRecord)
			for i, record := range sample.Prefabs {
				prefab := &prefabs[i+1]
				prefab.areaIndex, prefab.placed = record.Area, record.Placed
				prefab.room, prefab.foreach = roomTokens[record.Room], choiceTokens[record.Choice]
				prefab.next = prefabTokens[record.Next]
				byArea[record.Area] = prefab
			}
			var theme [mapgenThemeWordCount]legacyUint32
			if len(sample.Prefabs) != 0 {
				theme[20] = legacyUint32(prefabTokens[1])
			}

			markers := [4]*uint32{
				&mapArchive.northPrefab,
				memmap.PtrUint32(0x5D4594, 0x833B00-0x5D4594),
				memmap.PtrUint32(0x5D4594, 0x833B04-0x5D4594),
				memmap.PtrUint32(0x5D4594, 0x833B08-0x5D4594),
			}
			for i, marker := range markers {
				old := *marker
				t.Cleanup(func() { *marker = old })
				*marker = sample.Markers[i]
			}
			objects := make([]server.Object, len(sample.Types))
			objectIndex := make(map[*server.Object]uint32)
			for i := range objects {
				objects[i].TypeInd = sample.Types[i]
				objectIndex[&objects[i]] = uint32(i + 1)
			}

			var current *mapgenThemePrefabRecord
			var events []event
			record := func(entry event) {
				events = append(events, entry)
				for _, change := range sample.Changes {
					if change.Call != entry.Call || change.Object != entry.Object {
						continue
					}
					if change.Markers != nil {
						for i, marker := range markers {
							*marker = change.Markers[i]
						}
					}
					if change.Choice != nil {
						current.foreach = choiceTokens[*change.Choice]
					}
					if change.Room != nil {
						current.room = roomTokens[*change.Room]
					}
					if change.Next != nil {
						current.next = prefabTokens[*change.Next]
					}
				}
			}
			got := mapgenFinalizePrefabs526830((*mapgenDecorByte)(unsafe.Pointer(&theme)), mapgenPrefabFinalization{
				selectArchive: func(index int32) int32 {
					current = byArea[index]
					for i := 0; i+1 < len(objects); i++ {
						objects[i].ObjNext = &objects[i+1]
					}
					record(event{Call: "select", Area: index})
					return sample.SelectResult
				},
				firstObject: func() *server.Object {
					record(event{Call: "first"})
					if len(objects) == 0 {
						return nil
					}
					return &objects[0]
				},
				nextObject: func(object *server.Object) *server.Object {
					record(event{Call: "next", Object: objectIndex[object]})
					return nextMapgenStagedObject(object)
				},
				removeObject: func(object *server.Object) bool {
					record(event{Call: "remove", Object: objectIndex[object]})
					object.ObjNext = nil
					return true
				},
				applyChoices: func(ref uintptr) {
					id, ok := choiceIndex[ref]
					if !ok && ref != 0 {
						t.Fatalf("unknown inventory list address %#x", ref)
					}
					record(event{Call: "apply", Choice: id})
				},
				place: func(x, y float32) bool {
					record(event{Call: "place", Point: [2]uint32{math.Float32bits(x), math.Float32bits(y)}})
					return sample.PlaceResult != 0
				},
			})
			if !got || !slices.Equal(events, sample.Events) {
				t.Errorf("prefab finalization result=%t, trace=%+v, want true and %+v", got, events, sample.Events)
			}
		})
	}
	if totalEvents != 118 {
		t.Fatalf("original comparison has %d trace events, want 118", totalEvents)
	}
}
