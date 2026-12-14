package legacy

import (
	"bytes"
	"strings"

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
	mapCyclePathSize   = 1024

	mapCycleCountsOffset_74E620  = 0x74E620 - 0x5D4594
	mapCycleIndicesOffset_74E638 = 0x74E638 - 0x5D4594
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

func mapCycleEntryCount(mode int32) *uint32 {
	return memmap.PtrUint32(0x5d4594, mapCycleCountsOffset_74E620+4*uintptr(mode))
}

func appendMapCycleEntry(mode int32, name string) {
	count := mapCycleEntryCount(mode)
	offset := mapCycleEntriesOffset_749B20 + mapCycleRecordSize*uintptr(uint32(mode)*mapCycleMapLimit+*count)
	alloc.StrCopyZero(memmap.Slice(0x5d4594, offset)[:mapCycleRecordSize], name)
	*count = *count + 1
}

func readMapCycleLine(file *binfile.File) (string, bool) {
	raw, err := file.ReadString()
	if err != nil {
		return "", false
	}
	// The previous fgets copied at most 126 bytes and accepted only lines
	// completed before EOF. The original trims CR and LF at the first break.
	raw = raw[:min(len(raw), 126)]
	if end := bytes.IndexAny(raw, "\x00\r\n"); end >= 0 {
		raw = raw[:end]
	}
	return string(raw), true
}

func LoadMapCycle_4D0A30() {
	clear(memmap.Slice(0x5d4594, mapCycleCountsOffset_74E620)[:4*mapCycleModes])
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
		if line == "" || int32(*mapCycleEntryCount(mode)) >= mapCycleMapLimit {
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
	clear(memmap.Slice(0x5d4594, mapCycleIndicesOffset_74E638)[:4*mapCycleModes])
	clear(memmap.Slice(0x5d4594, mapCycleCountsOffset_74E620)[:4*mapCycleModes])
}

func setMapCycleIndex_4D0DC0(gameFlags, nextMapIndex int32) int32 {
	mode := mapCycleModeByFlags_4D0D50(gameFlags)
	*memmap.PtrUint32(0x5d4594, mapCycleIndicesOffset_74E638+4*uintptr(mode)) = uint32(nextMapIndex)
	return mode
}

func mapCycleIndex_4D0DE0(gameFlags int32) int32 {
	mode := mapCycleModeByFlags_4D0D50(gameFlags)
	return int32(memmap.Uint32(0x5d4594, mapCycleIndicesOffset_74E638+4*uintptr(mode)))
}

func buildQuestMapPool_4D0E00() int32 {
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
	count := *mapCycleEntryCount(mode)
	if count == 0 {
		return nil
	}
	index := memmap.PtrUint32(0x5D4594, mapCycleIndicesOffset_74E638+4*uintptr(mode))
	if int32(*index) > int32(count) {
		*index = 0
	}
	offset := mapCycleEntriesOffset_749B20 + mapCycleRecordSize*uintptr(*index+uint32(mode)*mapCycleMapLimit)
	*index = (*index + 1) % count
	return (*byte)(memmap.PtrOff(0x5D4594, offset))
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
