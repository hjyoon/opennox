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
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var gameLog = log.New("game")

const (
	mapCycleModes      = 6
	mapCycleMapLimit   = 25
	mapCycleRecordSize = 128
	mapCycleCountOff   = 1548428
	mapCycleIndexOff   = 1548452
	mapCycleEnabledOff = 1548484
	mapCycleEntriesOff = 1529228
	mapCyclePathOff    = 1524108
	mapCyclePathSize   = 1024
)

func mapCycleModeIndex(line string) int32 {
	for i := 0; i < mapCycleModes; i++ {
		p := *memmap.PtrPtr(0x587000, uintptr(191832+8*i))
		if p != nil && strings.EqualFold(alloc.GoString((*byte)(p)), line) {
			return int32(i)
		}
	}
	return -1
}

func mapCycleModeCount(mode int32) *uint32 {
	return memmap.PtrUint32(0x5d4594, mapCycleCountOff+4*uintptr(mode))
}

func appendMapCycleEntry(mode int32, name string) {
	count := mapCycleModeCount(mode)
	offset := mapCycleEntriesOff + mapCycleRecordSize*uintptr(uint32(mode)*mapCycleMapLimit+*count)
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

func Nox_xxx_loadMapCycle_4D0A30() {
	clear(memmap.Slice(0x5d4594, mapCycleCountOff)[:4*mapCycleModes])
	path := memmap.Slice(0x5d4594, mapCyclePathOff)[:mapCyclePathSize]
	alloc.StrCopyZero(path, datapath.Data()+"\\mapcycle.txt")
	input, err := ifs.Open(alloc.GoStringS(path))
	if err != nil {
		*memmap.PtrUint32(0x5d4594, mapCycleEnabledOff) = 0
		return
	}
	file := binfile.NewTextFile(input)
	defer file.Close()

	mode := int32(1)
	if line, ok := readMapCycleLine(file); ok {
		if next := mapCycleModeIndex(line); next >= 0 {
			mode = next
		} else {
			appendMapCycleEntry(mode, line)
		}
	}
	for line, ok := readMapCycleLine(file); ok; line, ok = readMapCycleLine(file) {
		if next := mapCycleModeIndex(line); next >= 0 {
			mode = next
			continue
		}
		if line == "" || int32(*mapCycleModeCount(mode)) >= mapCycleMapLimit {
			continue
		}
		mask := mapCycleModeMask(int32(mode))
		name, _, _ := strings.Cut(strings.TrimLeft(line, "."), ".")
		if checkMapFile4CFE10(name) &&
			mapMetadataFlags4CFFA0(memmap.PtrOff(0x973F18, 2408))&mask != 0 {
			appendMapCycleEntry(mode, line)
		}
	}
}

func mapCycleModeMask(index int32) int32 {
	offset := uint32(191836) + 8*uint32(index)
	return int32(memmap.Uint32(0x587000, uintptr(offset)))
}

func mapCycleModeByMask(mask int32) int32 {
	for index := int32(0); index < mapCycleModes; index++ {
		if mask&mapCycleModeMask(index) != 0 {
			return index
		}
	}
	return 0
}

func setMapCycleEnabled(value int32) int32 {
	*memmap.PtrUint32(0x5d4594, mapCycleEnabledOff) = uint32(value)
	return value
}

func ClearMapCycle_4D0DA0() {
	clear(memmap.Slice(0x5d4594, mapCycleIndexOff)[:4*mapCycleModes])
	clear(memmap.Slice(0x5d4594, mapCycleCountOff)[:4*mapCycleModes])
}

func setMapCycleIndex(mask, value int32) int32 {
	index := mapCycleModeByMask(mask)
	*memmap.PtrUint32(0x5d4594, mapCycleIndexOff+4*uintptr(index)) = uint32(value)
	return index
}

func mapCycleIndex(mask int32) int32 {
	return int32(memmap.Uint32(0x5d4594, mapCycleIndexOff+4*uintptr(mapCycleModeByMask(mask))))
}

func selectQuestMapList() int32 {
	count, _ := questMapHistoryWords_4D0F60()
	*count = 0
	suffix := memmap.Slice(0x587000, 192000)[:5]
	for m := firstMapListItem(); m != nil && *count < 128; m = nextMapListItem(m) {
		if m.Field_6 == 0 || mapListGameFlags4CFFC0(m)&int32(noxflags.GameModeQuest) == 0 {
			continue
		}
		entry := questMapEntryNative4D0F60(int32(*count))
		n := copy(entry.Name[:len(entry.Name)-len(suffix)], alloc.GoStringS(m.Name[:]))
		copy(entry.Name[n:], suffix)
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

func nextMapCycleName() *byte {
	mode := mapCycleModeByMask(int32(noxflags.GetGame()))
	count := *mapCycleModeCount(mode)
	if count == 0 {
		return nil
	}
	index := memmap.PtrUint32(0x5D4594, mapCycleIndexOff+4*uintptr(mode))
	if int32(*index) > int32(count) {
		*index = 0
	}
	offset := mapCycleEntriesOff + mapCycleRecordSize*uintptr(*index+uint32(mode)*mapCycleMapLimit)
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

func BuildQuestMapHistory_4D0E00() { selectQuestMapList() }

func Nox_xxx_getSomeMapName_4D0CF0() string { return alloc.GoString(nextMapCycleName()) }

func Sub_4D0D70() int {
	return bool2int(memmap.Uint32(0x5D4594, mapCycleEnabledOff) != 0 || noxflags.HasEngine(noxflags.EngineNoRendering))
}

func Sub_4D0D90(value int) { setMapCycleEnabled(int32(value)) }

func Sub_4D0DC0(mask uint32, value int) { setMapCycleIndex(int32(mask), int32(value)) }

func Sub_4D0DE0(mask uint32) int { return int(mapCycleIndex(int32(mask))) }
