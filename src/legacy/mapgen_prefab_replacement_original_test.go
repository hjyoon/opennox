package legacy

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenPrefabReplacementAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005266F0 prepares the replacement origin, unlinks and releases
	// the old room, then allocates, positions and lists the replacement.
	data, err := os.ReadFile("testdata/mapgen_prefab_replacement_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type replacementCall struct {
		Kind, Room, PrefabRoom string
		Point                  [2]uint32
		Cells                  [2]int32
	}
	var cases []struct {
		Name, Room       string
		Input, Size      [2]uint32
		Markers, Flags   uint32
		Placed           bool
		Result           int32
		AfterReleaseSize *[2]uint32
		Calls            []replacementCall
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 42 {
		t.Fatalf("original comparison has %d replacement traces, want 42", len(cases))
	}
	for _, entry := range cases {
		t.Run(entry.Name, func(t *testing.T) {
			old, next := &mapgenRankedRoom{}, &mapgenRankedRoom{}
			old.position = [2]legacyUint32{legacyUint32(entry.Input[0]), legacyUint32(entry.Input[1])}
			oldToken, nextToken := mapgenRankedRoomToken(old), mapgenRankedRoomToken(next)
			prefab := &mapgenThemePrefabRecord{
				width: math.Float32frombits(entry.Size[0]), height: math.Float32frombits(entry.Size[1]),
				room: oldToken, maxMarkerCount: entry.Markers,
			}
			if entry.Placed {
				prefab.placed = 1
			}
			var theme [mapgenThemeWordCount]legacyUint32
			theme[20] = legacyUint32(registerMapgenPointer(unsafe.Pointer(prefab)))
			t.Cleanup(func() {
				forgetMapgenPointer(unsafe.Pointer(prefab))
				forgetMapgenPointer(unsafe.Pointer(old))
				forgetMapgenPointer(unsafe.Pointer(next))
			})
			pointers := map[unsafe.Pointer]string{unsafe.Pointer(old): "old", unsafe.Pointer(next): "new"}
			tokens := map[uint32]string{oldToken: "old", nextToken: "new"}

			var calls []replacementCall
			result := mapgenConnectPlacedPrefabs((*mapgenDecorByte)(unsafe.Pointer(&theme[0])), mapgenPrefabReplacementAccess{
				remove: func(room *mapgenRoomListNode) int32 {
					calls = append(calls, replacementCall{Kind: "remove", Room: pointers[unsafe.Pointer(room)]})
					return 1
				},
				release: func(room *mapgenRoomListNode) {
					calls = append(calls, replacementCall{Kind: "release", Room: pointers[unsafe.Pointer(room)]})
					forgetMapgenPointer(unsafe.Pointer(room))
					if size := entry.AfterReleaseSize; size != nil {
						prefab.width, prefab.height = math.Float32frombits(size[0]), math.Float32frombits(size[1])
					}
				},
				allocate: func(width, height int32) *mapgenRankedRoom {
					calls = append(calls, replacementCall{Kind: "allocate", Cells: [2]int32{width, height}, PrefabRoom: tokens[prefab.room]})
					return next
				},
				position: func(room *legacyUint32, point *mapgenWaypointPoint) {
					calls = append(calls, replacementCall{
						Kind: "position", Room: pointers[unsafe.Pointer(room)],
						Point: mapgenWaypointBits(*point), PrefabRoom: tokens[prefab.room],
					})
				},
				list: func(room *legacyUint32) {
					calls = append(calls, replacementCall{Kind: "list", Room: pointers[unsafe.Pointer(room)], PrefabRoom: tokens[prefab.room]})
				},
			}, func(*mapgenThemePrefabRecord, legacyInt32, *mapgenRankedRoom) bool {
				t.Fatal("fixture attempted to connect a room without an exit marker")
				return false
			})
			if result != (entry.Result != 0) || tokens[prefab.room] != entry.Room || next.flags != entry.Flags {
				t.Errorf("result %t, prefab room %q, flags %#x; want %d, %q, %#x", result, tokens[prefab.room], next.flags, entry.Result, entry.Room, entry.Flags)
			}
			if len(calls) != len(entry.Calls) {
				t.Fatalf("%d calls, want %d", len(calls), len(entry.Calls))
			}
			for i, call := range calls {
				if call != entry.Calls[i] {
					t.Errorf("%s call %d = %+v; want %+v", call.Kind, i, call, entry.Calls[i])
				}
			}
		})
	}
}

func TestMapgenPrefabReplacementClearsRoomAfterAllocationFailure(t *testing.T) {
	old := &mapgenRankedRoom{}
	prefab := mapgenThemePrefabRecord{room: mapgenRankedRoomToken(old)}
	t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(old)) })
	released := false
	result := mapgenReplacePrefabRoom(&prefab, mapgenPrefabReplacementAccess{
		remove: func(*mapgenRoomListNode) int32 { return 1 },
		release: func(room *mapgenRoomListNode) {
			released = true
			forgetMapgenPointer(unsafe.Pointer(room))
		},
		allocate: func(int32, int32) *mapgenRankedRoom { return nil },
	})
	if result || !released || prefab.room != 0 {
		t.Fatalf("result %t, released %t, prefab room %#x; want failure, release and no room", result, released, prefab.room)
	}
}
