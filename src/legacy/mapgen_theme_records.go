package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	mapgenThemeSize      = 0x45C
	mapgenThemeWordCount = mapgenThemeSize / 4
)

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
	mapgenDecorTheme
	exits       [4]mapgenExitDefinition // +0xD8
	exitCount   int32                   // +0x1D8
	destination [60]byte                // +0x1DC
}

type mapgenPopulateTheme struct {
	mapgenExitTheme
	ambientColor [3]uint32 // +0x218
}

// mapgenThemeRecord is the complete PE32 theme at 0074EB78.
type mapgenThemeRecord struct {
	mapgenPopulateTheme
	spellIDs   [137]uint32                           // +0x224
	spellCount uint32                                // +0x448
	itemSets   [mapgenItemSetSlotCount]mapgenItemSet // weapons +0x44C, armor +0x454
}

var (
	_ [0x40]byte            = [unsafe.Sizeof(mapgenExitDefinition{})]byte{}
	_ [0xD8]byte            = [unsafe.Offsetof(mapgenExitTheme{}.exits)]byte{}
	_ [0x1D8]byte           = [unsafe.Offsetof(mapgenExitTheme{}.exitCount)]byte{}
	_ [0x1DC]byte           = [unsafe.Offsetof(mapgenExitTheme{}.destination)]byte{}
	_ [0x218]byte           = [unsafe.Offsetof(mapgenPopulateTheme{}.ambientColor)]byte{}
	_ [0x224]byte           = [unsafe.Offsetof(mapgenThemeRecord{}.spellIDs)]byte{}
	_ [0x448]byte           = [unsafe.Offsetof(mapgenThemeRecord{}.spellCount)]byte{}
	_ [0x44C]byte           = [unsafe.Offsetof(mapgenThemeRecord{}.itemSets)]byte{}
	_ [mapgenThemeSize]byte = [unsafe.Sizeof(mapgenThemeRecord{})]byte{}
)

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

// mapgenReadAlgorithm reads the ALGORITHM_DATA section at GAME.EXE 0051EBB0.
func mapgenReadAlgorithm(theme *mapgenThemeAlgorithm, file unsafe.Pointer) int32 {
	token := mapgenTokenScratch()
	for mapgenReadToken(file, token) != 0 {
		if mapgenUppercaseToken(alloc.GoString(token)) == "END" {
			return 1
		}
		value := mapgenReadAlgorithmValue(file)
		if value == nil {
			return 0
		}
		// 0051EC07 examines the shared key after reading the value.
		writeMapgenAlgorithmValue(theme, mapgenUppercaseToken(alloc.GoString(token)), alloc.GoStringS(value))
	}
	return 0
}

func writeMapgenAlgorithmValue(theme *mapgenThemeAlgorithm, key, value string) {
	var field *int32
	switch key {
	case "MIDHALLLENGTH":
		field = &theme.midHallLength
	case "HALLLENGTHVARIANCE":
		field = &theme.hallLengthVariance
	case "MIDHALLWIDTH":
		field = &theme.midHallWidth
	case "HALLWIDTHVARIANCE":
		field = &theme.hallWidthVariance
	case "HALLLIMIT":
		field = &theme.hallLimit
	case "HALLBRANCHRATE":
		field = &theme.hallBranchRate
	case "HALLROOMRATE":
		field = &theme.hallRoomRate
	case "MIDROOMSIZE":
		field = &theme.midRoomSize
	case "ROOMVARIANCE":
		field = &theme.roomVariance
	case "IRREGULARROOMRATE":
		field = &theme.irregularRoomRate
	case "EMPTYROOMRATE":
		field = &theme.emptyRoomRate
	case "MERGERATE":
		field = &theme.mergeRate
	case "ADJACENTPORTALRATE":
		field = &theme.adjacentPortalRate
	case "RECURSIONLIMIT":
		field = &theme.recursionLimit
	case "SEED":
		theme.seed = uint32(mapgenParseDecimal(value))
		return
	case "MAPSIZE":
		theme.radius = legacycrt.AtofFloat32(value)
		return
	case "USEDOORS":
		theme.useDoors = uint32(bool2int(mapgenUppercaseToken(value) == "TRUE"))
		return
	case "DEBUG":
		theme.debug = uint32(bool2int(mapgenUppercaseToken(value) == "TRUE"))
		return
	case "SKELETON":
		theme.skeleton = mapgenSkeletonIndex(value)
		return
	default:
		return
	}
	*field = mapgenParseDecimal(value)
}

func mapgenReadSpellSet(theme *mapgenThemeRecord, file unsafe.Pointer) int32 {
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

func mapgenReadExit(theme *mapgenExitTheme, file unsafe.Pointer) int32 {
	token := mapgenTokenScratch()
	return readMapgenExitSection_51F800(theme, func() (string, bool) {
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
