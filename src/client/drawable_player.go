package client

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

type PlayerEquipAnimation struct {
	Size   uint32                    // PE32 +0x00. 0044B961 writes 40.
	Frames [9]*noxrender.ImageHandle // PE32 +0x04. Direction arrays owned by this equipment record.
}

type PlayerAnimation struct {
	Base   AnimationVector                               // PE32 +0x00. 0044B77F reads the timing header.
	Naked  *PlayerEquipAnimation                         // PE32 +0x30. Base outfit loaded at 0044B815.
	Armor  [server.PlayerArmorCnt]*PlayerEquipAnimation  // PE32 +0x34. Armor layers loaded at 0044B833.
	Weapon [server.PlayerWeaponCnt]*PlayerEquipAnimation // PE32 +0x9C. Weapon layers loaded at 0044B86F.
}

func (a *PlayerAnimation) FramesSlice(ptr *noxrender.ImageHandle) []noxrender.ImageHandle {
	return unsafe.Slice(ptr, a.Base.FrameCount)
}

type PlayerDrawData struct {
	Size uint32                                // PE32 +0x00. 0044B71E writes 0x38BC.
	Anim [server.PlayerAnimCnt]PlayerAnimation // PE32 +0x04. 55 animation states with a 0x108-byte stride.
}
