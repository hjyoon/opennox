package server

import "github.com/opennox/opennox/v1/legacy/common/alloc"

// SpellProjectileUpdateData holds the cast state initialized at GAME.EXE
// 004FDDA0 and consumed by update, collision, and expiry callbacks.
type SpellProjectileUpdateData struct {
	Owner          *Object // PE32 offset 0x00. Spell-acceptance owner.
	Target         *Object // PE32 offset 0x04. Current homing target.
	Source         *Object // PE32 offset 0x08. Source passed to spell acceptance.
	SpellID        uint32  // PE32 offset 0x0C.
	Level          uint32  // PE32 offset 0x10.
	ReservedWord20 uint32  // PE32 offset 0x14. Retained in the original record.
	ReservedWord24 uint32  // PE32 offset 0x18. Retained in the original record.
}

func (obj *Object) UpdateDataSpellProjectile() *SpellProjectileUpdateData {
	if alloc.IsDead(obj.UpdateData) {
		panic("object already deleted")
	}
	// TODO: verify this conversion by checking ObjectType
	return (*SpellProjectileUpdateData)(obj.UpdateData)
}
