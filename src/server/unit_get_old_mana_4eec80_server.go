package server

func unitCurrentManaNative_4EEC80(unit *Object) uint16 {
	return unitCurrentMana_4EEC80(unitGetOldManaHooks4EEC80[*Object, *PlayerUpdateData]{
		loadUnitArg: func() *Object {
			return unit
		},
		loadClass: func(unit *Object) uint32 {
			return uint32(unit.ObjClass)
		},
		loadUpdateData: func(unit *Object) *PlayerUpdateData {
			return (*PlayerUpdateData)(unit.UpdateData)
		},
		loadCurrent: func(update *PlayerUpdateData) uint16 {
			return update.ManaCur
		},
	})
}

// UnitCurrentMana_4EEC80 reads the player's current mana, or the original
// class-dependent value for other units, as a 16-bit word.
func UnitCurrentMana_4EEC80(unit *Object) uint16 {
	return unitCurrentManaNative_4EEC80(unit)
}

// Deprecated: Use UnitCurrentMana_4EEC80.
func UnitGetOldMana4EEC80(unit *Object) uint16 {
	return UnitCurrentMana_4EEC80(unit)
}
