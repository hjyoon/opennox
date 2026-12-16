package legacy

import (
	"bytes"
	"io"
	"strings"
	"time"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var gameLog = log.New("game")

const (
	mapCycleModes      = 6   // GAME.EXE 004D0A3A clears six mode counts.
	mapCycleMapLimit   = 25  // GAME.EXE 004D0B7B caps each mode at 25 maps.
	mapCycleRecordSize = 128 // GAME.EXE 004D0C0E indexes the name slots in bytes.
	mapCycleLineLimit  = 126 // GAME.EXE 004D0ACD supplies a 127-byte fgets buffer.
	mapCyclePathSize   = 1024

	mapCycleCountsOffset_74E620  = 0x74E620 - 0x5D4594
	mapCycleEnabledOffset_74E658 = 0x74E658 - 0x5D4594
	mapCycleEntriesOffset_749B20 = 0x749B20 - 0x5D4594
	mapCyclePathOffset_748720    = 0x748720 - 0x5D4594

	mapCycleSectionNamesOffset_5B5D58 = 0x5B5D58 - 0x587000
	mapCycleModeFlagsOffset_5B5D5C    = 0x5B5D5C - 0x587000
	mapCycleModeRecordSize            = 8 // PE32 name pointer followed by mode flags.
	questMapExtensionOffset_5B5E00    = 0x5B5E00 - 0x587000
)

// GAME.EXE 004D0C92 (PE32 0x0D0C92) compares each header in the C locale.
func mapCycleSectionMode_4D0C80(line string) int32 {
	headerKey := legacycrt.ASCIINameKey_407B00(line)
	for mode := 0; mode < mapCycleModes; mode++ {
		sectionName := *memmap.PtrPtr(0x587000, mapCycleSectionNamesOffset_5B5D58+mapCycleModeRecordSize*uintptr(mode))
		if sectionName != nil && legacycrt.ASCIINameKey_407B00(alloc.GoString((*byte)(sectionName))) == headerKey {
			return int32(mode)
		}
	}
	return -1
}

type mapCycleRotation struct {
	counts      [mapCycleModes]int32 // PE32 0074E620 (+0x00).
	nextIndices [mapCycleModes]int32 // PE32 0074E638 (+0x18).
}

func mapCycleRotation_74E620() *mapCycleRotation {
	return memmap.PtrT[mapCycleRotation](0x5D4594, mapCycleCountsOffset_74E620)
}

func mapCycleSlot_749B20(mode, index int32) *[mapCycleRecordSize]byte {
	slot := uint32(mode*mapCycleMapLimit + index)
	offset := mapCycleEntriesOffset_749B20 + mapCycleRecordSize*uintptr(slot)
	return memmap.PtrT[[mapCycleRecordSize]byte](0x5D4594, offset)
}

func appendMapCycleEntry(mode int32, name string) {
	count := &mapCycleRotation_74E620().counts[mode]
	slot := mapCycleSlot_749B20(mode, *count)
	alloc.StrCopyZero(slot[:], name)
	*count++
}

func readMapCycleLine(file *binfile.File) (string, bool) {
	raw, err := file.ReadStringLimit(mapCycleLineLimit)
	// GAME.EXE's fgets returns the final chunk when EOF follows its bytes.
	if err != nil && (err != io.EOF || len(raw) == 0) {
		return "", false
	}
	if end := bytes.IndexAny(raw, "\x00\r\n"); end >= 0 {
		raw = raw[:end]
	}
	return string(raw), true
}

func LoadMapCycle_4D0A30() {
	rotation := mapCycleRotation_74E620()
	clear(rotation.counts[:])
	path := memmap.Slice(0x5d4594, mapCyclePathOffset_748720)[:mapCyclePathSize]
	alloc.StrCopyZero(path, datapath.Data()+"\\mapcycle.txt")
	input, err := ifs.Open(alloc.GoStringS(path))
	if err != nil {
		*memmap.PtrUint32(0x5d4594, mapCycleEnabledOffset_74E658) = 0
		return
	}
	file := binfile.NewTextFile(input)
	defer file.Close()

	mode := int32(1)
	if line, ok := readMapCycleLine(file); ok {
		if next := mapCycleSectionMode_4D0C80(line); next >= 0 {
			mode = next
		} else {
			appendMapCycleEntry(mode, line)
		}
	}
	for line, ok := readMapCycleLine(file); ok; line, ok = readMapCycleLine(file) {
		if next := mapCycleSectionMode_4D0C80(line); next >= 0 {
			mode = next
			continue
		}
		if line == "" || rotation.counts[mode] >= mapCycleMapLimit {
			continue
		}
		gameModeFlags := mapCycleModeFlags_4D0C70(mode)
		name, _, _ := strings.Cut(strings.TrimLeft(line, "."), ".")
		if checkMapFile4CFE10(name) &&
			mapMetadataGameModeFlags_4CFFA0(memmap.PtrOff(0x973F18, MapMetadataOffset_974880))&gameModeFlags != 0 {
			appendMapCycleEntry(mode, line)
		}
	}
}

func mapCycleModeFlags_4D0C70(mode int32) int32 {
	offset := uint32(mapCycleModeFlagsOffset_5B5D5C) + mapCycleModeRecordSize*uint32(mode)
	return int32(memmap.Uint32(0x587000, uintptr(offset)))
}

func mapCycleModeByFlags_4D0D50(gameFlags int32) int32 {
	for mode := int32(0); mode < mapCycleModes; mode++ {
		if gameFlags&mapCycleModeFlags_4D0C70(mode) != 0 {
			return mode
		}
	}
	return 0
}

func setMapCycleEnabled_4D0D90(value int32) int32 {
	*memmap.PtrUint32(0x5d4594, mapCycleEnabledOffset_74E658) = uint32(value)
	return value
}

func ClearMapCycle_4D0DA0() {
	rotation := mapCycleRotation_74E620()
	clear(rotation.nextIndices[:])
	clear(rotation.counts[:])
}

func setMapCycleIndex_4D0DC0(gameFlags, nextMapIndex int32) int32 {
	mode := mapCycleModeByFlags_4D0D50(gameFlags)
	mapCycleRotation_74E620().nextIndices[mode] = nextMapIndex
	return mode
}

func mapCycleIndex_4D0DE0(gameFlags int32) int32 {
	mode := mapCycleModeByFlags_4D0D50(gameFlags)
	return mapCycleRotation_74E620().nextIndices[mode]
}

func buildQuestMapPool_4D0E00() int32 {
	// GAME.EXE 004D0E07/004D0E0D calls srand(time(NULL)) before reading the catalog.
	legacyCRTSeedRand(uint32(time.Now().Unix()))
	count, _ := questMapHistoryWords_4D0F60()
	*count = 0
	suffix := memmap.Slice(0x587000, questMapExtensionOffset_5B5E00)[:5]
	for mapEntry := firstMapListEntry_4D09B0(); mapEntry != nil && *count < 128; mapEntry = nextMapListEntry_4D09C0(mapEntry) {
		if mapEntry.Available == 0 || mapListGameModeFlags_4CFFC0(mapEntry)&int32(noxflags.GameModeQuest) == 0 {
			continue
		}
		entry := questMapEntryNative4D0F60(int32(*count))
		nameLength := copy(entry.Name[:len(entry.Name)-len(suffix)], alloc.GoStringS(mapEntry.Name[:]))
		copy(entry.Name[nameLength:], suffix)
		entry.Group = 0
		*count = *count + 1
	}

	nextGroup := uint32(1)
	for index := int32(0); index < int32(*count); index++ {
		entry := questMapEntryNative4D0F60(index)
		if entry.Group != 0 {
			continue
		}
		entry.Group = nextGroup
		nextGroup++
		prefix := alloc.GoStringS(entry.Name[:6])
		for other := index + 1; other < int32(*count); other++ {
			candidate := questMapEntryNative4D0F60(other)
			name := alloc.GoStringS(candidate.Name[:6])
			if len(prefix) == len(name) && questJournalASCIIPrefixEqualFold5007E0(prefix, name, len(prefix)) {
				candidate.Group = entry.Group
			}
		}
	}
	return int32(*count)
}

func ResetQuestMapHistory_4D0F30() {
	count, clock := questMapHistoryWords_4D0F60()
	*clock = 1000
	for index := int32(0); index < int32(*count); index++ {
		entry := questMapEntryNative4D0F60(index)
		entry.Uses, entry.LastUsed = 0, 0
	}
}

func nextMapCycleEntry_4D0CF0() *byte {
	mode := mapCycleModeByFlags_4D0D50(int32(noxflags.GetGame()))
	rotation := mapCycleRotation_74E620()
	count := rotation.counts[mode]
	if count == 0 {
		return nil
	}
	index := &rotation.nextIndices[mode]
	// GAME.EXE 004D0D1A accepts equality and 004D0D32 uses signed IDIV.
	if *index > count {
		*index = 0
	}
	selected := *index
	*index = (*index + 1) % count
	return &mapCycleSlot_749B20(mode, selected)[0]
}

func checkMapFile4CFE10(name string) bool {
	if err := Nox_common_checkMapFile(name); err != nil {
		gameLog.Println("check map file:", err)
		return false
	}
	return true
}

func BuildQuestMapHistory_4D0E00() { buildQuestMapPool_4D0E00() }

func NextMapCycleName_4D0CF0() string { return alloc.GoString(nextMapCycleEntry_4D0CF0()) }

func MapCycleEnabled_4D0D70() int {
	return bool2int(memmap.Uint32(0x5D4594, mapCycleEnabledOffset_74E658) != 0 || noxflags.HasEngine(noxflags.EngineNoRendering))
}

func SetMapCycleEnabled_4D0D90(value int) { setMapCycleEnabled_4D0D90(int32(value)) }

func SetMapCycleIndex_4D0DC0(gameFlags uint32, nextMapIndex int) {
	setMapCycleIndex_4D0DC0(int32(gameFlags), int32(nextMapIndex))
}

func MapCycleIndex_4D0DE0(gameFlags uint32) int { return int(mapCycleIndex_4D0DE0(int32(gameFlags))) }
