package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	questMapHistoryLastIndexOffset_5B5D88 = 191880  // GAME.EXE 0x4D1143 stores the selected entry index.
	questMapHistoryEntriesOffset_748B20   = 1525132 // GAME.EXE 0x4D0ECC starts the 32-byte entry table.
	questMapHistoryNamesOffset_748B24     = 1525136 // GAME.EXE 0x4D0F7A addresses the name four bytes into the first entry.
)

// GAME.EXE stores Quest map history in PE32 scalar records with a 32-byte stride.
type questMapEntry4D0F60 struct {
	Group    uint32   // +0x00, map group from the shared name prefix.
	Name     [20]byte // +0x04, nul-terminated map file name.
	Uses     uint32   // +0x18, accumulated usage count.
	LastUsed uint32   // +0x1C, history clock at last use.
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
	if entry.Group == h.Entry(int32(last)).Group {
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

func questMapEntryNative4D0F60(index int32) *questMapEntry4D0F60 {
	offset := uint32(questMapHistoryEntriesOffset_748B20) + (uint32(index) << 5)
	return (*questMapEntry4D0F60)(memmap.PtrOff(0x5D4594, uintptr(offset)))
}

func questMapNameNative4D0F60(index int32) unsafe.Pointer {
	offset := uint32(questMapHistoryNamesOffset_748B24) + (uint32(index) << 5)
	return memmap.PtrOff(0x5D4594, uintptr(offset))
}

var questMapFileCall4D0F60 = func() unsafe.Pointer {
	count, clock := questMapHistoryWords_4D0F60()
	return questMapFile4D0F60(questMapFileHooks4D0F60{
		Count:     func() uint32 { return *count },
		LastIndex: func() uint32 { return memmap.Uint32(0x587000, questMapHistoryLastIndexOffset_5B5D88) },
		Clock:     func() uint32 { return *clock },
		Entry:     questMapEntryNative4D0F60,
		Name:      questMapNameNative4D0F60,
		Random:    commonRandomInt,
	})
}
