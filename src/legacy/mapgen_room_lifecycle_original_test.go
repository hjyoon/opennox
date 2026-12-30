package legacy

import (
	"slices"
	"testing"
	"unsafe"
)

func TestMapgenRoomLifecycleAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00521730, 00521760, 005218B0, 00521900, 00521A70 and
	// 00521A40 were replayed with three rooms and three occupied rectangles.
	InitBlobData()
	first, middle, last := &mapgenRoomRecord{}, &mapgenRoomRecord{}, &mapgenRoomRecord{}
	first.kind = 1
	var list mapgenRoomList
	for _, room := range []*mapgenRoomRecord{first, middle, last} {
		t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(room)) })
		if !list.add(room) || list.head != room || room.listPrev != 0 {
			t.Fatalf("failed to prepend room %p", room)
		}
	}
	if mapgenNextListedRoom(last) != middle || mapgenRoomByToken(middle.listPrev) != last ||
		mapgenNextListedRoom(middle) != first || mapgenRoomByToken(first.listPrev) != middle {
		t.Fatal("room order or back links differ after insertion")
	}
	list.remove(middle)
	if list.head != last || mapgenNextListedRoom(last) != first || mapgenRoomByToken(first.listPrev) != last {
		t.Fatal("removing the middle room did not join its neighbors")
	}
	if mapgenNextListedRoom(middle) != first || mapgenRoomByToken(middle.listPrev) != last {
		t.Fatal("removing the room changed its own links")
	}

	if !mapgenAddRoomLink(last, nil, 0, mapgenRoomToken) || mapgenRoomHasTypeOneNeighbor(last, 0, mapgenRoomByToken) {
		t.Fatal("an empty link should occupy a slot and be skipped during lookup")
	}
	for slot := 1; slot < len(last.links[0]); slot++ {
		if !mapgenAddRoomLink(last, first, 0, mapgenRoomToken) || mapgenRoomByToken(last.links[0][slot]) != first {
			t.Fatalf("link in slot %d was not written", slot)
		}
	}
	if mapgenAddRoomLink(last, middle, 0, mapgenRoomToken) || last.counts[0] != 8 ||
		!mapgenRoomHasTypeOneNeighbor(last, 0, mapgenRoomByToken) {
		t.Fatal("the eight-slot link list changed after reaching capacity")
	}
	if !mapgenLinkRoomsBoth(middle, first, 2, mapgenRoomToken, mapgenOppositeRoomDirection_523960) ||
		mapgenRoomByToken(middle.links[2][0]) != first || mapgenRoomByToken(first.links[3][0]) != middle {
		t.Fatal("two-way linking did not publish the opposite direction")
	}

	rects := [3]mapGenOccupiedRect5227B0{}
	for i := range rects {
		t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&rects[i])) })
	}
	first.occupiedRects = registerMapgenPointer(unsafe.Pointer(&rects[0]))
	last.occupiedRects = registerMapgenPointer(unsafe.Pointer(&rects[1]))
	rects[1].next = registerMapgenPointer(unsafe.Pointer(&rects[2]))
	var released []unsafe.Pointer
	oldRelease := game4SupportReleaseService
	t.Cleanup(func() { game4SupportReleaseService = oldRelease })
	game4SupportReleaseService = func(pointer unsafe.Pointer) {
		if pointer == unsafe.Pointer(first) && first.occupiedRects != 0 ||
			pointer == unsafe.Pointer(last) && last.occupiedRects != 0 {
			t.Error("room released with its occupied rectangle list still set")
		}
		released = append(released, pointer)
	}
	list.releaseAll()
	want := []unsafe.Pointer{
		unsafe.Pointer(&rects[1]), unsafe.Pointer(&rects[2]), unsafe.Pointer(last),
		unsafe.Pointer(&rects[0]), unsafe.Pointer(first),
	}
	if !slices.Equal(released, want) || list != (mapgenRoomList{}) {
		t.Errorf("room list after release = %+v, released %v, want %v in order and an empty list", list, released, want)
	}
}
