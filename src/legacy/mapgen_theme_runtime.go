package legacy

import (
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func mapgenReadThemeSections(theme *mapgenThemeRecord, file unsafe.Pointer) bool {
	buf := mapgenTokenScratch()
	for mapgenReadToken(file, buf) != 0 {
		var result legacyInt32
		switch mapgenUppercaseToken(alloc.GoString(buf)) {
		case "ALGORITHM_DATA":
			result = legacyInt32(mapgenReadAlgorithm(&theme.mapgenThemeAlgorithm, file))
		case "EXIT":
			result = legacyInt32(mapgenReadExit(&theme.mapgenExitTheme, file))
		case "PREFAB":
			result = mapgenReadThemePrefab(&theme.mapgenPrefabTheme, file)
		case "AMBIENT_LIGHT":
			for channel := range theme.ambientColor {
				if mapgenReadToken(file, buf) == 0 {
					return false
				}
				theme.ambientColor[channel] = uint32(mapgenParseDecimal(alloc.GoString(buf)))
			}
			continue
		case "SPELL_SET":
			result = legacyInt32(mapgenReadSpellSet(theme, file))
		case "ARMOR_SET":
			result = mapgenReadItemSet(theme, file, mapgenArmorSetSlot)
		case "WEAPON_SET":
			result = mapgenReadItemSet(theme, file, mapgenWeaponSetSlot)
		case "DECOR":
			result = mapgenReadDecor(&theme.mapgenDecorTheme, file)
		}
		if result == 0 {
			return false
		}
	}
	return true
}

func mapgenReadTheme(theme *mapgenThemeRecord, name *byte) legacyInt32 {
	*theme = mapgenThemeRecord{}
	if registerMapgenPointer(unsafe.Pointer(theme)) == 0 {
		return 0
	}
	// GAME.EXE 0051E293–0051E30B sets these defaults before opening the file.
	theme.mapgenThemeAlgorithm = mapgenThemeAlgorithm{
		midHallLength:      5,
		hallLengthVariance: 2,
		midHallWidth:       3,
		hallWidthVariance:  1,
		hallLimit:          3,
		hallBranchRate:     40,
		hallRoomRate:       20,
		midRoomSize:        10,
		roomVariance:       5,
		irregularRoomRate:  20,
		mergeRate:          100,
		adjacentPortalRate: 100,
		useDoors:           1,
		radius:             2000,
		recursionLimit:     100,
		seed:               uint32(time.Now().Unix()),
	}
	*memmap.PtrUint32(0x5D4594, 2487520) = 0
	themeName := "(null)"
	if name != nil {
		themeName = alloc.GoString(name)
	}
	file := binfileOpen408CC0("mapgen/"+themeName+".thm", 0)
	if file == nil || binfileCryptSet408D40(file, 1) == 0 {
		return 0
	}
	parsed := mapgenReadThemeSections(theme, file)
	binfileClose408D90(file)
	decor := &theme.decorLists
	if !parsed || mapgenCheckDecorSettings(&decor[mapgenDecorRoomSlot]) == 0 ||
		mapgenCheckDecorSettings(&decor[mapgenDecorHallSlot]) == 0 {
		return 0
	}
	if backdrop := &decor[mapgenDecorBackdropSlot]; backdrop.head != 0 && mapgenCheckDecorSettings(backdrop) == 0 {
		return 0
	}
	return 1
}
