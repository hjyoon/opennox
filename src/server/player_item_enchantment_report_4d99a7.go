package server

// PlayerItemEnchantmentReport4D99A7 restores the item-enchantment byte slice of 004D9900
// and the reliable two-byte sender at 004D8840. The update pointer stays
// entry-cached. The sender reloads Player and the low EquipmentEnchantFlags
// byte after every send attempt, including failures.
func (s *Server) PlayerItemEnchantmentReport4D99A7(unit *Object, update *PlayerUpdateData) {
	player := update.Player
	currentFlags := byte(unit.EquipmentEnchantFlags)
	if player.EquipmentEnchantCache == currentFlags {
		return
	}
	recipient := int(player.PlayerInd)
	s.NetReportItemEnchantment4D8840(recipient, unit)

	player = update.Player
	currentFlags = byte(unit.EquipmentEnchantFlags)
	player.EquipmentEnchantCache = currentFlags
}

func (s *Server) NetReportItemEnchantment4D8840(recipient int, unit *Object) int {
	packet := [2]byte{91, byte(unit.EquipmentEnchantFlags)}
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, packet[:], nil, 1)
}
