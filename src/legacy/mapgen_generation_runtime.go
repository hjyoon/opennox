package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenThemeHalfGrid() int32 {
	radius := memmap.Float32(0x5D4594, 1549860)
	return x87TruncQwordLow(float64(radius) * 0.030743772)
}

func runMapgenStep(build func(*mapgenDecorByte) legacyInt32) legacyInt32 {
	theme := (*mapgenDecorByte)(memmap.PtrOff(0x5D4594, mapgenThemeOffset))
	mapArchive.roomHead = 0
	SetRandomMapNameFromDebugValue_57C490("theme")
	setMapgenWallMode(0)
	setMapgenWaypointAutoLink(0)
	defer mapgenFreeTheme((*legacyUint32)(unsafe.Pointer(theme)))
	if mapgenReadTheme((*legacyInt32)(unsafe.Pointer(theme)), mapgenNameSlot()) == 0 {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, 1549864) = uint32(mapgenThemeHalfGrid())
	seedMapgenRandom(memmap.Uint32(0x5D4594, 1549872))
	allocateMapgenAreaRecords()
	defer freeMapgenAreaRecords()
	if !prepareMapgenWorkspace((*mapgenThemeBounds)(unsafe.Pointer(theme))) {
		return 0
	}
	result := build(theme)
	releaseMapgenRoomList()
	freeMapgenBuffer()
	releaseMapgenGrid()
	return result
}
func setMapgenWallMode(mode int32) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	legacyWords.mapgenWallRebuildMode_97CB78 = legacyUint32(mode)
	return 1
}

const (
	mapgenWaypointStateBase      = 0x973F18
	mapgenWaypointKindOffset     = 35972
	mapgenWaypointAutoLinkOffset = 35976
)

func setMapgenWaypointAutoLink(mode int32) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	*memmap.PtrUint32(mapgenWaypointStateBase, mapgenWaypointAutoLinkOffset) = uint32(mode)
	return 1
}
