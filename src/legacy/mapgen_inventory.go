package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapGenChoiceSetup struct {
	weaponRef   uint32
	weaponCount int32
	armorRef    uint32
	armorCount  int32
}

type mapGenChoiceServices struct {
	roll      func(int32, int32) int32
	next      func(uint32) *mapGenChoiceRecord
	newObject func(*byte) *server.Object
	enchant   func(*byte, uint32, int32) *server.Object
	spellbook func(*byte) *server.Object
	attach    func(*server.Object, *server.Object)
}

func mapGenAttachInventory522300(holder, item *server.Object) *server.Object {
	item.InvPrevItem = nil
	item.InvNextItem = holder.InvFirstItem
	if head := holder.InvFirstItem; head != nil {
		head.InvPrevItem = item
	}
	holder.InvFirstItem = item
	item.InvHolder = holder
	return item
}

func mapGenApplyChoice521FE0(setup *mapGenChoiceSetup, holder *server.Object, choice *mapGenChoiceRecord, services mapGenChoiceServices) {
	if setup == nil || holder == nil || choice == nil {
		return
	}
	roll := services.roll(1, 100)
	for choice != nil {
		roll -= choice.weight
		if roll <= 0 {
			break
		}
		choice = services.next(choice.next)
	}
	if choice == nil {
		return
	}
	for i := int32(0); i < choice.count && i < int32(len(choice.items)); i++ {
		entry := &choice.items[i]
		name := &entry.name[0]
		var item *server.Object
		// Room placement directives have no inventory item.
		switch entry.kind {
		case 0:
			item = services.newObject(name)
		case 3:
			item = services.enchant(name, setup.weaponRef, setup.weaponCount)
		case 4:
			item = services.enchant(name, setup.armorRef, setup.armorCount)
		case 5:
			item = services.spellbook(name)
		}
		if item != nil {
			services.attach(holder, item)
		}
	}
}

func mapGenFindForeach521C60(ref uintptr, typeID uint32, lookup func(uintptr) *mapGenForeachRecord) *mapGenForeachRecord {
	for entry := lookup(ref); entry != nil; entry = lookup(uintptr(entry.next)) {
		if entry.typeID == typeID {
			return entry
		}
	}
	return nil
}

func mapGenApplyForeach521C60(
	first func() *server.Object,
	next func(*server.Object) *server.Object,
	lookup func(uintptr) *mapGenForeachRecord,
	apply func(*server.Object, uint32),
	foreachRef uintptr,
) {
	for object := first(); object != nil; object = next(object) {
		if entry := mapGenFindForeach521C60(foreachRef, uint32(object.TypeInd), lookup); entry != nil {
			apply(object, entry.choices)
		}
	}
}

func applyMapgenInventoryChoice(theme unsafe.Pointer, holder *server.Object, choices uintptr) {
	var setup *mapGenChoiceSetup
	if theme != nil {
		setup = (*mapGenChoiceSetup)(unsafe.Add(theme, 1100))
	}
	choice := mapgenResolveDecorChoice(mapgenDecorAddress(choices))
	mapGenApplyChoice521FE0(setup, holder, choice, mapGenChoiceServices{
		roll:      mapgenRandomRange,
		next:      func(next uint32) *mapGenChoiceRecord { return mapgenResolveDecorChoice(mapgenDecorAddress(next)) },
		newObject: func(name *byte) *server.Object { return GetServer().S().NewObjectByTypeID(alloc.GoString(name)) },
		enchant: func(name *byte, ref uint32, count int32) *server.Object {
			return makeMapgenEnchantedItem((*mapgenDecorChar)(unsafe.Pointer(name)), mapgenDecorAddress(ref), legacyInt32(count))
		},
		spellbook: func(name *byte) *server.Object { return makeMapgenSpellbook(theme, name) },
		attach:    func(holder, item *server.Object) { mapGenAttachInventory522300(holder, item) },
	})
}

func applyMapgenPrefabChoices(theme unsafe.Pointer, foreachRef uintptr) {
	mapGenApplyForeach521C60(firstMapgenStagedObject, nextMapgenStagedObject, mapGenForeachLookup,
		func(object *server.Object, choice uint32) {
			applyMapgenInventoryChoice(theme, object, uintptr(choice))
		}, foreachRef)
}
