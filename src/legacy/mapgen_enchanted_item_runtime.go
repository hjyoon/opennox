package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func mapgenSelectEnchantedItem(name *mapgenDecorChar, ref mapgenDecorAddress, count legacyInt32) (*mapgenDecorChar, *mapgenItemSetEntry) {
	entry := (*mapgenItemSetEntry)(resolveMapgenPointer(uintptr(ref)))
	if mapgenDecorString(name) == "*" {
		if entry == nil || count <= 0 {
			return nil, nil
		}
		index := rollMapgenRange(0, count-1)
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

func mapgenEnchantedItemAttrs(entry *mapgenItemSetEntry) server.ModifierInitData {
	var attrs server.ModifierInitData
	for index, count := range entry.modifier_counts {
		if count == 0 {
			continue
		}
		roll := rollMapgenRange(1, 100)
		if uint32(roll) > memmap.Uint32(0x587000, uintptr(254688+4*index)) {
			continue
		}
		list := resolveMapgenPointer(uintptr(entry.modifier_tokens[index]))
		if list == nil {
			continue
		}
		selected := rollMapgenRange(0, legacyInt32(count-1))
		modifier := (*byte)(unsafe.Add(list, int(selected)*len(mapgenItemModifierName{})))
		if !equalMapgenResourceNames_407B00("none", alloc.GoString(modifier)) {
			modifiers := &GetServer().S().Modif
			id := int32(modifiers.ModifierEffectIndexByName_413290(alloc.GoString(modifier)))
			attrs.Modifiers[index] = modifiers.ModifierEffectByIndex_413330(int(id))
		}
	}
	if attrs.Modifiers[2] == nil {
		attrs.Modifiers[3] = nil
	}
	return attrs
}

func makeMapgenEnchantedItem(name *mapgenDecorChar, ref mapgenDecorAddress, count legacyInt32) *server.Object {
	if name == nil {
		return nil
	}
	typeName, entry := mapgenSelectEnchantedItem(name, ref, count)
	if typeName == nil {
		return nil
	}
	object := GetServer().S().NewObjectByTypeID(mapgenDecorString(typeName))
	if object != nil && entry != nil {
		attrs := mapgenEnchantedItemAttrs(entry)
		setObjectModifierAttrs4E4990(object, &attrs)
	}
	return object
}
