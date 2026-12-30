package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenThemeOffset_74EB78              = 0x74EB78 - 0x5D4594
	mapgenWorldToGridScale_583B98 float32 = 0x1.f7b4bap-6
	mapgenDebugThemeKey_5B766C            = "theme"
)

func activeMapgenTheme_74EB78() *mapgenThemeRecord {
	return (*mapgenThemeRecord)(memmap.PtrOff(0x5D4594, mapgenThemeOffset_74EB78))
}

func activeMapgenThemeAlgorithm_74EB78() *mapgenThemeAlgorithm {
	return &activeMapgenTheme_74EB78().mapgenThemeAlgorithm
}

// mapgenThemeHalfGrid_4D452F multiplies the two original binary32 operands
// before truncating the x87 result. GAME.EXE PE32 file offset 0xD452F.
func mapgenThemeHalfGrid_4D452F() int32 {
	return mapgenHalfGrid(activeMapgenThemeAlgorithm_74EB78().radius)
}

func mapgenHalfGrid(radius float32) int32 {
	return x87TruncQwordLow(float64(radius) * float64(mapgenWorldToGridScale_583B98))
}

// generateMapAttempt_4D44E0 loads the theme and runs one generation attempt.
// GAME.EXE PE32 file offset 0xD44E0.
func generateMapAttempt_4D44E0() int {
	return generateMapAttemptInWorld_4D44E0(nil)
}

func generateMapAttemptInWorld_4D44E0(world *server.Server) int {
	var theme *mapgenThemeRecord
	var layout *mapgenLayout
	if world == nil {
		theme, layout = activeMapgenTheme_74EB78(), &legacyMapgenLayout
	} else {
		theme = new(mapgenThemeRecord)
		layout = &mapgenLayout{theme: &theme.mapgenThemeAlgorithm}
	}
	*layout.startingRoomWord() = 0
	if world == nil {
		SetRandomMapNameFromDebugValue_57C490(mapgenDebugThemeKey_5B766C)
	} else if values := world.Map.Debug.Get(mapgenDebugThemeKey_5B766C); len(values) != 0 {
		world.MapgenWorkspace.SetAreaName(values[0])
	}
	setMapgenWallModeInWorld(0, world)
	setMapgenWaypointAutoLink_51D100(0, world)
	defer mapgenFreeTheme_520D50(theme)
	if mapgenReadTheme(theme, mapgenAreaNameInWorld(world), world) == 0 {
		return 0
	}
	theme.gridHalf = uint32(mapgenHalfGrid(theme.radius))
	seedMapgenRandom(theme.seed)
	allocateMapgenAreaRecordsInWorld(world)
	defer freeMapgenAreaRecordsInWorld(world)
	if !layout.prepareWorkspace(&theme.mapgenThemeAlgorithm) {
		return 0
	}
	result := layout.buildRooms(theme, world)
	layout.release()
	return int(result)
}

func setMapgenWallMode_526C40(mode int32) int32 {
	return setMapgenWallModeInWorld(mode, nil)
}

func setMapgenWallModeInWorld(mode int32, world *server.Server) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	mapgenFloorEditorInWorld(world).brush.WallRebuildMode = uint32(mode)
	return 1
}

const (
	mapgenWaypointStateBase             = 0x973F18
	mapgenWaypointKindOffset_97CB9C     = 0x97CB9C - mapgenWaypointStateBase
	mapgenWaypointAutoLinkOffset_97CBA0 = 0x97CBA0 - mapgenWaypointStateBase
)

func setMapgenWaypointAutoLink_51D100(mode int32, world *server.Server) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	_, autoLink := mapgenWaypointWords(world)
	*autoLink = uint32(mode)
	return 1
}
