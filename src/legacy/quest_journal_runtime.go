package legacy

import (
	"fmt"
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type questJournalEntry struct {
	name  [132]byte          // PE32 +0x00. NUL-terminated, map-qualified name.
	kind  uint32             // PE32 +0x84. Zero for integer and one for binary32.
	value uint32             // PE32 +0x88. Unconverted value bits from the script stack.
	next  *questJournalEntry // PE32 +0x8C. Next entry in the journal list.
	prev  *questJournalEntry // PE32 +0x90. Previous entry in the journal list.
}

// GAME.EXE stores the quest-journal list head in the PE32 pointer at 00753B74.
var questJournalHead_753B74 *questJournalEntry

func questJournalQualifiedName5005E0(name string) string {
	qualified, _ := questJournalQualifyString5009B0(name, func() string {
		return questJournalCurrentMapName5009B0()
	})
	return qualified
}

func questJournalEntryName500540(entry *questJournalEntry) string {
	if entry == nil {
		return ""
	}
	return alloc.GoString(&entry.name[0])
}

func questJournalEqualFold5005E0(left, right string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range len(left) {
		lc, rc := left[i], right[i]
		if 'A' <= lc && lc <= 'Z' {
			lc += 'a' - 'A'
		}
		if 'A' <= rc && rc <= 'Z' {
			rc += 'a' - 'A'
		}
		if lc != rc {
			return false
		}
	}
	return true
}

func questJournalFindQualified5005E0(qualified string) *questJournalEntry {
	for entry := questJournalHead_753B74; entry != nil; entry = entry.next {
		if questJournalEqualFold5005E0(questJournalEntryName500540(entry), qualified) {
			return entry
		}
	}
	return nil
}

func questJournalFind5005E0(name string) *questJournalEntry {
	return questJournalFindQualified5005E0(questJournalQualifiedName5005E0(name))
}

// QuestJournalGetInt500750 returns the exact dword stored in a matching entry,
// interpreted as the signed value used by the script stack.
func QuestJournalGetInt500750(name string) int32 {
	entry := questJournalFind5005E0(name)
	if entry == nil {
		return 0
	}
	return int32(uint32(entry.value))
}

// QuestJournalGetFloat500770 returns the stored dword as the float32 value
// produced by GAME.EXE's x87 load/store path. Loading a signaling NaN sets its
// quiet bit while preserving its sign and payload; every other bit pattern is
// returned unchanged.
func QuestJournalGetFloat500770(name string) float32 {
	entry := questJournalFind5005E0(name)
	if entry == nil {
		return 0
	}
	bits := uint32(entry.value)
	if bits&0x7f800000 == 0x7f800000 && bits&0x007fffff != 0 {
		bits |= 0x00400000
	}
	return math.Float32frombits(bits)
}

func questJournalSetResult500540(name string, kind, value uint32) (entry, result *questJournalEntry) {
	qualified := questJournalQualifiedName5005E0(name)
	if entry := questJournalFindQualified5005E0(qualified); entry != nil {
		// GAME.EXE fixes the entry kind at creation. Calling the other setter
		// later changes only the value.
		entry.value = value
		return entry, entry
	}
	// GAME.EXE copies into a 132-byte scratch buffer and node name without a
	// bound. Keep exact behavior for valid C strings while rejecting the
	// overflow domain instead of corrupting the adjacent journal head.
	if len(qualified) >= 132 {
		return nil, nil
	}
	ptr, _ := alloc.Calloc(1, unsafe.Sizeof(questJournalEntry{}))
	entry = (*questJournalEntry)(ptr)
	if entry == nil {
		return nil, nil
	}
	copy(entry.name[:], qualified)
	entry.kind = kind
	entry.value = value
	oldHead := questJournalHead_753B74
	entry.next = oldHead
	if oldHead != nil {
		oldHead.prev = entry
	}
	questJournalHead_753B74 = entry
	// The original leaves the pre-insertion head in EAX. Consequently the
	// first successful insertion returns NULL and later insertions return the
	// previous head, even though the new entry was allocated and linked.
	return entry, oldHead
}

func questJournalSet500540(name string, kind, value uint32) *questJournalEntry {
	entry, _ := questJournalSetResult500540(name, kind, value)
	return entry
}

// QuestJournalSetInt500540 stores the exact signed script value in a quest
// journal entry. Existing entries retain the kind assigned at creation, just
// like GAME.EXE 00500540.
func QuestJournalSetInt500540(name string, value int32) {
	questJournalSet500540(name, 0, uint32(value))
}

// QuestJournalSetFloat5006B0 stores the exact float32 bit pattern in a quest
// journal entry. Existing entries retain the kind assigned at creation.
func QuestJournalSetFloat5006B0(name string, value float32) {
	questJournalSet500540(name, 1, math.Float32bits(value))
}

func questJournalDeleteEntry500790(entry *questJournalEntry) {
	questJournalDeleteEntryContract500790(entry, questJournalDeleteEntryHooks500790[*questJournalEntry]{
		loadPrev: func(entry *questJournalEntry) *questJournalEntry {
			return entry.prev
		},
		loadNext: func(entry *questJournalEntry) *questJournalEntry {
			return entry.next
		},
		storeNext: func(entry, next *questJournalEntry) {
			entry.next = next
		},
		storePrev: func(entry, prev *questJournalEntry) {
			entry.prev = prev
		},
		loadHead: func() *questJournalEntry {
			return questJournalHead_753B74
		},
		storeHead: func(entry *questJournalEntry) {
			questJournalHead_753B74 = entry
		},
		freeEntry: releaseQuestJournalEntry,
	})
}

// QuestJournalDelete5007E0 removes exact or wildcard-matching entries using
// GAME.EXE's mixed ASCII-insensitive prefix and case-sensitive strstr rules.
func QuestJournalDelete5007E0(pattern string) {
	questJournalDeletePatternContract5007E0(pattern, questJournalDeletePatternHooks5007E0[*questJournalEntry]{
		qualify: func(pattern string) string {
			return questJournalQualifiedName5005E0(pattern)
		},
		findExact: func(pattern string) *questJournalEntry {
			return questJournalFind5005E0(pattern)
		},
		loadHead: func() *questJournalEntry {
			return questJournalHead_753B74
		},
		loadNext: func(entry *questJournalEntry) *questJournalEntry {
			return entry.next
		},
		equalFoldPrefix: func(entry *questJournalEntry, pattern string, count int) bool {
			return questJournalASCIIPrefixEqualFold5007E0(questJournalEntryName500540(entry), pattern, count)
		},
		firstSubstringRemaining: func(entry *questJournalEntry, start int, needle string) (int, bool) {
			name := questJournalEntryName500540(entry)
			if start >= len(name) {
				name = ""
			} else {
				name = name[start:]
			}
			return questJournalFirstSubstringRemaining5007E0(name, needle)
		},
		deleteEntry: func(entry *questJournalEntry) {
			questJournalDeleteEntry500790(entry)
		},
	})
}

func questJournalWriteNative500A60(cf *cryptfile.CryptFile) error {
	if cf == nil {
		return fmt.Errorf("missing quest-journal crypt file")
	}
	var version uint16
	result, err := questJournalWriteContract500A60(
		questJournalWriteHooks500A60[*questJournalEntry]{
			readWriteVersion: func(value uint16) (uint16, error) {
				var transferErr error
				version, transferErr = monsterRWU16(cf, value)
				return version, transferErr
			},
			loadHead: func() *questJournalEntry {
				return questJournalHead_753B74
			},
			loadNext: func(entry *questJournalEntry) *questJournalEntry {
				return entry.next
			},
			checkGameFlags: func(mask uint32) int32 {
				if noxflags.HasGame(noxflags.GameFlag(mask)) {
					return 1
				}
				return 0
			},
			readWriteCount: func(value uint32) error {
				_, err := monsterRWU32(cf, value)
				return err
			},
			scanNameLength: func(entry *questJournalEntry) uint32 {
				return uint32(len(questJournalEntryName500540(entry)))
			},
			readWriteNameLength: func(value uint8) (uint8, error) {
				return monsterRWU8(cf, value)
			},
			readWriteName: func(entry *questJournalEntry, size uint8) error {
				name := unsafe.Slice((*byte)(unsafe.Pointer(&entry.name[0])), int(size))
				return monsterRWBytes528DB0(cf, name)
			},
			readWriteKind: func(entry *questJournalEntry) error {
				value, err := monsterRWU32(cf, uint32(entry.kind))
				entry.kind = value
				return err
			},
			loadKind: func(entry *questJournalEntry) uint32 {
				return uint32(entry.kind)
			},
			readWriteValue: func(entry *questJournalEntry) error {
				value, err := monsterRWU32(cf, uint32(entry.value))
				entry.value = value
				return err
			},
		},
	)
	if err != nil {
		return err
	}
	if result == 0 {
		return fmt.Errorf("unsupported quest-journal version %d", version)
	}
	return nil
}

func questJournalReadNative500B70(cf *cryptfile.CryptFile) error {
	var (
		nameBuffer [256]byte
		version    uint16
	)
	result, err := questJournalReadContract500B70(
		&nameBuffer,
		questJournalReadHooks500B70[*[256]byte]{
			deletePattern: QuestJournalDelete5007E0,
			readWriteVersion: func(value uint16) (uint16, error) {
				if cf == nil {
					return value, fmt.Errorf("missing quest-journal crypt file")
				}
				var transferErr error
				version, transferErr = monsterRWU16(cf, value)
				return version, transferErr
			},
			readCount: func() (uint32, error) {
				return monsterRWU32(cf, 0)
			},
			readNameLength: func() (uint8, error) {
				return monsterRWU8(cf, 0)
			},
			readName: func(buffer *[256]byte, size uint8) error {
				return monsterRWBytes528DB0(cf, buffer[:int(size)])
			},
			storeNameTerminator: func(buffer *[256]byte, index uint8) {
				buffer[index] = 0
			},
			readKind: func() (uint32, error) {
				return monsterRWU32(cf, 0)
			},
			readValue: func() (uint32, error) {
				return monsterRWU32(cf, 0)
			},
			setNumeric: func(buffer *[256]byte, value uint32) {
				questJournalSet500540(cStringBytes528DB0(buffer[:]), 0, value)
			},
			setBoolean: func(buffer *[256]byte, value uint32) {
				questJournalSet500540(cStringBytes528DB0(buffer[:]), 1, value)
			},
		},
	)
	if err != nil {
		return err
	}
	if result == 0 {
		return fmt.Errorf("unsupported quest-journal version %d", version)
	}
	return nil
}
