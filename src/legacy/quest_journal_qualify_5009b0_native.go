package legacy

import (
	"strings"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	questJournalMemoryBase5009B0      = uintptr(0x5D4594)
	questJournalMapNameOffset5009B0   = uintptr(0x753A6C) - questJournalMemoryBase5009B0
	questJournalScratchOffset5009B0   = uintptr(0x753AF0) - questJournalMemoryBase5009B0
	questJournalScratchCapacity5009B0 = server.QuestJournalNameBytes
)

func SetQuestJournalMapName_500510(mapName string) {
	SetQuestJournalMapNameInWorld_500510(nil, mapName)
}

func SetQuestJournalMapNameInWorld_500510(world *server.Server, mapName string) {
	const capacity = questJournalScratchOffset5009B0 - questJournalMapNameOffset5009B0
	if usesSharedMapState(world) {
		slot := memmap.Slice(questJournalMemoryBase5009B0, questJournalMapNameOffset5009B0)[:capacity]
		alloc.StrCopy(slot, mapName)
		return
	}
	mapName, _, _ = strings.Cut(mapName, "\x00")
	world.QuestJournal.MapName = mapName[:min(len(mapName), int(capacity)-1)]
}

func questJournalMapNameInWorld_753A6C(world *server.Server) string {
	if usesSharedMapState(world) {
		return questJournalCurrentMapName5009B0()
	}
	return world.QuestJournal.MapName
}

func questJournalCurrentMapName5009B0() string {
	return memmap.String(questJournalMemoryBase5009B0, questJournalMapNameOffset5009B0)
}

func questJournalScratch5009B0() []byte {
	return memmap.Slice(questJournalMemoryBase5009B0, questJournalScratchOffset5009B0)[:questJournalScratchCapacity5009B0]
}

// questJournalQualifyNative5009B0 materializes GAME.EXE 005009B0's result in
// the original 132-byte shared scratch slot. The original has no bound check;
// the native port preserves every in-domain write and return value while
// leaving the slot unchanged when the terminating NUL would not fit.
func questJournalQualifyNative5009B0(name string) uint32 {
	qualified, result := questJournalQualifyString5009B0(name, questJournalCurrentMapName5009B0)
	if len(qualified) >= questJournalScratchCapacity5009B0 {
		return result
	}
	scratch := questJournalScratch5009B0()
	copy(scratch, qualified)
	scratch[len(qualified)] = 0
	return result
}
