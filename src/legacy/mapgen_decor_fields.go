package legacy

import (
	"bytes"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"unsafe"
)

const (
	mapgenDecorConstraintNames = 253144
	mapgenDecorFillNames       = 253200
	mapgenDecorEntryNames      = 253216
)

func mapgenDecorKeywordIndex(offset uintptr, uppercase string) (int, bool) {
	for index := 0; ; index++ {
		name := *memmap.PtrPtr(0x587000, offset+4*uintptr(index))
		if name == nil {
			return 0, false
		}
		if mapgenUppercaseToken(mapgenDecorStringPointer(name)) == uppercase {
			return index, true
		}
	}
}

func mapgenReadDecorConstraint(token legacyInt32, file unsafe.Pointer) legacyInt32 {
	def := mapgenResolveDecorDefinition(legacyUint32(token))
	if def == nil {
		return 0
	}
	def.constraint_mask = 0
	scratch := mapgenTokenScratch()
	if mapgenReadToken(file, scratch) == 0 {
		return 0
	}
	start := (*byte)(unsafe.Pointer(scratch))
	text := unsafe.Slice(start, alloc.StrLen(start))
	if mapgenUppercaseToken(string(text)) == "NONE" {
		return 1
	}
	for len(text) != 0 {
		if text[0] == '+' {
			text = text[1:]
			continue
		}
		end := bytes.IndexByte(text, '+')
		part := text
		if end >= 0 {
			text[end] = 0
			part, text = text[:end], text[end+1:]
		} else {
			text = nil
		}
		index, ok := mapgenDecorKeywordIndex(mapgenDecorConstraintNames, mapgenUppercaseToken(string(part)))
		if !ok {
			return 0
		}
		def.constraint_mask |= mapgenDecorByte(1 << index)
	}
	return 1
}

func mapgenReadDecorLimit(token legacyInt32, file unsafe.Pointer) legacyInt32 {
	def := mapgenResolveDecorDefinition(legacyUint32(token))
	text := mapgenTokenScratch()
	if def == nil || mapgenReadToken(file, text) == 0 {
		return 0
	}
	def.occur_limit = mapgenDecorByte(mapgenDecorDecimal((*mapgenDecorChar)(unsafe.Pointer(text))))
	return 1
}

func mapgenReadDecorFrequency(token legacyInt32, file unsafe.Pointer) legacyInt32 {
	def := mapgenResolveDecorDefinition(legacyUint32(token))
	text := mapgenTokenScratch()
	if def == nil || mapgenReadToken(file, text) == 0 {
		return 0
	}
	switch mapgenUppercaseToken(mapgenDecorStringPointer(unsafe.Pointer(text))) {
	case "COMMON":
		def.frequency = 1000
	case "UNCOMMON":
		def.frequency = 500
	case "RARE":
		def.frequency = 100
	case "VERY_RARE":
		def.frequency = 10
	case "HARDLY_EVER":
		def.frequency = 1
	}
	return 1
}

func mapgenReadDecorRoomSize(token legacyInt32, file unsafe.Pointer) legacyInt32 {
	def := mapgenResolveDecorDefinition(legacyUint32(token))
	text := mapgenTokenScratch()
	if def == nil || mapgenReadToken(file, text) == 0 {
		return 0
	}
	value := (*mapgenDecorChar)(unsafe.Pointer(text))
	def.min_room_size = mapgenDecorInt(mapgenDecorDecimal(value))
	if mapgenReadToken(file, text) == 0 {
		return 0
	}
	if mapgenDecorString(value) == "*" {
		def.max_room_size = 999999
	} else {
		def.max_room_size = mapgenDecorInt(mapgenDecorDecimal(value))
	}
	return 1
}

func mapgenReadFixedName(file unsafe.Pointer, name *[60]mapgenDecorChar) legacyInt32 {
	length := 0
	parsed := mapgenReadPlain(file, func(index int, value byte) {
		length = index + 1
		if index < len(name) {
			name[index] = mapgenDecorChar(value)
		}
	})
	if length > len(name) {
		name[len(name)-1] = 0
		return 0
	}
	if parsed == 0 {
		return 0
	}
	return legacyInt32(mapgenReadDirective(file))
}

func mapgenReadDecorDoor(token legacyInt32, file unsafe.Pointer) legacyInt32 {
	def := mapgenResolveDecorDefinition(legacyUint32(token))
	if def == nil {
		return 0
	}
	return mapgenReadFixedName(file, &def.door_name)
}

func mapgenReadDecorDoubleDoor(token legacyInt32, file unsafe.Pointer) legacyInt32 {
	def := mapgenResolveDecorDefinition(legacyUint32(token))
	if def == nil {
		return 0
	}
	return mapgenReadFixedName(file, &def.double_door_name)
}

func mapgenDecorSetTailLink(def *mapgenDecorDefinition) *legacyUint32 {
	link := &def.decor_sets_token
	for *link != 0 {
		link = &mapgenResolveDecorSet(*link).next_token
	}
	return link
}

func mapgenReadDecorEntry(entry *mapgenDecorEntry, file unsafe.Pointer) bool {
	switch entry._type {
	case 0, 1, 3, 4, 5:
		if !mapgenReadDecorName(file, &entry.name) {
			return false
		}
	}
	if entry._type > 1 {
		return true
	}
	scratch := mapgenTokenScratch()
	text := (*mapgenDecorChar)(unsafe.Pointer(scratch))
	read := func() bool { return mapgenReadToken(file, scratch) != 0 }
	if !read() {
		return false
	}
	if mapgenUppercaseToken(mapgenDecorString(text)) != "DENSITY" {
		entry.min_count = mapgenDecorInt(mapgenDecorDecimal(text))
		if !read() {
			return false
		}
		entry.max_count = mapgenDecorInt(mapgenDecorDecimal(text))
		return true
	}

	entry.density_enabled = 1
	if !read() {
		return false
	}
	entry.density = mapgenDecorFloat(legacycrt.AtofFloat32(mapgenDecorString(text)))
	if !read() {
		return false
	}
	if mapgenDecorString(text) != "*" {
		entry.min_count = mapgenDecorInt(mapgenDecorDecimal(text))
	}
	if !read() {
		return false
	}
	if mapgenDecorString(text) == "*" {
		entry.max_count = 999999
	} else {
		entry.max_count = mapgenDecorInt(mapgenDecorDecimal(text))
	}
	return true
}

func mapgenReadDecorSet(definition *mapgenDecorDefinition, file unsafe.Pointer) legacyInt32 {
	if definition == nil || file == nil {
		return 0
	}
	record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenDecorSet{}))
	if record == nil {
		return 0
	}
	set := (*mapgenDecorSet)(record)
	published := false
	defer func() {
		if !published {
			mapgenFreeDecorSetList(token)
		}
	}()
	scratch := mapgenTokenScratch()
	text := (*mapgenDecorChar)(unsafe.Pointer(scratch))
	read := func() bool { return mapgenReadToken(file, scratch) != 0 }
	if !read() {
		return 0
	}
	set.min_count = mapgenDecorInt(mapgenDecorDecimal(text))
	if !read() {
		return 0
	}
	set.max_count = mapgenDecorInt(mapgenDecorDecimal(text))

	var current *mapgenDecorEntry
	for read() {
		word := mapgenUppercaseToken(mapgenDecorString(text))
		switch word {
		case "END":
			*mapgenDecorSetTailLink(definition) = token
			definition.decor_set_count++
			published = true
			return 1
		case "FOREACH":
			if current == nil || current._type != 1 {
				return 0
			}
			foreach, foreachToken := mapgenReadForeach(file)
			if foreach == nil {
				return 0
			}
			foreach.nextToken = uint32(current.foreach_token)
			current.foreach_token = foreachToken
		case "CONTAINS":
			if current == nil || current._type != 0 {
				return 0
			}
			choices := mapgenReadChoices(file)
			if choices == 0 {
				return 0
			}
			mapgenFreeChoiceList(current.choices_token)
			current.choices_token = choices
		default:
			kind, ok := mapgenDecorKeywordIndex(mapgenDecorEntryNames, word)
			if !ok {
				return 0
			}
			record, entryToken := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenDecorEntry{}))
			if record == nil {
				return 0
			}
			entry := (*mapgenDecorEntry)(record)
			entry._type = legacyUint32(kind)
			entry.next_token = set.entries_token
			set.entries_token = entryToken
			if !mapgenReadDecorEntry(entry, file) {
				return 0
			}
			set.entry_count++
			current = entry
		}
	}
	return 0
}

func mapgenAllocateDecorRecord(size uintptr) (unsafe.Pointer, legacyUint32) {
	record := allocateMapgenMemory(1, size)
	if record == nil {
		return nil, 0
	}
	token := registerMapgenPointer(record)
	if token == 0 {
		game4SupportReleaseMemory(record)
		return nil, 0
	}
	return record, legacyUint32(token)
}

func mapgenReleaseDecorRecord(record unsafe.Pointer) {
	forgetMapgenPointer(record)
	game4SupportReleaseMemory(record)
}

func mapgenReadDecorName(file unsafe.Pointer, destination *[60]mapgenDecorChar) bool {
	buf := mapgenTokenScratch()
	if mapgenReadToken(file, buf) == 0 {
		return false
	}
	dst := (*[60]byte)(unsafe.Pointer(destination))
	return copyMapgenName(dst[:], mapgenDecorStringPointer(unsafe.Pointer(buf)))
}

func mapgenResolveDecorDefinition(token legacyUint32) *mapgenDecorDefinition {
	return (*mapgenDecorDefinition)(resolveMapgenPointer(uintptr(token)))
}

func mapgenReadWallFloor(definition *mapgenDecorDefinition, file unsafe.Pointer) *mapgenWallFloor {
	if definition == nil || file == nil {
		return nil
	}
	record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenWallFloor{}))
	if record == nil {
		return nil
	}
	surface := (*mapgenWallFloor)(record)
	if !mapgenReadDecorName(file, &surface.wall_name) || !mapgenReadDecorName(file, &surface.floor_name) {
		mapgenReleaseDecorRecord(record)
		return nil
	}
	surface.next_token = definition.wall_floors_token
	definition.wall_floors_token = token
	definition.wall_floor_count++
	return surface
}

func mapgenResolveDecorFill(token legacyUint32) *mapgenDecorFill {
	return (*mapgenDecorFill)(resolveMapgenPointer(uintptr(token)))
}

func mapgenReadDecorFill(surface *mapgenWallFloor, kind legacyInt32, file unsafe.Pointer) legacyInt32 {
	if surface == nil || file == nil {
		return 0
	}
	record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenDecorFill{}))
	if record == nil {
		return 0
	}
	fill := (*mapgenDecorFill)(record)
	fill._type = legacyUint32(kind)
	if !mapgenReadDecorName(file, &fill.object_name) || !mapgenReadDecorName(file, &fill.tile_name) {
		mapgenReleaseDecorRecord(record)
		return 0
	}
	tail := mapgenResolveDecorFill(surface.fills_token)
	if tail == nil {
		surface.fills_token = token
		return 1
	}
	for tail.next_token != 0 {
		tail = mapgenResolveDecorFill(tail.next_token)
		if tail == nil {
			mapgenReleaseDecorRecord(record)
			return 0
		}
	}
	tail.next_token = token
	return 1
}

func mapgenCheckDecorSettings(settings *legacyInt32) legacyInt32 {
	if settings == nil {
		return 0
	}
	fields := (*mapgenDecorSettings)(unsafe.Pointer(settings))
	totals := fields[2:]
	clear(totals)
	for def := mapgenResolveDecorDefinition(legacyUint32(fields[0])); def != nil; def = mapgenResolveDecorDefinition(def.next_token) {
		for i := range totals {
			if def.constraint_mask == 0 || def.constraint_mask&(1<<i) != 0 {
				totals[i] += legacyInt32(def.frequency)
			}
		}
	}
	for _, total := range totals {
		if total == 0 {
			return 0
		}
	}
	return 1
}
