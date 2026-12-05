package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type magicDrawableHooks4CDD80 struct {
	typeID   func(string) int
	random   func(min, max int) int
	frame    func() uint32
	fps      func() uint32
	spawn    func(typ int, pos image.Point) *client.Drawable
	drawFunc unsafe.Pointer
	activate func(*client.Drawable)
	decay    func(*client.Drawable, int)
}

// updateMagicDrawable4CDD80 replaces the PE32 callback, which stored each
// BlueSpark returned by spriteLoadAdd in a 32-bit integer before using it.
func updateMagicDrawable4CDD80(magic *client.Drawable, hooks magicDrawableHooks4CDD80) int {
	effect := magic.UnionTrail()
	dx := uint32(magic.WorldPosition.X) - effect.AnchorX
	dy := uint32(magic.WorldPosition.Y) - effect.AnchorY
	if dx*dx+dy*dy > 200 {
		tailType := hooks.typeID("MagicTailLink")
		tail := hooks.spawn(tailType, image.Pt(
			int(int32(effect.AnchorX)),
			int(int32(effect.AnchorY)),
		))
		if tail != nil {
			tailEffect := tail.UnionTrail()
			tailEffect.AnchorX = uint32(magic.WorldPosition.X)
			tailEffect.AnchorY = uint32(magic.WorldPosition.Y)
			hooks.activate(tail)
			effect.AnchorX = uint32(magic.WorldPosition.X)
			effect.AnchorY = uint32(magic.WorldPosition.Y)
			hooks.decay(tail, int(hooks.fps()))
		}
	}

	prev := image.Pt(int(int32(magic.PreviousPositionX)), int(int32(magic.PreviousPositionY)))
	delta := magic.WorldPosition.Sub(prev)
	sparkType := hooks.typeID("BlueSpark")
	offset := image.Point{}
	for range 4 {
		pos := image.Pt(
			prev.X+offset.X/4+hooks.random(-8, 8),
			prev.Y+offset.Y/4+hooks.random(-8, 8),
		)
		spark := hooks.spawn(sparkType, pos)
		if spark != nil {
			spark.DrawFuncPtr = hooks.drawFunc
			spark.SetLightColor(128, 128, 255)
			sparkEffect := spark.UnionSpark()
			sparkEffect.PositionXFixed12 = uint32(magic.WorldPosition.X) << 12
			sparkEffect.PositionYFixed12 = uint32(magic.WorldPosition.Y) << 12
			spark.AngleOrIdleState = 0
			sparkEffect.Speed = 0
			sparkEffect.ExpireFrame = hooks.frame() + uint32(hooks.random(10, 20))
			sparkEffect.StartFrame = hooks.frame()
			spark.Elevation = magic.Elevation
			spark.SpriteZOffset = magic.SpriteZOffset
			spark.VerticalSpeed = 0
			hooks.activate(spark)
		}
		offset = offset.Add(delta)
	}
	return 1
}

func (c *Client) updateMagicDrawable4CDD80(magic *client.Drawable) int {
	return updateMagicDrawable4CDD80(magic, magicDrawableHooks4CDD80{
		typeID:   c.Things.IndByID,
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		fps:      c.srv.TickRate,
		spawn:    c.LoadAndLinkDrawable_45A360,
		drawFunc: legacy.Get_nox_thing_magic_sparkle_draw(),
		activate: c.Objs.LinkEvictableDrawable_45A110,
		decay:    c.Objs.ScheduleDrawableExpiry_49B950,
	})
}
