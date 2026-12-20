package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

const npcEquipmentWeaponClasses = object.ClassWeapon | object.ClassWand

// npcNormalizeEquipped52BA70 gives priority to the first shield or
// incompatible weapon in inventory order. It keeps all items of that kind.
func npcNormalizeEquipped52BA70(obj *server.Object) {
	if obj == nil {
		return
	}
	var firstClass object.Class
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if !item.ObjFlags.Has(object.FlagEquipped) {
			continue
		}
		var conflictClass object.Class
		switch {
		case item.ObjClass.HasAny(npcEquipmentWeaponClasses) && uint32(item.ObjSubClass)&shieldConflictingWeaponMask != 0:
			conflictClass = object.ClassWeapon
		case item.ObjClass.Has(object.ClassArmor) && object.ArmorClass(item.ObjSubClass).Has(object.ArmorShield):
			conflictClass = object.ClassArmor
		default:
			continue
		}
		if firstClass == 0 {
			firstClass = conflictClass
		} else if firstClass != conflictClass {
			item.ObjFlags &^= object.FlagEquipped
		}
	}
}

// npcRestoreEquipped52ADE0 replays equip operations to restore clothing flags,
// armor value, engage effects and appearance. The next link is read after
// each equip call because an equip callback can update the inventory.
func npcRestoreEquipped52ADE0(obj *server.Object) {
	if obj == nil || obj.UpdateData == nil {
		return
	}
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if !item.ObjFlags.Has(object.FlagEquipped) {
			continue
		}
		class := item.ObjClass
		item.ObjFlags &^= object.FlagEquipped
		if class.HasAny(npcEquipmentWeaponClasses) {
			npcWeaponEquipNative53A2C0(obj, item)
		} else {
			npcArmorEquipNative53E520(obj, item)
		}
	}
}
