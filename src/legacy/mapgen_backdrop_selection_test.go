package legacy

import (
	"testing"
	"unsafe"
)

func TestMapgenBackdropUsesEligibleWeights(t *testing.T) {
	definitions := []mapgenDecorDefinition{
		{frequency: 1, max_room_size: 99, occur_limit: 1},
		{frequency: 4, max_room_size: 99},
		{frequency: 100, max_room_size: 99, constraint_mask: 1},
		{frequency: 100, max_room_size: 99, exhausted: 1},
		{frequency: 100, min_room_size: 26, max_room_size: 99},
		{frequency: 100, max_room_size: 24},
		{max_room_size: 99},
	}
	settings, tokens := registerMapgenBackdropTestDecor(t, definitions)
	room := mapgenRoomRecord{}
	mapgenInitRoomGeometry(&room.mapgenRoomGeometry, 25, 25)

	for _, sample := range []struct {
		roll, total uint64
		selected    int
	}{
		{roll: 1, total: 5, selected: 1},
		{roll: 4, total: 5, selected: 1},
		{roll: 0, total: 5, selected: 0},
		{roll: 0, total: 4, selected: 1},
	} {
		draws := 0
		selected := mapgenSelectUnclassifiedBackdrop(&room, &settings, func(total uint64) uint64 {
			draws++
			if total != sample.total {
				t.Fatalf("eligible weight = %d, want %d", total, sample.total)
			}
			return sample.roll
		})
		if draws != 1 || selected != tokens[sample.selected] {
			t.Errorf("roll %d drew %d times and selected %#x, want one draw and %#x",
				sample.roll, draws, selected, tokens[sample.selected])
		}
	}
	if definitions[0].occur_limit != 0 || definitions[0].exhausted != 1 {
		t.Fatal("selected backdrop did not consume its occurrence limit")
	}
	definitions[1].exhausted = 1
	if selected := mapgenSelectUnclassifiedBackdrop(&room, &settings, func(uint64) uint64 {
		t.Fatal("drew a random weight for an empty candidate set")
		return 0
	}); selected != 0 {
		t.Errorf("empty candidate set selected %#x", selected)
	}
}

func TestMapgenBackdropBuilderUsesSeededDecor(t *testing.T) {
	InitBlobData()
	gameTheme := activeMapgenThemeAlgorithm_74EB78()
	savedRadius, savedRooms := gameTheme.radius, legacyMapgenLayout.rooms
	gameTheme.radius, legacyMapgenLayout.rooms = 100, mapgenRoomList{}
	legacyCRTRand.Lock()
	savedSeed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	t.Cleanup(func() {
		gameTheme.radius, legacyMapgenLayout.rooms = savedRadius, savedRooms
		legacyCRTRand.Lock()
		legacyCRTRand.state = savedSeed
		legacyCRTRand.Unlock()
	})

	settings, tokens := registerMapgenBackdropTestDecor(t, []mapgenDecorDefinition{
		{frequency: 1, max_room_size: 99},
		{frequency: 3, max_room_size: 99},
	})
	theme := mapgenThemeRecord{}
	theme.decorLists[mapgenDecorBackdropSlot] = settings
	var rooms [2]mapgenRoomRecord
	for i := range rooms {
		legacyCRTRand.Lock()
		legacyCRTRand.state = 1
		legacyCRTRand.Unlock()
		room := &rooms[i]
		observed := 0
		observe := func(gotTheme *mapgenThemeRecord, got *mapgenRoomRecord) {
			if gotTheme != &theme {
				t.Fatalf("backdrop received theme %p, want %p", gotTheme, &theme)
			}
			if got != room || room.decor != tokens[1] {
				t.Fatalf("backdrop received room %p with decor %#x, want %p with %#x", got, room.decor, room, tokens[1])
			}
			observed++
		}
		legacyMapgenLayout.buildBackdrop(&theme, mapgenBackdropAccess{
			allocate: func(width, height int32) *mapgenRoomRecord {
				mapgenInitRoomGeometry(&room.mapgenRoomGeometry, width, height)
				return room
			},
			position: func(room *mapgenRoomRecord, pos *mapgenWaypointPoint) {
				setMapgenRoomPosition_521880(&room.mapgenRoomGeometry, pos)
			},
			selectRoom: selectMapgenBackdrop,
			generate:   observe,
			populate:   observe,
			release:    func(*mapgenRoomRecord) {},
		})
		if observed != 2 {
			t.Errorf("backdrop generation and population received %d decor calls, want 2", observed)
		}
		legacyCRTRand.Lock()
		finalSeed := legacyCRTRand.state
		legacyCRTRand.Unlock()
		if want := uint32(214013 + 2531011); finalSeed != want {
			t.Errorf("final seed = %d, want %d after the seeded draw", finalSeed, want)
		}
	}
}

func registerMapgenBackdropTestDecor(t *testing.T, definitions []mapgenDecorDefinition) (mapgenDecorSettings, []legacyUint32) {
	t.Helper()
	tokens := make([]legacyUint32, len(definitions))
	settings := mapgenDecorSettings{count: legacyUint32(len(definitions))}
	for i := len(definitions) - 1; i >= 0; i-- {
		raw := unsafe.Pointer(&definitions[i])
		token := legacyUint32(registerMapgenPointer(raw))
		if token == 0 {
			t.Fatal("could not register test decor")
		}
		t.Cleanup(func() { forgetMapgenPointer(raw) })
		definitions[i].next_token = settings.head
		settings.head, tokens[i] = token, token
	}
	return settings, tokens
}
