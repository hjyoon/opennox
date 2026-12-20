package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	mapgenDecorRoomSlot = iota
	mapgenDecorHallSlot
	mapgenDecorTemplateSlot
	mapgenDecorBackdropSlot
	mapgenDecorSlotCount
)

type mapgenDecorSettings struct {
	head          legacyUint32   // +0x00
	count         legacyUint32   // +0x04
	bucketWeights [6]legacyInt32 // +0x08
}

type mapgenDecorTheme struct {
	mapgenPrefabTheme
	decorLists [mapgenDecorSlotCount]mapgenDecorSettings // +0x58, +0x78, +0x98, +0xB8
}

var (
	_ [0x04]byte = [unsafe.Offsetof(mapgenDecorSettings{}.count)]byte{}
	_ [0x08]byte = [unsafe.Offsetof(mapgenDecorSettings{}.bucketWeights)]byte{}
	_ [0x20]byte = [unsafe.Sizeof(mapgenDecorSettings{})]byte{}
	_ [0x58]byte = [unsafe.Offsetof(mapgenDecorTheme{}.decorLists)]byte{}
	_ [0xD8]byte = [unsafe.Sizeof(mapgenDecorTheme{})]byte{}
)

func mapgenDecorString(text *mapgenDecorChar) string {
	return alloc.GoString((*byte)(unsafe.Pointer(text)))
}

func mapgenDecorStringPointer(text unsafe.Pointer) string {
	return alloc.GoString((*byte)(text))
}

func mapgenDecorDecimal(text *mapgenDecorChar) int32 {
	return mapgenParseDecimal(mapgenDecorString(text))
}

func mapgenCloneDecorFills(sourceToken legacyUint32) (legacyUint32, bool) {
	var head legacyUint32
	link := &head
	for source := mapgenResolveDecorFill(sourceToken); source != nil; source = mapgenResolveDecorFill(source.next_token) {
		record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenDecorFill{}))
		if record == nil {
			mapgenFreeDecorFillList(head)
			return 0, false
		}
		clone := (*mapgenDecorFill)(record)
		*clone = *source
		clone.next_token = 0
		*link = token
		link = &clone.next_token
	}
	return head, true
}

func mapgenFindNamedDecor(head *mapgenDecorDefinition, name string) *mapgenDecorDefinition {
	for def := head; def != nil; def = mapgenResolveDecorDefinition(def.next_token) {
		if mapgenDecorString(&def.name[0]) == name {
			return def
		}
	}
	return nil
}

func mapgenReadDecorCopy(theme *mapgenDecorTheme, destination *mapgenDecorDefinition, file unsafe.Pointer) legacyInt32 {
	scratch := mapgenTokenScratch()
	if theme == nil || destination == nil || file == nil || mapgenReadToken(file, scratch) == 0 {
		return 0
	}
	var first *mapgenDecorDefinition
	if destination.room_type < mapgenDecorBackdropSlot {
		first = mapgenResolveDecorDefinition(theme.decorLists[destination.room_type].head)
	} else {
		first = mapgenResolveDecorDefinition(legacyUint32(registerMapgenPointer(unsafe.Pointer(destination))))
	}
	name := mapgenDecorStringPointer(unsafe.Pointer(scratch))
	source := mapgenFindNamedDecor(first, name)
	if source == nil {
		source = mapgenFindNamedDecor(mapgenResolveDecorDefinition(theme.decorLists[mapgenDecorTemplateSlot].head), name)
	}
	if source == nil {
		return 0
	}

	var walls, sets, wallCount, setCount legacyUint32
	published := false
	defer func() {
		if !published {
			mapgenFreeWallFloorList(walls)
			mapgenFreeDecorSetList(sets)
		}
	}()
	var wallTail *mapgenWallFloor
	for wall := mapgenResolveWallFloor(source.wall_floors_token); wall != nil; wall = mapgenResolveWallFloor(wall.next_token) {
		record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenWallFloor{}))
		if record == nil {
			return 0
		}
		clone := (*mapgenWallFloor)(record)
		*clone = *wall
		fills, ok := mapgenCloneDecorFills(wall.fills_token)
		if !ok {
			mapgenReleaseDecorRecord(record)
			return 0
		}
		clone.fills_token = fills
		clone.next_token = walls
		walls = token
		if wallTail == nil {
			wallTail = clone
		}
		wallCount++
	}

	link := &sets
	for set := mapgenResolveDecorSet(source.decor_sets_token); set != nil; set = mapgenResolveDecorSet(set.next_token) {
		record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenDecorSet{}))
		if record == nil {
			return 0
		}
		clone := (*mapgenDecorSet)(record)
		*clone = *set
		clone.shares_entries = 1
		clone.next_token = 0
		*link = token
		link = &clone.next_token
		setCount++
	}

	if wallTail != nil {
		wallTail.next_token = destination.wall_floors_token
		destination.wall_floors_token = walls
		destination.wall_floor_count += wallCount
	}
	if sets != 0 {
		*mapgenDecorSetTailLink(destination) = sets
		destination.decor_set_count += setCount
	}
	published = true
	return 1
}

func mapgenFreeChoiceList(ref legacyUint32) {
	for node := mapgenResolveDecorChoice(mapgenDecorAddress(ref)); node != nil; {
		next := mapgenResolveDecorChoice(mapgenDecorAddress(node.next))
		mapgenReleaseDecorRecord(unsafe.Pointer(node))
		node = next
	}
}

func mapgenFreeForeachList(ref legacyUint32) {
	for node := mapGenForeachLookup(uintptr(ref)); node != nil; {
		next := mapGenForeachLookup(uintptr(node.nextToken))
		mapgenFreeChoiceList(legacyUint32(node.choiceToken))
		mapgenReleaseDecorRecord(unsafe.Pointer(node))
		node = next
	}
}

func mapgenFreeDecorFillList(ref legacyUint32) {
	for node := mapgenResolveDecorFill(ref); node != nil; {
		next := mapgenResolveDecorFill(node.next_token)
		mapgenReleaseDecorRecord(unsafe.Pointer(node))
		node = next
	}
}

func mapgenResolveWallFloor(token legacyUint32) *mapgenWallFloor {
	return (*mapgenWallFloor)(resolveMapgenPointer(uintptr(token)))
}

func mapgenFreeWallFloorList(ref legacyUint32) {
	for node := mapgenResolveWallFloor(ref); node != nil; {
		next := mapgenResolveWallFloor(node.next_token)
		mapgenFreeDecorFillList(node.fills_token)
		mapgenReleaseDecorRecord(unsafe.Pointer(node))
		node = next
	}
}

func mapgenResolveDecorEntry(token legacyUint32) *mapgenDecorEntry {
	return (*mapgenDecorEntry)(resolveMapgenPointer(uintptr(token)))
}

func mapgenFreeDecorEntryList(ref legacyUint32) {
	for node := mapgenResolveDecorEntry(ref); node != nil; {
		next := mapgenResolveDecorEntry(node.next_token)
		mapgenFreeChoiceList(node.choices_token)
		mapgenFreeForeachList(node.foreach_token)
		mapgenReleaseDecorRecord(unsafe.Pointer(node))
		node = next
	}
}

func mapgenResolveDecorSet(token legacyUint32) *mapgenDecorSet {
	return (*mapgenDecorSet)(resolveMapgenPointer(uintptr(token)))
}

func mapgenFreeDecorSetList(ref legacyUint32) {
	for node := mapgenResolveDecorSet(ref); node != nil; {
		next := mapgenResolveDecorSet(node.next_token)
		if node.shares_entries == 0 {
			mapgenFreeDecorEntryList(node.entries_token)
		}
		mapgenReleaseDecorRecord(unsafe.Pointer(node))
		node = next
	}
}

func mapgenFreeDecorDefinitionList(ref legacyUint32) {
	for node := mapgenResolveDecorDefinition(ref); node != nil; {
		next := mapgenResolveDecorDefinition(node.next_token)
		mapgenFreeWallFloorList(node.wall_floors_token)
		mapgenFreeDecorSetList(node.decor_sets_token)
		mapgenReleaseDecorRecord(unsafe.Pointer(node))
		node = next
	}
}

func mapgenFreeTheme(raw *legacyUint32) *legacyUint32 {
	if raw == nil {
		return nil
	}
	decor := (*mapgenDecorTheme)(unsafe.Pointer(raw))
	theme := (*[mapgenThemeWordCount]legacyUint32)(unsafe.Pointer(raw))
	// COPY shares entries with earlier definitions and with templates.
	for _, slot := range [...]int{mapgenDecorRoomSlot, mapgenDecorHallSlot, mapgenDecorBackdropSlot, mapgenDecorTemplateSlot} {
		settings := &decor.decorLists[slot]
		mapgenFreeDecorDefinitionList(settings.head)
		settings.head, settings.count = 0, 0
	}
	for _, index := range [...]int{275, 277} {
		for item := mapgenResolveItemSetEntry(theme[index]); item != nil; {
			next := mapgenResolveItemSetEntry(item.next_token)
			mapgenFreeItemSetEntry(item)
			item = next
		}
		theme[index], theme[index+1] = 0, 0
	}
	for prefab := mapgenResolveThemePrefab(decor.prefabHead); prefab != nil; {
		next := mapgenResolveThemePrefab(prefab.next)
		mapgenFreeForeachList(legacyUint32(prefab.foreach))
		mapgenReleaseDecorRecord(unsafe.Pointer(prefab))
		prefab = next
	}
	decor.prefabHead, decor.prefabCount = 0, 0
	return nil
}

func mapgenReadDecor(theme *mapgenDecorTheme, file unsafe.Pointer) legacyInt32 {
	if theme == nil || file == nil {
		return 0
	}
	record, token := mapgenAllocateDecorRecord(unsafe.Sizeof(mapgenDecorDefinition{}))
	if record == nil {
		return 0
	}
	published := false
	defer func() {
		if !published {
			mapgenFreeDecorDefinitionList(token)
		}
	}()

	definition := (*mapgenDecorDefinition)(record)
	definition.frequency = 1000
	definition.max_room_size = 999999
	scratch := mapgenTokenScratch()
	if mapgenReadToken(file, scratch) == 0 || mapgenReadFixedName(file, &definition.name) == 0 {
		return 0
	}
	switch mapgenUppercaseToken(mapgenDecorStringPointer(unsafe.Pointer(scratch))) {
	case "ROOM":
		definition.room_type = mapgenDecorRoomSlot
	case "HALL":
		definition.room_type = mapgenDecorHallSlot
	case "TEMPLATE":
		definition.room_type = mapgenDecorTemplateSlot
	case "BACKDROP":
		definition.room_type = mapgenDecorBackdropSlot
	default:
		return 0
	}

	var surface *mapgenWallFloor
	for mapgenReadToken(file, scratch) != 0 {
		word := mapgenUppercaseToken(mapgenDecorStringPointer(unsafe.Pointer(scratch)))
		result := legacyInt32(1)
		switch word {
		case "END":
			settings := &theme.decorLists[definition.room_type]
			definition.next_token = settings.head
			settings.head = token
			settings.count++
			published = true
			return 1
		case "WALL_FLOOR":
			surface = mapgenReadWallFloor(definition, file)
			if surface == nil {
				return 0
			}
		case "OCCUR_CONSTRAINT":
			result = mapgenReadDecorConstraint(legacyInt32(token), file)
		case "OCCUR_LIMIT":
			result = mapgenReadDecorLimit(legacyInt32(token), file)
		case "MUST_OCCUR":
			definition.must_occur = 1
		case "FREQUENCY":
			result = mapgenReadDecorFrequency(legacyInt32(token), file)
		case "DOOR":
			result = mapgenReadFixedName(file, &definition.door_name)
		case "DOUBLE_DOOR":
			result = mapgenReadFixedName(file, &definition.double_door_name)
		case "ROOM_SIZE_CONSTRAINT":
			result = mapgenReadDecorRoomSize(legacyInt32(token), file)
		case "COPY":
			result = mapgenReadDecorCopy(theme, definition, file)
		case "DECOR_SET":
			result = mapgenReadDecorSet(definition, file)
		default:
			index, ok := mapgenDecorKeywordIndex(mapgenDecorFillNames, word)
			if !ok || surface == nil {
				return 0
			}
			result = mapgenReadDecorFill(surface, legacyInt32(index), file)
		}
		if result == 0 {
			return 0
		}
	}
	return 0
}
