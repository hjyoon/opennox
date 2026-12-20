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

// The algorithm fields are the first 0x50 bytes of the original theme record.
type mapgenThemeAlgorithm struct {
	skeleton           uint32  // +0x00
	midHallLength      int32   // +0x04
	hallLengthVariance int32   // +0x08
	midHallWidth       int32   // +0x0C
	hallWidthVariance  int32   // +0x10
	hallLimit          int32   // +0x14
	hallBranchRate     int32   // +0x18
	hallRoomRate       int32   // +0x1C
	midRoomSize        int32   // +0x20
	roomVariance       int32   // +0x24
	irregularRoomRate  int32   // +0x28
	emptyRoomRate      int32   // +0x2C
	mergeRate          int32   // +0x30
	adjacentPortalRate int32   // +0x34
	useDoors           uint32  // +0x38
	debug              uint32  // +0x3C
	radius             float32 // +0x40
	gridHalf           uint32  // +0x44
	recursionLimit     int32   // +0x48
	seed               uint32  // +0x4C
}

var (
	_ [0x04]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.midHallLength)]byte{}
	_ [0x08]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.hallLengthVariance)]byte{}
	_ [0x0C]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.midHallWidth)]byte{}
	_ [0x10]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.hallWidthVariance)]byte{}
	_ [0x14]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.hallLimit)]byte{}
	_ [0x18]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.hallBranchRate)]byte{}
	_ [0x1C]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.hallRoomRate)]byte{}
	_ [0x20]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.midRoomSize)]byte{}
	_ [0x24]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.roomVariance)]byte{}
	_ [0x28]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.irregularRoomRate)]byte{}
	_ [0x2C]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.emptyRoomRate)]byte{}
	_ [0x30]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.mergeRate)]byte{}
	_ [0x34]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.adjacentPortalRate)]byte{}
	_ [0x38]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.useDoors)]byte{}
	_ [0x3C]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.debug)]byte{}
	_ [0x40]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.radius)]byte{}
	_ [0x44]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.gridHalf)]byte{}
	_ [0x48]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.recursionLimit)]byte{}
	_ [0x4C]byte = [unsafe.Offsetof(mapgenThemeAlgorithm{}.seed)]byte{}
	_ [0x50]byte = [unsafe.Sizeof(mapgenThemeAlgorithm{})]byte{}
)

func mapgenSpellIDByName(name string) int32 {
	id := spell.ParseID("SPELL_" + mapgenUppercaseToken(name))
	if id <= 0 {
		return 0
	}
	return int32(id)
}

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
	theme := (*mapgenDecorPopulationTheme)(raw)
	token := mapgenTokenScratch()
	for mapgenReadToken(file, token) != 0 {
		if mapgenUppercaseToken(alloc.GoString(token)) == "END" || theme.spellCount >= uint32(len(theme.spellIDs)) {
			return 1
		}
		if id := mapgenSpellIDByName(alloc.GoString(token)); id != 0 {
			theme.spellIDs[theme.spellCount] = uint32(id)
			theme.spellCount++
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
	token := mapgenTokenScratch()
	return readMapgenExitSection_51F800((*mapgenExitTheme)(raw), func() (string, bool) {
		if mapgenReadToken(file, token) == 0 {
			return "", false
		}
		return alloc.GoString(token), true
	})
}

func (theme *mapgenExitTheme) currentExitDefinition() *mapgenExitDefinition {
	if index := uint32(theme.exitCount); index < uint32(len(theme.exits)) {
		return &theme.exits[index]
	}
	return nil
}

func readMapgenExitSection_51F800(theme *mapgenExitTheme, next func() (string, bool)) int32 {
	for keyword, ok := next(); ok; keyword, ok = next() {
		switch mapgenUppercaseToken(keyword) {
		case "END":
			return 1
		case "LINKDATA":
			destination, ok := next()
			if !ok || !copyMapgenName(theme.destination[:], destination) {
				return 0
			}
		case "OBJECT":
			name, ok := next()
			if !ok {
				return 0
			}
			definition := theme.currentExitDefinition()
			if definition == nil || !copyMapgenName(definition.name[:], name) {
				return 0
			}
			direction, ok := next()
			if !ok {
				return 0
			}
			// GAME.EXE 0051F8CB and the other direction branches reload
			// the count after reading the direction token.
			definition = theme.currentExitDefinition()
			if definition == nil {
				return 0
			}
			switch mapgenUppercaseToken(direction) {
			case "NORTH":
				definition.side = 0
			case "SOUTH":
				definition.side = 1
			case "EAST":
				definition.side = 2
			case "WEST":
				definition.side = 3
			}
			theme.exitCount++
		default:
			return 0
		}
	}
	return 0
}
