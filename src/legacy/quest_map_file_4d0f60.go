package legacy

import (
	"time"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	questMapHistoryLimit       = 128
	questMapHistoryRecordBytes = 32
	questMapExtension_5B5E00   = ".map\x00"
	questMapInitialLastIndex   = ^uint32(0)
)

// GAME.EXE stores Quest map history in PE32 scalar records with a 32-byte stride.
type questMapEntry4D0F60 struct {
	Group    uint32   // +0x00, map group from the shared name prefix.
	Name     [20]byte // +0x04, nul-terminated map file name.
	Uses     uint32   // +0x18, accumulated usage count.
	LastUsed uint32   // +0x1C, history clock at last use.
}

type questMapFileStorage struct {
	pathPrefix [mapCyclePathSize - questMapHistoryRecordBytes]byte
	// Element 0 is the fallback at 00748B00 and the tail of the path buffer.
	// The counted records at 00748B20 start with element 1.
	history [questMapHistoryLimit + 1]questMapEntry4D0F60
}

var _ [mapCyclePathSize]byte = [unsafe.Offsetof(questMapFileStorage{}.history) + unsafe.Sizeof(questMapEntry4D0F60{})]byte{}

// Quest selection can return a writable name slot across the C ABI.
var questMapFiles_748720, _ = alloc.New(questMapFileStorage{})

// GAME.EXE 004D1143 writes this word when a selected map is used.
var questMapHistoryLastIndex_5B5D88 = questMapInitialLastIndex

func mapCyclePath_748720() *[mapCyclePathSize]byte {
	// The last 32 bytes are also the history record at index -1.
	return (*[mapCyclePathSize]byte)(unsafe.Pointer(questMapFiles_748720))
}

func questMapHistoryEntry_748B20(index int32) *questMapEntry4D0F60 {
	slot := uint32(index) + 1
	if slot >= uint32(len(questMapFiles_748720.history)) {
		return nil
	}
	return &questMapFiles_748720.history[slot]
}

func questMapHistoryName_748B24(index int32) unsafe.Pointer {
	entry := questMapHistoryEntry_748B20(index)
	if entry == nil {
		return nil
	}
	return unsafe.Pointer(&entry.Name[0])
}

func questMapHistoryRecords(count uint32) []questMapEntry4D0F60 {
	counted := max(0, min(int32(count), questMapHistoryLimit))
	return questMapFiles_748720.history[1 : 1+counted]
}

type questMapFileHooks4D0F60 struct {
	Count     func() uint32
	LastIndex func() uint32
	Clock     func() uint32
	Entry     func(int32) *questMapEntry4D0F60
	Name      func(int32) unsafe.Pointer
	Random    func(int32, int32) int32
}

func questMapEligible4D0F60(h questMapFileHooks4D0F60, index int32, last uint32, threshold int32) bool {
	entry := h.Entry(index)
	if int32(entry.Uses) >= threshold || uint32(index) == last {
		return false
	}
	if previous := h.Entry(int32(last)); previous != nil && entry.Group == previous.Group {
		return false
	}
	// SUB is a DWORD operation, followed by signed JLE in GAME.EXE. Widening
	// before subtraction or comparing the wrapped difference unsigned changes
	// the four-stage cooldown at clock wrap and for a future LastUsed value.
	return int32(h.Clock()-entry.LastUsed) > 4
}

func questMapFile4D0F60(h questMapFileHooks4D0F60) unsafe.Pointer {
	count := int32(h.Count())
	if count == 0 {
		return nil
	}
	if count == 1 {
		return h.Name(0)
	}
	if count <= 0 {
		return h.Name(h.Random(0, count-1))
	}
	var maximum int32
	for index := int32(0); index < count; index++ {
		if uses := int32(h.Entry(index).Uses); uses > maximum {
			maximum = uses
		}
	}
	if maximum == 0 {
		return h.Name(h.Random(0, count-1))
	}
	equal := true
	for index := int32(0); index < count; index++ {
		uses := h.Entry(index).Uses
		for other := int32(1); other < count; other++ {
			if uses != h.Entry(other).Uses {
				equal = false
			}
		}
	}
	threshold := maximum
	if equal {
		threshold++ // Preserve the original DWORD increment, including wrap.
	}
	last := h.LastIndex()
	var eligible int32
	for index := int32(0); index < count; index++ {
		if questMapEligible4D0F60(h, index, last, threshold) {
			eligible++
		}
	}
	choice := h.Random(0, eligible-1)
	// 004D1063/004D1078 reload these two globals after the random callback.
	// The usage threshold is retained. Do not cache an eligible-entry list
	// across this boundary or recompute its threshold from live history.
	count = int32(h.Count())
	if count <= 0 {
		return h.Name(choice)
	}
	last = h.LastIndex()
	var ordinal int32
	for index := int32(0); index < count; index++ {
		if questMapEligible4D0F60(h, index, last, threshold) {
			if ordinal == choice {
				return h.Name(index)
			}
			ordinal++
		}
	}
	return h.Name(choice)
}

func questMapHistoryWords_4D0F60() (count, clock *uint32) {
	return &legacyAddressableWords.questMapHistoryCount_74E650, &legacyAddressableWords.questMapHistoryClock_74E654
}

func SelectQuestMapFile_4D0F60() string {
	return GoStringP(questMapFileCall4D0F60())
}

func buildQuestMapPool_4D0E00() int32 {
	// GAME.EXE 004D0E07/004D0E0D calls srand(time(NULL)) before reading the catalog.
	legacyCRTSeedRand(uint32(time.Now().Unix()))
	count, _ := questMapHistoryWords_4D0F60()
	*count = 0
	for mapEntry := firstMapListEntry_4D09B0(); mapEntry != nil; mapEntry = nextMapListEntry_4D09C0(mapEntry) {
		if mapEntry.Available == 0 || mapListGameModeFlags_4CFFC0(mapEntry)&int32(noxflags.GameModeQuest) == 0 || *count >= questMapHistoryLimit {
			continue
		}
		entry := questMapHistoryEntry_748B20(int32(*count))
		nameLength := copy(entry.Name[:len(entry.Name)-len(questMapExtension_5B5E00)], alloc.GoStringS(mapEntry.Name[:]))
		copy(entry.Name[nameLength:], questMapExtension_5B5E00)
		entry.Group = 0
		*count++
	}

	history := questMapHistoryRecords(*count)
	nextGroup := uint32(1)
	for index := range history {
		entry := &history[index]
		if entry.Group != 0 {
			continue
		}
		entry.Group = nextGroup
		nextGroup++
		prefix := alloc.GoStringS(entry.Name[:6])
		for other := index + 1; other < len(history); other++ {
			candidate := &history[other]
			name := alloc.GoStringS(candidate.Name[:6])
			if len(prefix) == len(name) && questJournalASCIIPrefixEqualFold5007E0(prefix, name, len(prefix)) {
				candidate.Group = entry.Group
			}
		}
	}
	return int32(*count)
}

func BuildQuestMapHistory_4D0E00() { buildQuestMapPool_4D0E00() }

func ResetQuestMapHistory_4D0F30() {
	count, clock := questMapHistoryWords_4D0F60()
	*clock = 1000
	history := questMapHistoryRecords(*count)
	for index := range history {
		entry := &history[index]
		entry.Uses, entry.LastUsed = 0, 0
	}
}

func recordQuestMapUse(name *byte) {
	if name == nil {
		return
	}
	count, clock := questMapHistoryWords_4D0F60()
	history := questMapHistoryRecords(*count)
	for index := range history {
		entry := &history[index]
		if compareLegacyStringBytes(unsafe.Pointer(&entry.Name[0]), unsafe.Pointer(name), -1) != 0 {
			continue
		}
		stamp := *clock
		questMapHistoryLastIndex_5B5D88 = uint32(index)
		entry.Uses++
		entry.LastUsed = stamp
		for other := range history {
			related := &history[other]
			if other != index && related.Group == entry.Group {
				related.Uses++
				related.LastUsed = stamp
			}
		}
		*clock = stamp + 1
		return
	}
}

var questMapFileCall4D0F60 = func() unsafe.Pointer {
	count, clock := questMapHistoryWords_4D0F60()
	if int32(*count) > questMapHistoryLimit {
		return nil
	}
	return questMapFile4D0F60(questMapFileHooks4D0F60{
		Count:     func() uint32 { return *count },
		LastIndex: func() uint32 { return questMapHistoryLastIndex_5B5D88 },
		Clock:     func() uint32 { return *clock },
		Entry:     questMapHistoryEntry_748B20,
		Name:      questMapHistoryName_748B24,
		Random:    commonRandomInt,
	})
}
