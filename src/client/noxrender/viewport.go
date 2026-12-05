package noxrender

import (
	"image"
	"unsafe"
)

type Viewport struct {
	Screen       image.Rectangle // PE32 offset 0x00.
	World        image.Rectangle // PE32 offset 0x10. Min holds the world origin and Max holds the camera center during gameplay.
	Size         image.Point     // PE32 offset 0x20.
	ReservedAt28 uint            // PE32 offset 0x28. 00435E06 clears the low byte at viewport setup.
	ReservedAt2C uint            // PE32 offset 0x2C. 00435E0C clears the DWORD at viewport setup.
	CameraShakeY int             // PE32 offset 0x30. Signed vertical offset.
}

func (vp *Viewport) C() unsafe.Pointer {
	return unsafe.Pointer(vp)
}

func (vp *Viewport) ToScreenPos(pos image.Point) image.Point { // sub_4739E0
	return pos.Sub(vp.World.Min).Add(vp.Screen.Min)
}

func (vp *Viewport) ToWorldPos(pos image.Point) image.Point {
	return pos.Sub(vp.Screen.Min).Add(vp.World.Min)
}
