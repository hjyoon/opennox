package legacy

import (
	"unsafe"
)

// The choice and foreach lists are stored in the original fixed-width format.
// The list links are registry tokens, and object links use native pointers.
type mapGenChoiceEntry struct {
	kind uint32
	name [60]byte
}

type mapGenChoiceRecord struct {
	weight int32
	items  [32]mapGenChoiceEntry
	count  int32
	next   uint32
}

type mapGenForeachRecord struct {
	objectType  uint32 // PE32 +0x00.
	choiceToken uint32 // PE32 +0x04.
	nextToken   uint32 // PE32 +0x08.
}

var (
	_ [2060]byte = [unsafe.Sizeof(mapGenChoiceRecord{})]byte{}
	_ [12]byte   = [unsafe.Sizeof(mapGenForeachRecord{})]byte{}
	_ [4]byte    = [unsafe.Offsetof(mapGenForeachRecord{}.choiceToken)]byte{}
	_ [8]byte    = [unsafe.Offsetof(mapGenForeachRecord{}.nextToken)]byte{}
)

func mapGenForeachLookup(ref uintptr) *mapGenForeachRecord {
	return (*mapGenForeachRecord)(resolveMapgenPointer(ref))
}

func (r *mapgenThemeReader) readChoiceItems(choice *mapGenChoiceRecord) string {
	for r.readToken() != 0 {
		word := mapgenUppercaseToken(r.text())
		if word == "END" || word == "OR" {
			return word
		}
		kind, ok := mapgenDecorKeywordIndex(mapgenDecorEntryNames, word)
		if !ok {
			return ""
		}
		entry := &choice.items[choice.count]
		entry.kind = uint32(kind)
		if r.readFixedName((*[60]mapgenDecorChar)(unsafe.Pointer(&entry.name))) == 0 {
			return ""
		}
		// The last slot remains scratch after 31 stored choices.
		if choice.count < int32(len(choice.items)-1) {
			choice.count++
		}
	}
	return ""
}

func (r *mapgenThemeReader) readChoices() (result legacyUint32) {
	if r.file == nil {
		return 0
	}
	var head legacyUint32
	var tail *mapGenChoiceRecord
	defer func() {
		if result == 0 {
			mapgenFreeChoiceList(head)
		}
	}()

	remaining, wildcards := int32(100), int32(0)
	for {
		record, token := mapgenAllocateDecorRecord(uintptr(unsafe.Sizeof(mapGenChoiceRecord{})))
		if record == nil {
			return 0
		}
		choice := (*mapGenChoiceRecord)(record)
		if tail == nil {
			head = token
		} else {
			tail.next = uint32(token)
		}
		tail = choice
		if r.readToken() == 0 {
			return 0
		}
		if r.text() == "*" {
			choice.weight = -1
			wildcards++
		} else {
			choice.weight = r.decimal()
			remaining -= choice.weight
		}
		switch r.readChoiceItems(choice) {
		case "OR":
			continue
		case "END":
			if wildcards != 0 {
				for cur := mapgenResolveDecorChoice(mapgenDecorAddress(head)); cur != nil; cur = mapgenResolveDecorChoice(mapgenDecorAddress(cur.next)) {
					if cur.weight < 0 {
						cur.weight = remaining/wildcards + 1
					}
				}
			}
			return head
		default:
			return 0
		}
	}
}

func (r *mapgenThemeReader) readForeach() (*mapGenForeachRecord, legacyUint32) {
	if r.file == nil || r.readToken() == 0 {
		return nil, 0
	}
	record, token := mapgenAllocateDecorRecord(uintptr(unsafe.Sizeof(mapGenForeachRecord{})))
	if record == nil {
		return nil, 0
	}
	entry := (*mapGenForeachRecord)(record)

	entry.objectType = uint32(int32(mapgenServerInWorld(r.world).Types.IndByID(r.text())))
	if r.readToken() == 0 || mapgenUppercaseToken(r.text()) != "CONTAINS" {
		mapgenReleaseDecorRecord(record)
		return nil, 0
	}
	entry.choiceToken = uint32(r.readChoices())
	if entry.choiceToken == 0 {
		mapgenReleaseDecorRecord(record)
		return nil, 0
	}
	return entry, token
}

func mapgenResolveDecorChoice(ref mapgenDecorAddress) *mapGenChoiceRecord {
	return (*mapGenChoiceRecord)(resolveMapgenPointer(uintptr(ref)))
}
