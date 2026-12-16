package opennox

import (
	"math"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

const (
	meteorDrawableGravity_583068  = 1
	fistDrawableGravity_58350C    = 0.5
	fistDrawableMinRebound_583B50 = 2
	fistDrawableRebound_583B54    = float32(0.1) // GAME.EXE binary32 0x3DCCCCCD.
)

// updateMeteorDrawable4CCD00 advances the drawable and publishes its integer
// height and speed after integrating the elapsed frames.
func updateMeteorDrawable4CCD00(dr *client.Drawable, frame func() uint32) int {
	effect := dr.UnionVerticalMotion()
	currentFrame := frame()
	for updateFrame := effect.LastUpdateFrame; updateFrame < currentFrame; updateFrame++ {
		height := math.Float32frombits(effect.HeightBits)
		if height > 0 {
			velocity := float64(math.Float32frombits(effect.VerticalSpeedBits))
			height = legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(velocity, float64(height)))
			effect.HeightBits = math.Float32bits(height)
			velocity = legacycrt.Add53TowardZero(velocity, -meteorDrawableGravity_583068)
			effect.VerticalSpeedBits = math.Float32bits(legacycrt.Float32TowardZero(velocity))
		}
		// 004CCD5B clears the state for a nonpositive or unordered height.
		if !(height > 0) {
			effect.HeightBits, effect.VerticalSpeedBits = 0, 0
		}
		currentFrame = frame()
	}
	publishBallisticDrawableMotion(dr, effect, frame)
	return 1
}

func (c *Client) updateMeteorDrawable4CCD00(dr *client.Drawable) int {
	return updateMeteorDrawable4CCD00(dr, c.srv.Frame)
}

// updateFistDrawable4CCDB0 integrates the falling drawable and applies the
// rebound with the original x87 comparison and binary32 stores.
func updateFistDrawable4CCDB0(dr *client.Drawable, frame func() uint32) int {
	effect := dr.UnionVerticalMotion()
	currentFrame := frame()
	for updateFrame := effect.LastUpdateFrame; updateFrame < currentFrame; updateFrame++ {
		height := float64(math.Float32frombits(effect.HeightBits))
		velocity := float64(math.Float32frombits(effect.VerticalSpeedBits))
		nextHeight := legacycrt.Add53TowardZero(height, velocity)
		effect.HeightBits = math.Float32bits(legacycrt.Float32TowardZero(nextHeight))
		// 004CCDD8 compares the x87 value retained across the binary32 store.
		if nextHeight >= 0 {
			velocity = legacycrt.Add53TowardZero(velocity, -fistDrawableGravity_58350C)
			effect.VerticalSpeedBits = math.Float32bits(legacycrt.Float32TowardZero(velocity))
		} else {
			scale := float64(math.Float32frombits(effect.BounceScaleBits))
			// The product of two binary32 operands fits in the x87's 53 bits.
			scaledSpeed := -velocity * scale
			effect.HeightBits = 0
			rebound := legacycrt.Mul53TowardZero(scaledSpeed, float64(fistDrawableRebound_583B54))
			effect.VerticalSpeedBits = math.Float32bits(legacycrt.Float32TowardZero(rebound))
			// 004CCE05 tests the wide rebound and treats unordered as below the limit.
			if !(rebound >= fistDrawableMinRebound_583B50) {
				effect.VerticalSpeedBits = 0
			}
		}
		currentFrame = frame()
	}
	publishBallisticDrawableMotion(dr, effect, frame)
	return 1
}

func (c *Client) updateFistDrawable4CCDB0(dr *client.Drawable) int {
	return updateFistDrawable4CCDB0(dr, c.srv.Frame)
}

func publishBallisticDrawableMotion(dr *client.Drawable, effect *client.DrawableUnionVerticalMotion, frame func() uint32) {
	height := float64(math.Float32frombits(effect.HeightBits))
	dr.Elevation = uint16(server.X87TruncateSignedQwordLow_566DCC(height))
	velocity := float64(math.Float32frombits(effect.VerticalSpeedBits))
	dr.VerticalSpeed = int8(server.X87TruncateSignedQwordLow_566DCC(velocity))
	effect.LastUpdateFrame = frame()
}
