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
	d.EffectDirectionWord = d.EffectDirectionWord&0xffff0000 | uint32(direction)
	d.PredictionVelocityXBits = math.Float32bits(cosine * 4)
	d.PredictionVelocityYBits = math.Float32bits(sine * 4)
	d.PredictionDampingBits = 0
	d.AnimationStartFrame = frame
	d.EffectReferenceX, d.EffectReferenceY = uint32(pos.X), uint32(pos.Y)
	d.SecondaryClientUpdateFuncPtr = update
}
