package server

const QuestJournalNameBytes = 132

// QuestJournalEntry holds a map-qualified script value at native pointer width.
type QuestJournalEntry struct {
	Name  [QuestJournalNameBytes]byte // PE32 +0x00. NUL-terminated name.
	Kind  uint32                      // PE32 +0x84. Zero for integer and one for binary32.
	Value uint32                      // PE32 +0x88. Value bits from the script stack.
	Next  *QuestJournalEntry          // PE32 +0x8C.
	Prev  *QuestJournalEntry          // PE32 +0x90.
}

// QuestJournalState persists across changes to the world's current map.
type QuestJournalState struct {
	MapName string             // GAME.EXE 00753A6C.
	Head    *QuestJournalEntry // GAME.EXE 00753B74.
}
