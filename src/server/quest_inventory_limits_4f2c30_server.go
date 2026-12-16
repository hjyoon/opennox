package server

// QuestInventoryLimits4F2C30 binds GAME.EXE 004F2C30 to native Server and
// Object values. Object pointers remain native-width while cached PE32 type
// identifiers and inventory counts preserve their exact 32-bit semantics.
//
//go:noinline
func (s *Server) QuestInventoryLimits4F2C30(owner *Object) int32 {
	return questInventoryLimits4F2C30(owner, &s.questInventoryLimits, questInventoryLimitsHooks4F2C30[*Object]{
		objectTypeID: func(name string) uint32 {
			return uint32(s.Types.IndByID(name))
		},
		isNil: func(owner *Object) bool {
			return owner == nil
		},
		loadClass: func(owner *Object) uint32 {
			return uint32(owner.ObjClass)
		},
		countInventory: func(owner *Object, typeID int32) int32 {
			return owner.CountInventoryWithType(typeID)
		},
		loadBalance: s.Balance.Float32,
		floatToInt:  netFXTruncateSignedDWORD419A70,
	})
}
