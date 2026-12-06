package legacy

import (
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenVisitPlacedPrefabs(theme *mapgenDecorByte, finish func(*mapgenThemePrefabRecord, *mapgenDecorByte, *mapgenRankedRoom)) {
	words := (*[mapgenThemeWordCount]legacyUint32)(unsafe.Pointer(theme))
	for prefab := mapgenResolveThemePrefab(words[20]); prefab != nil; prefab = mapgenResolveThemePrefab(legacyUint32(prefab.next)) {
		if prefab.placed == 0 {
			continue
		}
		entries := (*mapgenDecorByte)(resolveMapgenPointer(uintptr(prefab.foreach)))
		room := mapgenRankedRoomByToken(prefab.room)
		finish(prefab, entries, room)
	}
}

func mapgenFinalizePrefab(theme *mapgenDecorByte, prefab *mapgenThemePrefabRecord, foreach *mapgenDecorByte, room *mapgenRankedRoom) {
	selectMapgenArchiveRecord_502D70(prefab.areaIndex)
	markers := [...]uint32{
		mapArchive.northPrefab,
		memmap.Uint32(0x5D4594, 2487660),
		memmap.Uint32(0x5D4594, 2487664),
		memmap.Uint32(0x5D4594, 2487668),
	}
	for object := firstMapgenStagedObject(); object != nil; {
		next := nextMapgenStagedObject(object)
		if slices.Contains(markers[:], uint32(object.TypeInd)) {
			removeMapgenStagedObject(object)
		}
		object = next
	}
	applyMapgenPrefabChoices(unsafe.Pointer(theme), uintptr(unsafe.Pointer(foreach)))
	if room != nil {
		position := (*mapgenWorldPoint)(unsafe.Pointer(&room.position[0]))
		mapgenPlaceEntry503B30(position.x, position.y)
	}
}

func placeMapgenPrefabs(theme *mapgenDecorByte) bool {
	if theme == nil {
		return false
	}
	mapgenVisitPlacedPrefabs(theme, func(prefab *mapgenThemePrefabRecord, entries *mapgenDecorByte, room *mapgenRankedRoom) {
		mapgenFinalizePrefab(theme, prefab, entries, room)
	})
	return true
}
