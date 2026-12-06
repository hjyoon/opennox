package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	mapgenThemeOffset_74EB78                 = 0x74EB78 - 0x5D4594
	mapgenThemeRadiusOffset_74EBB8           = 0x74EBB8 - 0x5D4594
	mapgenThemeHalfGridOffset_74EBBC         = 0x74EBBC - 0x5D4594
	mapgenThemeSeedOffset_74EBC4             = 0x74EBC4 - 0x5D4594
	mapgenWorldToGridScale_583B98    float32 = 0x1.f7b4bap-6
	mapgenDebugThemeKey_5B766C               = "theme"
)

// mapgenThemeHalfGrid_4D452F multiplies the two original binary32 operands
// before truncating the x87 result. GAME.EXE PE32 file offset 0xD452F.
func mapgenThemeHalfGrid_4D452F() int32 {
	radius := memmap.Float32(0x5D4594, mapgenThemeRadiusOffset_74EBB8)
	return x87TruncQwordLow(float64(radius) * float64(mapgenWorldToGridScale_583B98))
}

// generateMapAttempt_4D44E0 loads the theme and runs one generation attempt.
// GAME.EXE PE32 file offset 0xD44E0.
func generateMapAttempt_4D44E0() int {
	theme := (*mapgenDecorByte)(memmap.PtrOff(0x5D4594, mapgenThemeOffset_74EB78))
	mapArchive.startingRoomToken_74EFD8 = 0
	SetRandomMapNameFromDebugValue_57C490(mapgenDebugThemeKey_5B766C)
	setMapgenWallMode(0)
	setMapgenWaypointAutoLink(0)
	defer mapgenFreeTheme((*legacyUint32)(unsafe.Pointer(theme)))
	if mapgenReadTheme((*legacyInt32)(unsafe.Pointer(theme)), mapgenAreaName_5B74E4()) == 0 {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, mapgenThemeHalfGridOffset_74EBBC) = uint32(mapgenThemeHalfGrid_4D452F())
	seedMapgenRandom(memmap.Uint32(0x5D4594, mapgenThemeSeedOffset_74EBC4))
	allocateMapgenAreaRecords()
	defer freeMapgenAreaRecords()
	if !prepareMapgenWorkspace((*mapgenThemeBounds)(unsafe.Pointer(theme))) {
		return 0
	}
	result := mapgenBuildRooms(theme)
	releaseMapgenRoomList()
	freeMapgenBuffer()
	releaseMapgenGrid()
	return int(result)
}

func setMapgenWallMode(mode int32) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	legacyWords.mapgenWallRebuildMode_97CB78 = legacyUint32(mode)
	return 1
}

const (
	mapgenWaypointStateBase             = 0x973F18
	mapgenWaypointKindOffset_97CB9C     = 0x97CB9C - mapgenWaypointStateBase
	mapgenWaypointAutoLinkOffset_97CBA0 = 0x97CBA0 - mapgenWaypointStateBase
)

func setMapgenWaypointAutoLink(mode int32) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	*memmap.PtrUint32(mapgenWaypointStateBase, mapgenWaypointAutoLinkOffset_97CBA0) = uint32(mode)
	return 1
}
