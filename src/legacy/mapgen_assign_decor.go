package legacy

import (
	"math/bits"
	"unsafe"
)

func mapgenDecorSettingsAt(raw *mapgenDecorByte, index int) *mapgenDecorSettings {
	theme := (*[mapgenThemeWordCount]legacyInt32)(unsafe.Pointer(raw))
	return (*mapgenDecorSettings)(unsafe.Pointer(&theme[index]))
}

func mapgenDecorMatchesBucket(definition *mapgenDecorDefinition, room *mapgenRankedRoom) bool {
	return definition != nil && room != nil &&
		(definition.constraint_mask == 0 || room.bucket&uint32(definition.constraint_mask) != 0)
}

func mapgenDecorFitsRoom(definition *mapgenDecorDefinition, room *mapgenRankedRoom) bool {
	if definition == nil || room == nil {
		return false
	}
	size := max(room.cellDimensions[0], room.cellDimensions[1])
	return size >= definition.min_room_size && size <= definition.max_room_size
}

func mapgenConsumeDecorLimit(settings *mapgenDecorSettings, token legacyUint32) {
	definition := mapgenResolveDecorDefinition(token)
	if settings == nil || definition == nil || definition.occur_limit == 0 {
		return
	}
	definition.occur_limit--
	if definition.occur_limit != 0 {
		return
	}
	for bucket := 1; bucket <= 4; bucket++ {
		if definition.constraint_mask&(1<<bucket) != 0 {
			settings[2+bucket] -= legacyInt32(definition.frequency)
		}
	}

	head := (*legacyUint32)(unsafe.Pointer(&settings[0]))
	link := head
	for *link != 0 && *link != token {
		node := mapgenResolveDecorDefinition(*link)
		if node == nil {
			return
		}
		link = &node.next_token
	}
	if *link == 0 {
		return
	}
	*link = definition.next_token
	definition.next_token = 0
	definition.exhausted = 1
	link = head
	for *link != 0 {
		node := mapgenResolveDecorDefinition(*link)
		if node == nil {
			return
		}
		link = &node.next_token
	}
	*link = token
}

func mapgenSelectRoomDecor(room *mapgenRankedRoom, settings *mapgenDecorSettings) legacyUint32 {
	if room == nil || settings == nil {
		return 0
	}
	for attempt := 0; attempt <= 100; attempt++ {
		bucket := room.bucket
		if bucket == 0 || bucket > 32 || bucket&(bucket-1) != 0 {
			break
		}
		total := settings[2+bits.TrailingZeros32(bucket)]
		if total <= 0 {
			break
		}
		roll := rollMapgenRange(0, total)
		for token := legacyUint32(settings[0]); token != 0; {
			definition := mapgenResolveDecorDefinition(token)
			if definition == nil {
				break
			}
			if mapgenDecorMatchesBucket(definition, room) {
				roll -= legacyInt32(definition.frequency)
				if roll <= 0 {
					if mapgenDecorFitsRoom(definition, room) && definition.exhausted == 0 {
						mapgenConsumeDecorLimit(settings, token)
						return token
					}
					break
				}
			}
			token = definition.next_token
		}
	}
	mapgenRankedRoomToken(room)
	return 0
}

func selectMapgenBackdrop(raw, room *mapgenDecorByte) legacyInt32 {
	if raw == nil || room == nil {
		return 0
	}
	record := (*mapgenRankedRoom)(unsafe.Pointer(room))
	record.decor = mapgenSelectRoomDecor(record, mapgenDecorSettingsAt(raw, 46))
	return legacyInt32(bool2int(record.decor != 0))
}

func mapgenAssignRequiredDecor(settings *mapgenDecorSettings, hall bool) bool {
	for token := legacyUint32(settings[0]); token != 0; {
		definition := mapgenResolveDecorDefinition(token)
		if definition == nil {
			return false
		}
		next := definition.next_token
		if definition.must_occur != 0 && definition.occurred == 0 {
			found := false
			for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
				room := (*mapgenRankedRoom)(unsafe.Pointer(node))
				if room.decor != 0 || mapgenIsHall(uint32(room.kind)) != hall || definition.exhausted != 0 ||
					!mapgenDecorMatchesBucket(definition, room) || !mapgenDecorFitsRoom(definition, room) {
					continue
				}
				mapgenConsumeDecorLimit(settings, token)
				room.decor = token
				definition.occurred = 1
				found = true
				break
			}
			if !found {
				return false
			}
		}
		token = next
	}
	return true
}

func assignMapgenRoomDecor(theme *mapgenDecorByte) legacyInt32 {
	if theme == nil {
		return 0
	}
	rooms := mapgenDecorSettingsAt(theme, 22)
	halls := mapgenDecorSettingsAt(theme, 30)
	if !mapgenAssignRequiredDecor(rooms, false) || !mapgenAssignRequiredDecor(halls, true) {
		return 0
	}
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		if room.decor != 0 {
			continue
		}
		settings := rooms
		if mapgenIsHall(uint32(room.kind)) {
			settings = halls
		}
		room.decor = mapgenSelectRoomDecor(room, settings)
		if room.decor == 0 {
			return 0
		}
	}
	return 1
}
