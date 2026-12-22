//go:build !server

package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	// Direct drawable callbacks must share the world dispatcher's native
	// animation data, child pointer, image rendering and expiry cleanup.
	legacy.Nox_thing_summon_effect_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawSummonEffect4B7D00(dr, vp)
	}
}

type summonEffectDrawHooks4B7D00 struct {
	frame       func() uint32
	sparkType   func() uint32
	animate     func(*client.Drawable) int
	enableAlpha func(bool)
	setAlpha    func(byte)
	drawChild   func(*client.Drawable) int
	pointSpark  func(uint32, image.Point)
	trig        func(int) image.Point
	deleteChild func(*client.Drawable)
	deleteSelf  func(*client.Drawable)
}

func drawSummonEffect4B7D00(dr *client.Drawable, hooks summonEffectDrawHooks4B7D00) int {
	if dr == nil {
		return 0
	}
	originalPos, originalFrame := dr.WorldPosition, dr.AnimationFrame
	anim := (*summonAnimateDrawData4B7D00)(dr.DrawData)
	sparkType := hooks.sparkType()
	data := dr.UnionSummon()
	elapsed := hooks.frame() - dr.AnimationStartFrame
	lifetime := uint32(data.Lifetime)
	if elapsed >= lifetime {
		if data.Child != nil {
			hooks.deleteChild(data.Child)
			data.Child = nil
		}
		hooks.deleteSelf(dr)
		return 0
	}
	if elapsed >= lifetime-1 {
		hooks.pointSpark(sparkType, dr.WorldPosition)
	}

	_ = hooks.animate(dr)
	if anim != nil && anim.frameCount != 0 {
		phase := uint32(0)
		for i := 0; i < 26; i++ {
			if phase >= uint32(anim.frameCount) {
				phase = 0
			}
			frame := (dr.NetCode32 + hooks.frame() + phase) / (uint32(anim.frameDelay) + 1)
			dr.AnimationFrame = frame % uint32(anim.frameCount)
			anim.animationKind = 5
			off := hooks.trig(i)
			dr.WorldPosition = image.Pt(
				int(int32(originalPos.X)+2*int32(off.X)),
				int(int32(originalPos.Y)+2*int32(off.Y)),
			)
			if dr.WorldPosition.X >= 0 && dr.WorldPosition.X < 5888 && dr.WorldPosition.Y >= 0 && dr.WorldPosition.Y < 5888 {
				_ = hooks.animate(dr)
			}
			phase++
		}
		dr.WorldPosition = originalPos
		dr.AnimationFrame = originalFrame
		anim.animationKind = 2
	}

	if data.Child != nil {
		hooks.enableAlpha(true)
		// At 004B7E6C the x87 calculation reloads the frame and both
		// animation inputs, then truncates after the division and scale.
		delta := float64(hooks.frame()) - float64(dr.AnimationStartFrame)
		ratio := legacycrt.Div53TowardZero(delta, float64(data.Lifetime))
		alpha := byte(legacycrt.TruncateSignedQWORDLow(legacycrt.Mul53TowardZero(ratio, 255)))
		hooks.setAlpha(alpha)
		_ = hooks.drawChild(data.Child)
		hooks.enableAlpha(false)
	}
	return 1
}

func (c *Client) drawSummonEffect4B7D00(dr *client.Drawable, vp *noxrender.Viewport) int {
	return drawSummonEffect4B7D00(dr, summonEffectDrawHooks4B7D00{
		frame: c.srv.Frame,
		sparkType: func() uint32 {
			return legacy.ResolveSummonBlueSparkType_715160(func(name string) uint32 {
				return uint32(c.Things.IndByID(name))
			})
		},
		animate: func(got *client.Drawable) int {
			return legacy.Nox_thing_animate_draw(vp, got)
		},
		enableAlpha: func(enabled bool) {
			c.r.Data().SetAlphaEnabled(enabled)
		},
		setAlpha: func(alpha byte) {
			c.r.Data().SetAlpha(alpha)
		},
		drawChild: func(child *client.Drawable) int {
			return c.callDrawableDraw4B6B80(child, vp)
		},
		pointSpark: c.spawnSummonBlueSparks_4B7D93,
		trig: func(i int) image.Point {
			off := uintptr(192092 + 80*i)
			return image.Pt(
				int(memmap.Int32(0x587000, off-4)),
				int(memmap.Int32(0x587000, off)),
			)
		},
		deleteChild: func(child *client.Drawable) {
			c.FreeDrawable_45A4B0(child)
		},
		deleteSelf: c.DeleteDrawable_45A4E0,
	})
}

func (c *Client) spawnSummonBlueSparks_4B7D93(typ uint32, pos image.Point) {
	spawnPointSparkFXNative48EA70(bluePointSparkFXSpec_492648, int(int32(typ)), pos, c.pointSparkFXHooksNative48EA70())
}

func (c *Client) callSummonEffectDraw4B7D00(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	if dr == nil || dr.DrawFuncPtr != legacy.Get_nox_thing_summon_effect_draw() {
		return 0, false
	}
	return c.drawSummonEffect4B7D00(dr, vp), true
}
