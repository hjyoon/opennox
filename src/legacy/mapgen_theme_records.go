package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const mapgenThemeWordCount = 0x45c / 4

func mapgenSpellIDByName(name string) int32 {
	id := spell.ParseID("SPELL_" + mapgenUppercaseToken(name))
	if id <= 0 {
		return 0
	}
	return int32(id)
}

const (
	mapGenThemeSpellCountOffset5220E0 = 1096
	mapGenThemeSpellIDsOffset5220E0   = 548
	mapGenThemeSpellStride5220E0      = 4
)

type mapgenExitDefinition struct {
	name [60]byte
	side uint32
}

type mapgenExitTheme struct {
	_           [216]byte
	exits       [4]mapgenExitDefinition
	exitCount   int32
	destination [60]byte
}

var (
	_ [64]byte  = [unsafe.Sizeof(mapgenExitDefinition{})]byte{}
	_ [472]byte = [unsafe.Offsetof(mapgenExitTheme{}.exitCount)]byte{}
	_ [476]byte = [unsafe.Offsetof(mapgenExitTheme{}.destination)]byte{}
)

const mapgenThemeMergeRateIndex = 12

var mapgenAlgorithmIntegerFields = map[string]int{
	"MIDHALLLENGTH": 1, "HALLLENGTHVARIANCE": 2, "MIDHALLWIDTH": 3, "HALLWIDTHVARIANCE": 4,
	"HALLLIMIT": 5, "HALLBRANCHRATE": 6, "HALLROOMRATE": 7, "MIDROOMSIZE": 8,
	"ROOMVARIANCE": 9, "IRREGULARROOMRATE": 10, "EMPTYROOMRATE": 11, "MERGERATE": mapgenThemeMergeRateIndex,
	"ADJACENTPORTALRATE": 13, "RECURSIONLIMIT": 18, "SEED": 19,
}

func mapgenReadAlgorithmValue(file unsafe.Pointer) []byte {
	value := make([]byte, 0, 60)
	put := func(index int, b byte) { value = append(value[:index], b) }
	if mapgenReadPlain(file, put) == 0 || mapgenReadDirective(file) == 0 {
		return nil
	}
	return value
}

func mapgenSkeletonIndex(name string) uint32 {
	name = mapgenUppercaseToken(name)
	for i := uint32(0); ; i++ {
		skeleton := *memmap.PtrPtr(0x587000, 253244+4*uintptr(i))
		if skeleton == nil {
			return 0
		}
		if mapgenUppercaseToken(alloc.GoString((*byte)(skeleton))) == name {
			return i
		}
	}
}

func mapgenReadAlgorithm(raw unsafe.Pointer, file unsafe.Pointer) int32 {
	theme := (*[mapgenThemeWordCount]uint32)(raw)
	token := mapgenTokenScratch()
	for mapgenReadToken(file, token) != 0 {
		if mapgenUppercaseToken(alloc.GoString(token)) == "END" {
			return 1
		}
		value := mapgenReadAlgorithmValue(file)
		if value == nil {
			return 0
		}
		key := mapgenUppercaseToken(alloc.GoString(token))
		switch key {
		case "MAPSIZE":
			theme[16] = math.Float32bits(legacycrt.AtofFloat32(alloc.GoStringS(value)))
		case "USEDOORS":
			theme[14] = uint32(bool2int(mapgenUppercaseToken(alloc.GoStringS(value)) == "TRUE"))
		case "DEBUG":
			theme[15] = uint32(bool2int(mapgenUppercaseToken(alloc.GoStringS(value)) == "TRUE"))
		case "SKELETON":
			theme[0] = mapgenSkeletonIndex(alloc.GoStringS(value))
		default:
			if index, ok := mapgenAlgorithmIntegerFields[key]; ok {
				theme[index] = uint32(mapgenParseDecimal(alloc.GoStringS(value)))
			}
		}
	}
	return 0
}

func mapgenReadSpellSet(raw unsafe.Pointer, file unsafe.Pointer) int32 {
	const maxSpells = 137
	count := (*uint32)(unsafe.Add(raw, mapGenThemeSpellCountOffset5220E0))
	list := (*[maxSpells]uint32)(unsafe.Add(raw, mapGenThemeSpellIDsOffset5220E0))
	token := mapgenTokenScratch()
	for mapgenReadToken(file, token) != 0 {
		if mapgenUppercaseToken(alloc.GoString(token)) == "END" || *count >= maxSpells {
			return 1
		}
		if id := mapgenSpellIDByName(alloc.GoString(token)); id != 0 {
			list[*count] = uint32(id)
			*count++
		}
	}
	return 0
}

func copyMapgenName(dst []byte, name string) bool {
	if len(name) >= len(dst) {
		return false
	}
	alloc.StrCopy(dst, name)
	return true
}

func mapgenReadExit(raw unsafe.Pointer, file unsafe.Pointer) int32 {
	theme := (*mapgenExitTheme)(raw)
	token := mapgenTokenScratch()
	read := func() bool { return mapgenReadToken(file, token) != 0 }
	text := func() string { return alloc.GoString(token) }
	for read() {
		switch mapgenUppercaseToken(text()) {
		case "END":
			return 1
		case "LINKDATA":
			if !read() || !copyMapgenName(theme.destination[:], text()) {
				return 0
			}
		case "OBJECT":
			if !read() || uint32(theme.exitCount) >= uint32(len(theme.exits)) {
				return 0
			}
			exit := &theme.exits[theme.exitCount]
			if !copyMapgenName(exit.name[:], text()) || !read() {
				return 0
			}
			switch mapgenUppercaseToken(text()) {
			case "NORTH":
				exit.side = 0
			case "SOUTH":
				exit.side = 1
			case "EAST":
				exit.side = 2
			case "WEST":
				exit.side = 3
			}
			theme.exitCount++
		default:
			return 0
		}
	}
	return 0
}
