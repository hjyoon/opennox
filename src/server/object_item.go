package server

func (s *Server) EnableAllEquipmentTypes_4537F0() {
	s.EnableAllArmorTypes_4537F0()
	s.EnableAllWeaponTypes_4537F0()
}

func (s *Server) ReloadItems() {
	s.InitEquipmentTypeIndices_4131A0()
	s.InitializeArmorTypeTable_415AB0()
	s.InitializeWeaponTypeTable_4157C0()
}
