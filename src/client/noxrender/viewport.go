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

// ToScreenPos translates a world position with the signed DWORD wrap of GAME.EXE 004739E0.
func (vp *Viewport) ToScreenPos(worldPos image.Point) image.Point {
	screenPos := worldPos.Sub(vp.World.Min).Add(vp.Screen.Min)
	return image.Pt(int(int32(screenPos.X)), int(int32(screenPos.Y)))
}

// ToWorldPos translates a screen position with the same wrap as GAME.EXE 00473A10.
func (vp *Viewport) ToWorldPos(screenPos image.Point) image.Point {
	worldPos := screenPos.Sub(vp.Screen.Min).Add(vp.World.Min)
	return image.Pt(int(int32(worldPos.X)), int(int32(worldPos.Y)))
}
