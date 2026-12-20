package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func mapgenVisitPlacedPrefabs(theme *mapgenPrefabTheme, finish func(*mapgenThemePrefabRecord)) {
	for prefab := mapgenResolveThemePrefab(theme.prefabHead); prefab != nil; prefab = mapgenResolveThemePrefab(prefab.next) {
		if prefab.placed != 0 {
			finish(prefab)
		}
	}
}

func mapgenIsPrefabExitMarker(typeID uint16) bool {
	switch uint32(typeID) {
	case mapArchive.northPrefab,
		memmap.Uint32(0x5D4594, mapgenPrefabSouthMarkerTypeOffset_833B00),
		memmap.Uint32(0x5D4594, mapgenPrefabEastMarkerTypeOffset_833B04),
		memmap.Uint32(0x5D4594, mapgenPrefabWestMarkerTypeOffset_833B08):
		return true
	}
	return false
}

type mapgenPrefabFinalization struct {
	selectArchive func(int32) int32
	firstObject   func() *server.Object
	nextObject    func(*server.Object) *server.Object
	removeObject  func(*server.Object) bool
	applyChoices  func(uintptr)
	place         func(float32, float32) bool
}

func mapgenFinalizePrefabs526830(theme *mapgenPrefabTheme, runtime mapgenPrefabFinalization) bool {
	if theme == nil {
		return false
	}
	mapgenVisitPlacedPrefabs(theme, func(prefab *mapgenThemePrefabRecord) {
		runtime.selectArchive(prefab.areaIndex)
		for object := runtime.firstObject(); object != nil; {
			next := runtime.nextObject(object)
			if mapgenIsPrefabExitMarker(object.TypeInd) {
				runtime.removeObject(object)
			}
			object = next
		}
		runtime.applyChoices(uintptr(prefab.foreach))
		if room := mapgenRankedRoomByToken(prefab.room); room != nil {
			runtime.place(float32(mapgenRoomFloat(room.position[0])), float32(mapgenRoomFloat(room.position[1])))
		}
	})
	return true
}

func placeMapgenPrefabs(theme *mapgenDecorByte) bool {
	prefabTheme := (*mapgenPrefabTheme)(unsafe.Pointer(theme))
	return mapgenFinalizePrefabs526830(prefabTheme, mapgenPrefabFinalization{
		selectArchive: selectMapgenArchiveRecord_502D70,
		firstObject:   firstMapgenStagedObject,
		nextObject:    nextMapgenStagedObject,
		removeObject:  removeMapgenStagedObject,
		applyChoices:  func(ref uintptr) { applyMapgenPrefabChoices((*mapgenThemeRecord)(unsafe.Pointer(theme)), ref) },
		place:         func(x, y float32) bool { return mapgenPlaceEntry503B30(x, y) },
	})
}
