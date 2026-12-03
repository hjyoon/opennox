package legacy

import "github.com/opennox/opennox/v1/server"

func unitCurrentManaCall_4EEC80(unit *server.Object) uint16 {
	return server.UnitCurrentMana_4EEC80(unit)
}

// UnitCurrentMana_4EEC80 reads the original current-mana word through Go.
func UnitCurrentMana_4EEC80(unit *server.Object) uint16 {
	return unitCurrentManaCall_4EEC80(unit)
}

// Deprecated: Use UnitCurrentMana_4EEC80.
func Nox_xxx_unitGetOldMana_4EEC80(unit *server.Object) uint16 {
	return UnitCurrentMana_4EEC80(unit)
}
