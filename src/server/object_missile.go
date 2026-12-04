package server

// MissileUpdateData is the seven-DWORD PE32 record allocated for homing missiles.
// The cast at 00540160 writes the owner, target and spell. The original updates
// at 0053BB00 and 0053BDA0 preserve the reserved words.
type MissileUpdateData struct {
	Owner      *Object // PE32 +0x00. GAME.EXE 005403DE records the owner.
	Target     *Object // PE32 +0x04. GAME.EXE 005403D4 records the selected target.
	Reserved08 uint32  // PE32 +0x08.
	SpellID    int32   // PE32 +0x0C. GAME.EXE 005403DB records the casting spell.
	Reserved10 uint32  // PE32 +0x10.
	Reserved14 uint32  // PE32 +0x14.
	Reserved18 uint32  // PE32 +0x18.
}

func (obj *Object) UpdateDataMissile() *MissileUpdateData {
	return (*MissileUpdateData)(obj.UpdateData)
}
