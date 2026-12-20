package legacy

import (
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func mapgenReadThemeSections(theme *[mapgenThemeWordCount]legacyInt32, file unsafe.Pointer) bool {
	buf := mapgenTokenScratch()
	data := unsafe.Pointer(theme)
	for mapgenReadToken(file, buf) != 0 {
		var result legacyInt32
		switch mapgenUppercaseToken(alloc.GoString(buf)) {
		case "ALGORITHM_DATA":
			result = legacyInt32(mapgenReadAlgorithm(data, file))
		case "EXIT":
			result = legacyInt32(mapgenReadExit(data, file))
		case "PREFAB":
			result = mapgenReadThemePrefab((*mapgenPrefabTheme)(data), file)
		case "AMBIENT_LIGHT":
			for i := 134; i <= 136; i++ {
				if mapgenReadToken(file, buf) == 0 {
					return false
				}
				theme[i] = legacyInt32(mapgenParseDecimal(alloc.GoString(buf)))
			}
			continue
		case "SPELL_SET":
			result = legacyInt32(mapgenReadSpellSet(data, file))
		case "ARMOR_SET":
			result = mapgenReadItemSet((*mapgenDecorByte)(data), file, "ARMOR", 277)
		case "WEAPON_SET":
			result = mapgenReadItemSet((*mapgenDecorByte)(data), file, "WEAPON", 275)
		case "DECOR":
			result = mapgenReadDecor((*legacyUint32)(data), file)
		}
		if result == 0 {
			return false
		}
	}
	return true
}

func mapgenReadTheme(record *legacyInt32, name *byte) legacyInt32 {
	theme := (*[mapgenThemeWordCount]legacyInt32)(unsafe.Pointer(record))
	clear(theme[:])
	if registerMapgenPointer(unsafe.Pointer(record)) == 0 {
		return 0
	}
	*theme = [mapgenThemeWordCount]legacyInt32{
		1: 5, 2: 2, 3: 3, 4: 1, 5: 3, 6: 40, 7: 20, 8: 10, 9: 5, 10: 20,
		mapgenThemeMergeRateIndex: 100, 13: 100, 14: 1, 16: 1157234688, 18: 100, 19: legacyInt32(time.Now().Unix()),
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
	if !parsed || mapgenCheckDecorSettings(&theme[22]) == 0 || mapgenCheckDecorSettings(&theme[30]) == 0 {
		return 0
	}
	if theme[46] != 0 && mapgenCheckDecorSettings(&theme[46]) == 0 {
		return 0
	}
	return 1
}
