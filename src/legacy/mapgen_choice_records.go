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

func mapgenReadChoiceItems(file unsafe.Pointer, choice *mapGenChoiceRecord) string {
	scratch := mapgenTokenScratch()
	for mapgenReadToken(file, scratch) != 0 {
		word := mapgenUppercaseToken(mapgenDecorStringPointer(unsafe.Pointer(scratch)))
		if word == "END" || word == "OR" {
			return word
		}
		kind, ok := mapgenDecorKeywordIndex(mapgenDecorEntryNames, word)
		if !ok {
			return ""
		}
		entry := &choice.items[choice.count]
		entry.kind = uint32(kind)
		if mapgenReadFixedName(file, (*[60]mapgenDecorChar)(unsafe.Pointer(&entry.name))) == 0 {
			return ""
		}
		// The last slot remains scratch after 31 stored choices.
		if choice.count < int32(len(choice.items)-1) {
			choice.count++
		}
	}
	return ""
}

func mapgenReadChoices(file unsafe.Pointer) (result legacyUint32) {
	if file == nil {
		return 0
	}
	var head legacyUint32
	var tail *mapGenChoiceRecord
	defer func() {
		if result == 0 {
			mapgenFreeChoiceList(head)
		}
	}()
	scratch := mapgenTokenScratch()
	text := (*mapgenDecorChar)(unsafe.Pointer(scratch))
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
		if mapgenReadToken(file, scratch) == 0 {
			return 0
		}
		if mapgenDecorString(text) == "*" {
			choice.weight = -1
			wildcards++
		} else {
			choice.weight = int32(mapgenDecorDecimal(text))
			remaining -= choice.weight
		}
		switch mapgenReadChoiceItems(file, choice) {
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

func mapgenReadForeach(file unsafe.Pointer) (*mapGenForeachRecord, legacyUint32) {
	scratch := mapgenTokenScratch()
	if file == nil || mapgenReadToken(file, scratch) == 0 {
		return nil, 0
	}
	record, token := mapgenAllocateDecorRecord(uintptr(unsafe.Sizeof(mapGenForeachRecord{})))
	if record == nil {
		return nil, 0
	}
	entry := (*mapGenForeachRecord)(record)
	text := (*mapgenDecorChar)(unsafe.Pointer(scratch))
	entry.objectType = uint32(int32(GetServer().S().Types.IndByID(mapgenDecorString(text))))
	if mapgenReadToken(file, scratch) == 0 || mapgenUppercaseToken(mapgenDecorString(text)) != "CONTAINS" {
		mapgenReleaseDecorRecord(record)
		return nil, 0
	}
	entry.choiceToken = uint32(mapgenReadChoices(file))
	if entry.choiceToken == 0 {
		mapgenReleaseDecorRecord(record)
		return nil, 0
	}
	return entry, token
}

func mapgenResolveDecorChoice(ref mapgenDecorAddress) *mapGenChoiceRecord {
	return (*mapGenChoiceRecord)(resolveMapgenPointer(uintptr(ref)))
}
