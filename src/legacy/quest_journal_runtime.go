package legacy

import (
	"fmt"
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type questJournalEntry = server.QuestJournalEntry

// GAME.EXE stores the quest-journal list head in the PE32 pointer at 00753B74.
var questJournalHead_753B74 *questJournalEntry

func questJournalHeadInWorld_753B74(world *server.Server) **questJournalEntry {
	if usesSharedMapState(world) {
		return &questJournalHead_753B74
	}
	return &world.QuestJournal.Head
}

func questJournalQualifiedName5005E0(world *server.Server, name string) string {
	qualified, _ := questJournalQualifyString5009B0(name, func() string {
		return questJournalMapNameInWorld_753A6C(world)
	})
	return qualified
}

func questJournalEntryName500540(entry *questJournalEntry) string {
	if entry == nil {
		return ""
	}
	return alloc.GoString(&entry.Name[0])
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

func questJournalFindQualified5005E0(head *questJournalEntry, qualified string) *questJournalEntry {
	for entry := head; entry != nil; entry = entry.Next {
		if questJournalEqualFold5005E0(questJournalEntryName500540(entry), qualified) {
			return entry
		}
	}
	return nil
}

func questJournalFind5005E0(name string) *questJournalEntry {
	return questJournalFindInWorld_5005E0(nil, name)
}

func questJournalFindInWorld_5005E0(world *server.Server, name string) *questJournalEntry {
	qualified := questJournalQualifiedName5005E0(world, name)
	return questJournalFindQualified5005E0(*questJournalHeadInWorld_753B74(world), qualified)
}

// QuestJournalGetInt500750 returns the exact dword stored in a matching entry,
// interpreted as the signed value used by the script stack.
func QuestJournalGetInt500750(name string) int32 {
	return QuestJournalGetIntInWorld_500750(nil, name)
}

func QuestJournalGetIntInWorld_500750(world *server.Server, name string) int32 {
	entry := questJournalFindInWorld_5005E0(world, name)
	if entry == nil {
		return 0
	}
	return int32(entry.Value)
}

// QuestJournalGetFloat500770 returns the stored dword as the float32 value
// produced by GAME.EXE's x87 load/store path. Loading a signaling NaN sets its
// quiet bit while preserving its sign and payload; every other bit pattern is
// returned unchanged.
func QuestJournalGetFloat500770(name string) float32 {
	return QuestJournalGetFloatInWorld_500770(nil, name)
}

func QuestJournalGetFloatInWorld_500770(world *server.Server, name string) float32 {
	entry := questJournalFindInWorld_5005E0(world, name)
	if entry == nil {
		return 0
	}
	bits := entry.Value
	if bits&0x7f800000 == 0x7f800000 && bits&0x007fffff != 0 {
		bits |= 0x00400000
	}
	return math.Float32frombits(bits)
}

func questJournalSetResult500540(name string, kind, value uint32) (entry, result *questJournalEntry) {
	return questJournalSetResultInWorld_500540(nil, name, kind, value)
}

func questJournalSetResultInWorld_500540(world *server.Server, name string, kind, value uint32) (entry, result *questJournalEntry) {
	qualified := questJournalQualifiedName5005E0(world, name)
	head := questJournalHeadInWorld_753B74(world)
	if entry := questJournalFindQualified5005E0(*head, qualified); entry != nil {
		// GAME.EXE fixes the entry kind at creation. Calling the other setter
		// later changes only the value.
		entry.Value = value
		return entry, entry
	}
	// GAME.EXE copies into a 132-byte scratch buffer and node name without a
	// bound. Keep exact behavior for valid C strings while rejecting the
	// overflow domain instead of corrupting the adjacent journal head.
	if len(qualified) >= server.QuestJournalNameBytes {
		return nil, nil
	}
	if usesSharedMapState(world) {
		ptr, _ := alloc.Calloc(1, unsafe.Sizeof(questJournalEntry{}))
		entry = (*questJournalEntry)(ptr)
		if entry == nil {
			return nil, nil
		}
	} else {
		entry = new(questJournalEntry)
	}
	copy(entry.Name[:], qualified)
	entry.Kind = kind
	entry.Value = value
	oldHead := *head
	entry.Next = oldHead
	if oldHead != nil {
		oldHead.Prev = entry
	}
	*head = entry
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
	QuestJournalSetIntInWorld_500540(nil, name, value)
}

func QuestJournalSetIntInWorld_500540(world *server.Server, name string, value int32) {
	questJournalSetResultInWorld_500540(world, name, 0, uint32(value))
}

// QuestJournalSetFloat5006B0 stores the exact float32 bit pattern in a quest
// journal entry. Existing entries retain the kind assigned at creation.
func QuestJournalSetFloat5006B0(name string, value float32) {
	QuestJournalSetFloatInWorld_5006B0(nil, name, value)
}

func QuestJournalSetFloatInWorld_5006B0(world *server.Server, name string, value float32) {
	questJournalSetResultInWorld_500540(world, name, 1, math.Float32bits(value))
}

func questJournalDeleteEntry500790(entry *questJournalEntry) {
	questJournalUnlinkEntry_500790(&questJournalHead_753B74, entry, releaseQuestJournalEntry)
}

func questJournalUnlinkEntry_500790(head **questJournalEntry, entry *questJournalEntry, release func(*questJournalEntry)) {
	questJournalDeleteEntryContract500790(entry, questJournalDeleteEntryHooks500790[*questJournalEntry]{
		loadPrev: func(entry *questJournalEntry) *questJournalEntry {
			return entry.Prev
		},
		loadNext: func(entry *questJournalEntry) *questJournalEntry {
			return entry.Next
		},
		storeNext: func(entry, next *questJournalEntry) {
			entry.Next = next
		},
		storePrev: func(entry, prev *questJournalEntry) {
			entry.Prev = prev
		},
		loadHead: func() *questJournalEntry {
			return *head
		},
		storeHead: func(entry *questJournalEntry) {
			*head = entry
		},
		freeEntry: release,
	})
}

// QuestJournalDelete5007E0 removes exact or wildcard-matching entries using
// GAME.EXE's mixed ASCII-insensitive prefix and case-sensitive strstr rules.
func QuestJournalDelete5007E0(pattern string) {
	QuestJournalDeleteInWorld_5007E0(nil, pattern)
}

func QuestJournalDeleteInWorld_5007E0(world *server.Server, pattern string) {
	head := questJournalHeadInWorld_753B74(world)
	release := func(*questJournalEntry) {} // World-owned nodes are allocated in Go.
	if usesSharedMapState(world) {
		release = releaseQuestJournalEntry
	}
	questJournalDeletePatternContract5007E0(pattern, questJournalDeletePatternHooks5007E0[*questJournalEntry]{
		qualify: func(pattern string) string {
			return questJournalQualifiedName5005E0(world, pattern)
		},
		findExact: func(pattern string) *questJournalEntry {
			return questJournalFindInWorld_5005E0(world, pattern)
		},
		loadHead: func() *questJournalEntry {
			return *head
		},
		loadNext: func(entry *questJournalEntry) *questJournalEntry {
			return entry.Next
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
			questJournalUnlinkEntry_500790(head, entry, release)
		},
	})
}

func questJournalWriteNative500A60(cf *cryptfile.CryptFile) error {
	return questJournalWriteInWorld_500A60(nil, cf)
}

func questJournalWriteInWorld_500A60(world *server.Server, cf *cryptfile.CryptFile) error {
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
				return *questJournalHeadInWorld_753B74(world)
			},
			loadNext: func(entry *questJournalEntry) *questJournalEntry {
				return entry.Next
			},
			checkGameFlags: func(mask uint32) int32 {
				if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameFlag(mask)) {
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
				name := unsafe.Slice(&entry.Name[0], int(size))
				return monsterRWBytes528DB0(cf, name)
			},
			readWriteKind: func(entry *questJournalEntry) error {
				value, err := monsterRWU32(cf, entry.Kind)
				entry.Kind = value
				return err
			},
			loadKind: func(entry *questJournalEntry) uint32 {
				return entry.Kind
			},
			readWriteValue: func(entry *questJournalEntry) error {
				value, err := monsterRWU32(cf, entry.Value)
				entry.Value = value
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
	return questJournalReadInWorld_500B70(nil, cf)
}

func questJournalReadInWorld_500B70(world *server.Server, cf *cryptfile.CryptFile) error {
	var (
		nameBuffer [256]byte
		version    uint16
	)
	result, err := questJournalReadContract500B70(
		&nameBuffer,
		questJournalReadHooks500B70[*[256]byte]{
			deletePattern: func(pattern string) {
				QuestJournalDeleteInWorld_5007E0(world, pattern)
			},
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
				questJournalSetResultInWorld_500540(world, cStringBytes528DB0(buffer[:]), 0, value)
			},
			setBoolean: func(buffer *[256]byte, value uint32) {
				questJournalSetResultInWorld_500540(world, cStringBytes528DB0(buffer[:]), 1, value)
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
