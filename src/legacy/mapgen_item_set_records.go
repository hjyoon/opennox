package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const mapgenMaxItemModifiers = 256

const (
	mapgenWeaponSetSlot = iota
	mapgenArmorSetSlot
	mapgenItemSetSlotCount
)

type mapgenItemSet struct {
	head  legacyUint32 // +0x00
	count int32        // +0x04
}

var (
	_ [0x04]byte = [unsafe.Offsetof(mapgenItemSet{}.count)]byte{}
	_ [0x08]byte = [unsafe.Sizeof(mapgenItemSet{})]byte{}
)

type mapgenItemModifierName [60]byte

func mapgenResolveItemSetEntry(token legacyUint32) *mapgenItemSetEntry {
	return (*mapgenItemSetEntry)(resolveMapgenPointer(uintptr(token)))
}

func mapgenFreeItemSetModifiers(entry *mapgenItemSetEntry) {
	for i, token := range entry.modifier_tokens {
		if ptr := resolveMapgenPointer(uintptr(token)); ptr != nil {
			mapgenReleaseDecorRecord(ptr)
		}
		entry.modifier_tokens[i], entry.modifier_counts[i] = 0, 0
	}
}

func mapgenFreeItemSetEntry(entry *mapgenItemSetEntry) {
	if entry == nil {
		return
	}
	mapgenFreeItemSetModifiers(entry)
	mapgenReleaseDecorRecord(unsafe.Pointer(entry))
}

func mapgenClearItemSetTemplate() {
	entry := mapgenResolveItemSetEntry(legacyUint32(mapArchive.itemSetTemplate))
	mapArchive.itemSetTemplate = 0
	mapgenFreeItemSetEntry(entry)
}

func mapgenItemModifierSlot(word string) int {
	switch word {
	case "EFFECTIVENESS", "QUALITY":
		return 0
	case "MATERIAL":
		return 1
	case "PRIMARY_ENCHANTMENT":
		return 2
	case "SECONDARY_ENCHANTMENT":
		return 3
	default:
		return -1
	}
}

func mapgenMergeItemModifiers(base *mapgenItemSetEntry, slot int, changes []mapgenItemModifierName) ([]mapgenItemModifierName, bool) {
	var merged []mapgenItemModifierName
	if base != nil {
		n := uint32(base.modifier_counts[slot])
		values := (*mapgenItemModifierName)(resolveMapgenPointer(uintptr(base.modifier_tokens[slot])))
		if n > mapgenMaxItemModifiers || n != 0 && values == nil {
			return nil, false
		}
		merged = append(merged, unsafe.Slice(values, int(n))...)
		for i := range merged {
			merged[i][len(merged[i])-1] = 0
		}
	}

	for _, change := range changes {
		remove := change[0] == '-'
		match := change[:]
		if remove {
			match = match[1:]
		}
		word := mapgenUppercaseToken(alloc.GoStringS(match))
		found := -1
		for i := range merged {
			if mapgenUppercaseToken(alloc.GoStringS(merged[i][:])) == word {
				found = i
				break
			}
		}
		if remove {
			if found >= 0 {
				copy(merged[found:], merged[found+1:])
				merged = merged[:len(merged)-1]
			}
		} else if found < 0 {
			if len(merged) >= mapgenMaxItemModifiers {
				return nil, false
			}
			merged = append(merged, change)
		}
	}
	return merged, true
}

func mapgenInstallItemModifiers(entry *mapgenItemSetEntry, parsed *[4][]mapgenItemModifierName) bool {
	base := mapgenResolveItemSetEntry(legacyUint32(mapArchive.itemSetTemplate))
	var replacement mapgenItemSetEntry
	for i, changes := range parsed {
		names, ok := mapgenMergeItemModifiers(base, i, changes)
		if !ok {
			mapgenFreeItemSetModifiers(&replacement)
			return false
		}
		if len(names) == 0 {
			continue
		}
		size := uintptr(len(names)) * uintptr(unsafe.Sizeof(mapgenItemModifierName{}))
		ptr, token := mapgenAllocateDecorRecord(size)
		if ptr == nil {
			mapgenFreeItemSetModifiers(&replacement)
			return false
		}
		copy(unsafe.Slice((*mapgenItemModifierName)(ptr), len(names)), names)
		replacement.modifier_tokens[i] = token
		replacement.modifier_counts[i] = legacyUint32(len(names))
	}
	mapgenFreeItemSetModifiers(entry)
	entry.modifier_tokens, entry.modifier_counts = replacement.modifier_tokens, replacement.modifier_counts
	return true
}

func mapgenReadItemModifiers(entry *mapgenItemSetEntry, file unsafe.Pointer) legacyInt32 {
	if entry == nil || file == nil {
		return 0
	}
	var parsed [4][]mapgenItemModifierName
	scratch := mapgenTokenScratch()
	text := (*mapgenDecorChar)(unsafe.Pointer(scratch))
	read := func() bool { return mapgenReadToken(file, scratch) != 0 }
	for read() {
		section := mapgenUppercaseToken(mapgenDecorString(text))
		if section == "END" {
			return legacyInt32(bool2int(mapgenInstallItemModifiers(entry, &parsed)))
		}
		slot := mapgenItemModifierSlot(section)
		if slot < 0 {
			return 0
		}
		for {
			if !read() {
				return 0
			}
			word := mapgenDecorString(text)
			if mapgenUppercaseToken(word) == "END" {
				break
			}
			var raw mapgenItemModifierName
			if len(parsed[slot]) >= mapgenMaxItemModifiers || !copyMapgenName(raw[:], word) {
				return 0
			}
			parsed[slot] = append(parsed[slot], raw)
		}
	}
	return 0
}

func mapgenReadItemSet(theme *mapgenDecorPopulationTheme, file unsafe.Pointer, slot int) legacyInt32 {
	if theme == nil || file == nil {
		return 0
	}
	section := [...]string{mapgenWeaponSetSlot: "WEAPON", mapgenArmorSetSlot: "ARMOR"}[slot]
	set := &theme.itemSets[slot]
	mapgenClearItemSetTemplate()
	defer mapgenClearItemSetTemplate()
	scratch := mapgenTokenScratch()
	for mapgenReadToken(file, scratch) != 0 {
		switch mapgenUppercaseToken(mapgenDecorStringPointer(unsafe.Pointer(scratch))) {
		case "END":
			return 1
		case section:
		default:
			continue
		}
		record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenItemSetEntry{}))
		if record == nil {
			return 0
		}
		entry := (*mapgenItemSetEntry)(record)
		if !mapgenReadDecorName(file, &entry.object_name) {
			mapgenFreeItemSetEntry(entry)
			return 0
		}
		isTemplate := mapgenUppercaseToken(mapgenDecorString(&entry.object_name[0])) == "TEMPLATE"
		if (!isTemplate && !mapgenReadDecorName(file, &entry.lookup_name)) ||
			mapgenReadItemModifiers(entry, file) == 0 {
			mapgenFreeItemSetEntry(entry)
			return 0
		}

		if isTemplate {
			mapgenClearItemSetTemplate()
			mapArchive.itemSetTemplate = uint32(token)
			continue
		}
		link := &set.head
		for *link != 0 {
			link = &mapgenResolveItemSetEntry(*link).next_token
		}
		*link = token
		set.count++
	}
	return 0
}
