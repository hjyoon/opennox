package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func mapgenSelectEnchantedItem(name *mapgenDecorChar, ref mapgenDecorAddress, count legacyInt32, roll func(int32, int32) int32) (*mapgenDecorChar, *mapgenItemSetEntry) {
	entry := (*mapgenItemSetEntry)(resolveMapgenPointer(uintptr(ref)))
	if mapgenDecorString(name) == "*" {
		if entry == nil || count <= 0 {
			return nil, nil
		}
		index := roll(0, int32(count)-1)
		for ; entry != nil && index > 0; index-- {
			entry = mapgenResolveItemSetEntry(entry.next_token)
		}
		if entry == nil {
			return nil, nil
		}
		return &entry.object_name[0], entry
	}
	for ; entry != nil; entry = mapgenResolveItemSetEntry(entry.next_token) {
		if compareLegacyStringBytes(unsafe.Pointer(&entry.lookup_name[0]), unsafe.Pointer(name), -1) == 0 {
			return &entry.object_name[0], entry
		}
	}
	return name, nil
}

type mapgenEnchantedItemRuntime5221A0 struct {
	roll         func(int32, int32) int32
	create       func(string) *server.Object
	findModifier func(string) *server.ModifierEff
	apply        func(*server.Object, *server.ModifierInitData)
}

func mapgenEnchantedItemAttrs(entry *mapgenItemSetEntry, chances *[4]int32, rt mapgenEnchantedItemRuntime5221A0) server.ModifierInitData {
	var attrs server.ModifierInitData
	for index := range entry.modifier_counts {
		if entry.modifier_counts[index] == 0 {
			continue
		}
		roll := rt.roll(1, 100)
		if roll > chances[index] || entry.modifier_tokens[index] == 0 {
			continue
		}
		// GAME.EXE 0052228C reads the count after the chance roll and
		// 00522297 reads the list after the selection roll.
		selected := rt.roll(0, int32(entry.modifier_counts[index]-1))
		list := resolveMapgenPointer(uintptr(entry.modifier_tokens[index]))
		if list == nil {
			continue
		}
		modifier := (*byte)(unsafe.Add(list, int(selected)*len(mapgenItemModifierName{})))
		if name := alloc.GoString(modifier); !equalMapgenResourceNames_407B00("none", name) {
			attrs.Modifiers[index] = rt.findModifier(name)
		}
	}
	if attrs.Modifiers[2] == nil {
		attrs.Modifiers[3] = nil
	}
	return attrs
}

func mapGenMakeEnchantedItem5221A0(name *mapgenDecorChar, ref mapgenDecorAddress, count legacyInt32, chances *[4]int32, rt mapgenEnchantedItemRuntime5221A0) *server.Object {
	typeName, entry := mapgenSelectEnchantedItem(name, ref, count, rt.roll)
	if typeName == nil {
		return nil
	}
	object := rt.create(mapgenDecorString(typeName))
	if object != nil && entry != nil {
		attrs := mapgenEnchantedItemAttrs(entry, chances, rt)
		rt.apply(object, &attrs)
	}
	return object
}

func makeMapgenEnchantedItem(name *mapgenDecorChar, ref mapgenDecorAddress, count legacyInt32) *server.Object {
	if name == nil {
		return nil
	}
	const modifierChanceOffset_5C52E0 = 0x5C52E0 - 0x587000
	chances := (*[4]int32)(memmap.PtrOff(0x587000, modifierChanceOffset_5C52E0))
	return mapGenMakeEnchantedItem5221A0(name, ref, count, chances, mapgenEnchantedItemRuntime5221A0{
		roll: mapgenRandomRange_526AC0,
		create: func(name string) *server.Object {
			return GetServer().S().NewObjectByTypeID(name)
		},
		findModifier: func(name string) *server.ModifierEff {
			modifiers := &GetServer().S().Modif
			id := int32(modifiers.ModifierEffectIndexByName_413290(name))
			return modifiers.ModifierEffectByIndex_413330(int(id))
		},
		apply: func(object *server.Object, attrs *server.ModifierInitData) {
			setObjectModifierAttrs4E4990(object, attrs)
		},
	})
}
