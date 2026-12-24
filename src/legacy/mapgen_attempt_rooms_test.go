package legacy

import (
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func newTestMapgenLayout(t *testing.T, half uint32) *mapgenLayout {
	t.Helper()
	layout := &mapgenLayout{theme: &mapgenThemeAlgorithm{gridHalf: half}}
	if !layout.prepareWorkspace(layout.theme) {
		t.Fatal("could not allocate the room layout")
	}
	t.Cleanup(layout.release)
	return layout
}

func addTestMapgenLayoutRoom(t *testing.T, layout *mapgenLayout, x, y, width int32) *mapgenRoomRecord {
	t.Helper()
	room := allocateMapgenRoom(width, 1)
	if room == nil {
		t.Fatal("could not allocate a room")
	}
	game5ConnectorPosition(room, x, y)
	layout.addRoom(room)
	return room
}

func TestMapgenRoomLayoutKeepsOverlappingRoomsInTheirAttempt(t *testing.T) {
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		noxflags.SetEngine(noxflags.EngineNoRendering)
		t.Cleanup(func() { noxflags.UnsetEngine(noxflags.EngineNoRendering) })
	}
	legacyWordsBefore, archiveBefore := legacyWords, *mapArchive
	first, second := newTestMapgenLayout(t, 2), newTestMapgenLayout(t, 4)
	firstRoot := addTestMapgenLayoutRoom(t, first, 0, 0, 1)
	secondRoot := addTestMapgenLayoutRoom(t, second, 0, 0, 2)
	firstEnd := addTestMapgenLayoutRoom(t, first, 2, 0, 1)
	secondEnd := addTestMapgenLayoutRoom(t, second, 2, 0, 1)
	for _, sample := range []struct {
		layout    *mapgenLayout
		root, end *mapgenRoomRecord
	}{{first, firstRoot, firstEnd}, {second, secondRoot, secondEnd}} {
		if got := sample.layout.findRoomAt_521200(&sample.root.mapgenRoomGeometry); got != sample.root {
			t.Fatalf("attempt returned room %p, want %p", got, sample.root)
		}
		*sample.layout.startingRoomWord() = mapgenRoomToken(sample.root)
		sample.layout.trackExpansionRoom(sample.root)
		mapgenAddRoomLink(sample.root, sample.end, 2, mapgenRoomToken)
		sample.layout.rankStartingRooms_4D45D1()
	}
	if first.ranking.head != firstRoot || first.ranking.farthest != firstEnd || second.ranking.head != secondRoot ||
		second.ranking.farthest != secondEnd || first.ranking.maxDistance >= second.ranking.maxDistance {
		t.Fatal("room ranking used a different attempt's root, list, or distance")
	}
	if first.cellAt_520E60(4, 0) != nil || second.cellAt_520E60(4, 0) == nil || first.buffer == second.buffer {
		t.Fatal("attempts shared grid bounds or the work buffer")
	}
	first.release()
	if first.rooms.head != nil || first.ranking != (mapgenRoomRanks{}) || first.buffer != nil || first.grid.table != nil ||
		first.startingRoom != 0 || first.expansionHead != 0 || second.roomAtCell(0, 0) != secondRoot || second.ranking.farthest != secondEnd ||
		second.buffer == nil || second.startingRoom != mapgenRoomToken(secondRoot) || second.expansionHead != second.startingRoom {
		t.Fatal("releasing the first attempt changed the second or retained a released room")
	}
	if legacyWords != legacyWordsBefore || *mapArchive != archiveBefore {
		t.Fatal("the Go attempts changed the legacy layout words")
	}
}

func TestMapgenConnectorChecksOnlyItsLayout(t *testing.T) {
	InitBlobData()
	first, second := newTestMapgenLayout(t, 8), newTestMapgenLayout(t, 8)
	firstStart := addTestMapgenLayoutRoom(t, first, 0, 0, 1)
	firstEnd := addTestMapgenLayoutRoom(t, first, 6, 0, 1)
	secondStart := addTestMapgenLayoutRoom(t, second, 0, 0, 1)
	secondEnd := addTestMapgenLayoutRoom(t, second, 6, 0, 1)
	blocker := addTestMapgenLayoutRoom(t, second, 3, 0, 1)
	start, end := mapgenPrefabIntPoint5262F0{}, mapgenPrefabIntPoint5262F0{x: 6}
	if first.connectHorizontalHall_54BB20(uintptr(mapgenRoomToken(firstStart)), uintptr(mapgenRoomToken(firstEnd)), &start, &end, 1) != 1 {
		t.Fatal("a room in another attempt blocked the first connector")
	}
	connector := first.roomAtCell(3, 0)
	if connector == nil || connector.kind != 4 || mapgenRoomByToken(firstStart.links[2][0]) != connector {
		t.Fatal("the first attempt did not publish and link its connector")
	}
	if second.connectHorizontalHall_54BB20(uintptr(mapgenRoomToken(secondStart)), uintptr(mapgenRoomToken(secondEnd)), &start, &end, 1) != 0 {
		t.Fatal("a connector crossed an occupied cell in its own attempt")
	}
	if first.roomAtCell(3, 0) != connector || first.connectorRoom(0) != connector || second.roomAtCell(3, 0) != blocker ||
		second.connector.count != 0 || second.connectorRoom(0) != nil {
		t.Fatal("failed connector cleanup changed another layout")
	}
}

func TestMapgenPrefabStartsHaveTheirOwnCoordinatesAndCursor(t *testing.T) {
	first, second := new(mapgenLayout), new(mapgenLayout)
	theme := mapgenPrefabTheme{prefabCount: 1}
	theme.radius = 2000
	noDraw := func(int32, int32) int32 {
		t.Fatal("one prefab shouldn't shuffle its starting position")
		return 0
	}
	first.preparePrefabStarts_525DF0(&theme, noDraw, func(float32, float32) float64 { return 160 })
	second.preparePrefabStarts_525DF0(&theme, noDraw, func(float32, float32) float64 { return -160 })
	var point mapgenWaypointPoint
	room := &mapgenRoomGeometry{}
	if got := first.positionPrefabRoom_526260(room, &point); got != 4 || first.prefabStarts.cursor != 1 || second.prefabStarts.cursor != 0 {
		t.Fatalf("first prefab start snapped to %d or advanced the other cursor", got)
	}
	if got := second.positionPrefabRoom_526260(room, &point); got != -4 || second.prefabStarts.cursor != 1 {
		t.Fatalf("second prefab start snapped to %d", got)
	}
}
