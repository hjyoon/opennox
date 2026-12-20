package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

const mapGenDecorFreePointScale float32 = 0.9

type mapGenDecorEntry = mapgenDecorEntry
type mapGenDecorSet = mapgenDecorSet
type mapGenDecorDefinition = mapgenDecorDefinition

func mapGenPopulateDecor522340(definition *mapGenDecorDefinition, resolve func(uint32) *mapGenDecorSet,
	populate func(*mapGenDecorSet)) {
	if definition == nil {
		return
	}
	for token := definition.decor_sets_token; token != 0; {
		set := resolve(uint32(token))
		if set == nil {
			return
		}
		populate(set)
		token = set.next_token
	}
}

func mapGenPopulateDecorSet522370(set *mapGenDecorSet, roll func(int32, int32) int32,
	resolve func(uint32) *mapGenDecorEntry, populate func(*mapGenDecorEntry)) {
	if set.entries_token == 0 {
		return
	}
	count := roll(int32(set.min_count), int32(set.max_count))
	count = min(count, int32(set.entry_count))
	headToken := set.entries_token
	head := resolve(uint32(headToken))
	if head == nil {
		return
	}
	tailToken, tail := headToken, head
	head.shuffle_next_token, head.shuffle_prev_token = 0, 0
	token := head.next_token
	for i := int32(1); token != 0 && i < int32(set.entry_count); i++ {
		entry := resolve(uint32(token))
		if entry == nil {
			break
		}
		useTail := roll(1, 100) >= 50
		insertAfter := roll(1, 100) >= 50
		var before, after legacyUint32
		switch {
		case !useTail && !insertAfter:
			after = headToken
		case !useTail:
			before, after = headToken, head.shuffle_next_token
		case !insertAfter:
			before, after = tail.shuffle_prev_token, tailToken
		default:
			before = tailToken
		}
		entry.shuffle_next_token, entry.shuffle_prev_token = after, before
		if before == 0 {
			headToken, head = token, entry
		} else if previous := resolve(uint32(before)); previous != nil {
			previous.shuffle_next_token = token
		}
		if after == 0 {
			tailToken, tail = token, entry
		} else if next := resolve(uint32(after)); next != nil {
			next.shuffle_prev_token = token
		}
		token = entry.next_token
	}
	for i := int32(0); i < count && head != nil; i++ {
		populate(head)
		head = resolve(uint32(head.shuffle_next_token))
	}
}

type mapgenDecorPopulationTheme struct {
	_          [0x224]byte
	spellIDs   [137]uint32                           // 0x224
	spellCount uint32                                // 0x448
	itemSets   [mapgenItemSetSlotCount]mapgenItemSet // weapons +0x44C, armor +0x454
}

var (
	_ [0x224]byte = [unsafe.Offsetof(mapgenDecorPopulationTheme{}.spellIDs)]byte{}
	_ [0x448]byte = [unsafe.Offsetof(mapgenDecorPopulationTheme{}.spellCount)]byte{}
	_ [0x44C]byte = [unsafe.Offsetof(mapgenDecorPopulationTheme{}.itemSets)]byte{}
	_ [0x45C]byte = [unsafe.Sizeof(mapgenDecorPopulationTheme{})]byte{}
)

type mapGenDecorPlacement struct {
	roll      func(int32, int32) int32
	spawn     func(*mapGenDecorEntry) *server.Object
	give      func(*server.Object, uint32)
	lookup    func(*mapGenDecorEntry) int32
	tryObject func(*mapGenDecorEntry, int32) bool
	clear     func()
	find      func(float32, *types.Pointf) bool
	enchanted func(*mapGenDecorEntry, mapgenItemSet) *server.Object
	book      func(*mapGenDecorEntry) *server.Object
	move      func(*server.Object, *types.Pointf)
}

func mapGenPopulateDecorEntry5224B0(entry *mapGenDecorEntry, roomSize *[2]mapgenDimension,
	itemSets *[mapgenItemSetSlotCount]mapgenItemSet, place mapGenDecorPlacement) {
	low, high := int32(entry.min_count), int32(entry.max_count)
	var count int32
	if entry.density_enabled == 0 {
		count = place.roll(low, high)
	} else {
		area := int32(roomSize[0]) * int32(roomSize[1])
		count = x87TruncQwordLow(mulFloat64TowardZero(float64(area), float64(entry.density)))
		if count < low {
			count = low
		} else if count > high {
			count = high
		}
	}
	kind := int(entry._type)
	switch kind {
	case 0:
		for range count {
			if unit := place.spawn(entry); unit != nil {
				place.give(unit, uint32(entry.choices_token))
			}
		}
	case 1:
		index := place.lookup(entry)
		if index < 0 {
			return
		}
		for range count {
			for range 3 {
				if place.tryObject(entry, index) {
					break
				}
			}
		}
	case 2:
		place.clear()
	case 3, 4, 5:
		var point types.Pointf
		if !place.find(mapGenDecorFreePointScale, &point) {
			return
		}
		var unit *server.Object
		if kind == 5 {
			unit = place.book(entry)
		} else {
			unit = place.enchanted(entry, itemSets[kind-3])
		}
		if unit != nil {
			place.move(unit, &point)
		}
	}
}

func populateMapgenRoomDecor(theme, room *mapgenDecorByte) {
	if theme == nil || room == nil {
		return
	}
	roomView := (*mapgenRankedRoom)(unsafe.Pointer(room))
	themeView := (*mapgenDecorPopulationTheme)(unsafe.Pointer(theme))
	definition := (*mapGenDecorDefinition)(resolveMapgenPointer(uintptr(roomView.decor)))
	roll := mapgenRandomRange
	resolveEntry := func(token uint32) *mapGenDecorEntry {
		return (*mapGenDecorEntry)(resolveMapgenPointer(uintptr(token)))
	}
	place := mapGenDecorPlacement{
		roll: roll,
		spawn: func(entry *mapGenDecorEntry) *server.Object {
			return spawnMapgenRoomMonster(room, mapgenDecorString(&entry.name[0]))
		},
		give: func(unit *server.Object, token uint32) {
			applyMapgenInventoryChoice(unsafe.Pointer(theme), unit, uintptr(token))
		},
		lookup: func(entry *mapGenDecorEntry) int32 {
			return mapgenFindAreaRecord(mapgenDecorString(&entry.name[0]))
		},
		tryObject: func(entry *mapGenDecorEntry, index int32) bool {
			return placeMapgenDecorArchiveObject(theme, room, entry, index)
		},
		clear: func() {
			mapGenClearTransientOccupiedRects521C10(mapgenRoomRectList(unsafe.Pointer(room)), mapGenResolveOccupiedRect, mapGenReleaseOccupiedRect)
		},
		find: func(scale float32, point *types.Pointf) bool {
			return mapgenFindRoomPoint(room, scale, point)
		},
		enchanted: func(entry *mapGenDecorEntry, set mapgenItemSet) *server.Object {
			return makeMapgenEnchantedItem(&entry.name[0], mapgenDecorAddress(set.head), legacyInt32(set.count))
		},
		book: func(entry *mapGenDecorEntry) *server.Object {
			return makeMapgenSpellbook(unsafe.Pointer(theme), (*byte)(unsafe.Pointer(&entry.name[0])))
		},
		move: func(unit *server.Object, point *types.Pointf) {
			moveMapgenObject(unit, (*mapgenWorldPoint)(unsafe.Pointer(point)))
		},
	}
	mapGenPopulateDecor522340(definition, func(token uint32) *mapGenDecorSet {
		return (*mapGenDecorSet)(resolveMapgenPointer(uintptr(token)))
	}, func(set *mapGenDecorSet) {
		mapGenPopulateDecorSet522370(set, roll, resolveEntry, func(entry *mapGenDecorEntry) {
			mapGenPopulateDecorEntry5224B0(entry, &roomView.cellDimensions, &themeView.itemSets, place)
		})
	})
}
