package server

import "github.com/opennox/libs/object"

// ScriptMakeFriendly516720 sets the migration bit before assigning an owner.
func (s *Server) ScriptMakeFriendly516720(host, unit *Object) {
	if unit == nil {
		return
	}
	unit.ObjSubClass |= object.SubClass(object.MonsterMigrate)
	if host != nil {
		s.ObjSetOwner(host, unit)
	}
}

// ScriptMakeEnemy516760 clears the migration bit before removing the owner.
func (s *Server) ScriptMakeEnemy516760(unit *Object) {
	if unit == nil {
		return
	}
	unit.ObjSubClass &^= object.SubClass(object.MonsterMigrate)
	s.ObjClearOwner(unit)
}

// ScriptObjectHasSubclassBit8_516790 reads the bit named MIGRATE in monster
// data from the raw subclass DWORD at PE32 object offset +0x0C. The read at
// GAME.EXE 005167A3 applies to any resolved object class.
func ScriptObjectHasSubclassBit8_516790(obj *Object) bool {
	return obj != nil && obj.ObjSubClass.AsMonster().Has(object.MonsterMigrate)
}

// ScriptObjectHasSubclassBit7_516850 reads the bit named MONITOR in monster
// data from the raw subclass DWORD at PE32 object offset +0x0C. The read at
// GAME.EXE 00516863 applies to any resolved object class.
func ScriptObjectHasSubclassBit7_516850(obj *Object) bool {
	return obj != nil && obj.ObjSubClass.AsMonster().Has(object.MonsterMonitor)
}

// The four PE32 type name pointers loaded at GAME.EXE 005168E8.
var scriptHalberdUpgradeTypeNames_5C3628 = [...]string{
	"OblivionHalberd",
	"OblivionHeart",
	"OblivionWierdling",
	"OblivionOrb",
}

const scriptOblivionWeaponMask_5168BB = object.WeaponStaffOblivionHalberd |
	object.WeaponStaffOblivionHeart |
	object.WeaponStaffOblivionWierdling |
	object.WeaponStaffOblivionOrb

// ScriptSetHalberdRuntime516890 supplies the engine operations used by the
// native-width port of GAME.EXE 00516890.
type ScriptSetHalberdRuntime516890 struct {
	DelayedDelete func(item *Object)
	Respawn       func(owner *Object, typeID string) *Object
	TryEquip      func(owner, item *Object)
}

// ScriptSetHalberd516890 replaces the host's current Oblivion weapon with the
// requested upgrade and preserves its equipped state. The Go guard accepts
// an active holder and the four levels in the original PE32 type table.
func ScriptSetHalberd516890(holder *Object, level int, runtime ScriptSetHalberdRuntime516890) {
	if holder == nil || level < 0 || level >= len(scriptHalberdUpgradeTypeNames_5C3628) {
		return
	}
	wasEquipped := false
	for item := holder.FirstItem(); item != nil; item = item.NextItem() {
		if !item.Class().Has(object.ClassWeapon) ||
			!item.WeaponClass().Has(scriptOblivionWeaponMask_5168BB) {
			continue
		}
		wasEquipped = item.Flags().Has(object.FlagEquipped)
		runtime.DelayedDelete(item)
		break
	}
	replacement := runtime.Respawn(holder, scriptHalberdUpgradeTypeNames_5C3628[level])
	if wasEquipped {
		runtime.TryEquip(holder, replacement)
	}
}
