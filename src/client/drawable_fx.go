package client

import (
	"image"
	"math"
	"unsafe"
)

const (
	DrawableEffectSpriteTrail = 1 // GAME.EXE 00495F9D stores the sprite trail kind.
	DrawableEffectLineTrail   = 2 // GAME.EXE 0049607D stores the line trail kind.
)

type DrawableFX struct {
	Kind               uint32      // PE32 +0x00. GAME.EXE 00495BC5 selects the trail renderer.
	ReservedWord       uint32      // PE32 +0x04. Cleared at 00495FA3 and 00496086.
	TrailPoints        [6][2]int32 // PE32 +0x08. World coordinates with the newest sample first.
	TrailPointCount    uint8       // PE32 +0x38. Number of rendered samples, capped at five after recording the path.
	_                  [3]byte
	Owner              *Drawable   // PE32 +0x3C. Set by 00495FD0 when attaching to a drawable.
	NextOnDrawable     *DrawableFX // PE32 +0x40. Next effect on the same drawable, read by 00495BC7.
	PreviousOnDrawable *DrawableFX // PE32 +0x44. Predecessor on the drawable's list, read by 00495B8F.
	GlobalNext         *DrawableFX // PE32 +0x48. Next effect on the global list, read by 00495B58.
	GlobalPrev         *DrawableFX // PE32 +0x4C. Predecessor on the global list, read by 00495B65.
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
