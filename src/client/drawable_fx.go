package client

import (
	"image"
	"math"
	"unsafe"
)

type DrawableFX struct {
	Kind               uint32      // PE32 offset 0. Selects the trail renderer.
	ReservedWord       uint32      // PE32 offset 4. Cleared by both original trail constructors.
	TrailPoints        [6][2]int32 // PE32 offset 8. Stored world coordinates.
	TrailPointCount    uint8       // PE32 offset 56.
	_                  [3]byte
	Owner              *Drawable   // PE32 offset 60.
	NextOnDrawable     *DrawableFX // PE32 offset 64.
	PreviousOnDrawable *DrawableFX // PE32 offset 68.
	GlobalNext         *DrawableFX // PE32 offset 72.
	GlobalPrev         *DrawableFX // PE32 offset 76.
}

func (fx *DrawableFX) C() unsafe.Pointer {
	return unsafe.Pointer(fx)
}

func (d *Drawable) SetTurnUndeadEffect(direction byte, pos image.Point, cosine, sine float32, frame uint32, update unsafe.Pointer) {
	d.Field_127 = d.Field_127&0xffff0000 | uint32(direction)
	d.Field_117 = math.Float32bits(cosine * 4)
	d.Field_118 = math.Float32bits(sine * 4)
	d.Field_119 = 0
	d.AnimationStartFrame = frame
	d.Field_81, d.Field_82 = uint32(pos.X), uint32(pos.Y)
	d.SecondaryClientUpdateFuncPtr = update
}
