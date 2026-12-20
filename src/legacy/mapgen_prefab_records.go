package legacy

import (
	"unsafe"
)

const (
	mapgenPrefabNorth5262F0 = iota
	mapgenPrefabSouth5262F0
	mapgenPrefabEast5262F0
	mapgenPrefabWest5262F0
	mapgenPrefabDirections5262F0
)

const (
	mapgenPrefabSouthMarkerTypeOffset_833B00 = 0x833B00 - 0x5D4594
	mapgenPrefabEastMarkerTypeOffset_833B04  = 0x833B04 - 0x5D4594
	mapgenPrefabWestMarkerTypeOffset_833B08  = 0x833B08 - 0x5D4594
)

type mapgenPrefabIntPoint5262F0 struct {
	x int32
	y int32
}

type mapgenPrefabExit5262F0 struct {
	mapgenPrefabIntPoint5262F0
	count   int32
	present int32
}

type mapgenPrefabTheme struct {
	mapgenThemeBounds
	_           [8]byte
	prefabHead  uint32 // +0x50
	prefabCount int32  // +0x54
}

type mapgenThemePrefabRecord struct {
	name           [60]byte // +0x00
	width          float32  // +0x3C
	height         float32  // +0x40
	areaIndex      int32    // +0x44
	required       uint32
	placed         uint32
	markers        [mapgenPrefabDirections5262F0]mapgenPrefabExit5262F0 // +0x50
	maxMarkerCount uint32                                               // +0x90
	room           uint32
	foreach        uint32
	next           uint32
}

var (
	_ [0x50]byte = [unsafe.Offsetof(mapgenPrefabTheme{}.prefabHead)]byte{}
	_ [0x54]byte = [unsafe.Offsetof(mapgenPrefabTheme{}.prefabCount)]byte{}
	_ [0x58]byte = [unsafe.Sizeof(mapgenPrefabTheme{})]byte{}
	_ [8]byte    = [unsafe.Offsetof(mapgenPrefabExit5262F0{}.count)]byte{}
	_ [12]byte   = [unsafe.Offsetof(mapgenPrefabExit5262F0{}.present)]byte{}
	_ [16]byte   = [unsafe.Sizeof(mapgenPrefabExit5262F0{})]byte{}
	_ [160]byte  = [unsafe.Sizeof(mapgenThemePrefabRecord{})]byte{}
	_ [60]byte   = [unsafe.Offsetof(mapgenThemePrefabRecord{}.width)]byte{}
	_ [64]byte   = [unsafe.Offsetof(mapgenThemePrefabRecord{}.height)]byte{}
	_ [68]byte   = [unsafe.Offsetof(mapgenThemePrefabRecord{}.areaIndex)]byte{}
	_ [76]byte   = [unsafe.Offsetof(mapgenThemePrefabRecord{}.placed)]byte{}
	_ [80]byte   = [unsafe.Offsetof(mapgenThemePrefabRecord{}.markers)]byte{}
	_ [144]byte  = [unsafe.Offsetof(mapgenThemePrefabRecord{}.maxMarkerCount)]byte{}
	_ [148]byte  = [unsafe.Offsetof(mapgenThemePrefabRecord{}.room)]byte{}
)

func mapgenResolveThemePrefab(token uint32) *mapgenThemePrefabRecord {
	return (*mapgenThemePrefabRecord)(resolveMapgenPointer(uintptr(token)))
}

func mapgenReadThemePrefabEntry(theme *mapgenPrefabTheme, file unsafe.Pointer) *mapgenThemePrefabRecord {
	scratch := mapgenTokenScratch()
	if theme == nil || file == nil || mapgenReadToken(file, scratch) == 0 {
		return nil
	}
	record, token := mapgenAllocateDecorRecord(uintptr(unsafe.Sizeof(mapgenThemePrefabRecord{})))
	if record == nil {
		return nil
	}
	prefab := (*mapgenThemePrefabRecord)(record)
	if !copyMapgenName(prefab.name[:], mapgenDecorStringPointer(unsafe.Pointer(scratch))) {
		mapgenReleaseDecorRecord(record)
		return nil
	}
	prefab.next = theme.prefabHead
	theme.prefabHead = uint32(token)
	theme.prefabCount++
	return prefab
}

func mapgenReadThemePrefab(theme *mapgenPrefabTheme, file unsafe.Pointer) legacyInt32 {
	if theme == nil || file == nil {
		return 0
	}
	scratch := mapgenTokenScratch()
	var current *mapgenThemePrefabRecord
	required := false
	for mapgenReadToken(file, scratch) != 0 {
		switch mapgenUppercaseToken(mapgenDecorStringPointer(unsafe.Pointer(scratch))) {
		case "END":
			return 1
		case "MUST_OCCUR":
			required = true
		case "AREAMAP":
			current = mapgenReadThemePrefabEntry(theme, file)
			if current == nil {
				return 0
			}
			current.required = uint32(bool2int(required))
			required = false
		case "FOREACH":
			if current == nil {
				return 0
			}
			entry, token := mapgenReadForeach(file)
			if entry == nil {
				return 0
			}
			entry.nextToken = current.foreach
			current.foreach = uint32(token)
		}
	}
	return 0
}
