package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type sparkleTrailDrawableHooks4CDBF0 struct {
	typeID   func(string) int
	random   func(min, max int) int
	frame    func() uint32
	spawn    func(typ int, pos image.Point) *client.Drawable
	drawFunc unsafe.Pointer
	activate func(*client.Drawable)
}

// updateSparkleTrailDrawable4CDBF0 replaces the PE32 callback that stored the
// spriteLoadAdd result in an int before initializing each BlueSpark.
func updateSparkleTrailDrawable4CDBF0(trail *client.Drawable, hooks sparkleTrailDrawableHooks4CDBF0) int {
	prev := image.Pt(int(int32(trail.PreviousPositionX)), int(int32(trail.PreviousPositionY)))
	delta := trail.WorldPosition.Sub(prev)
	typ := hooks.typeID("BlueSpark")
	offset := image.Point{}
	for range 5 {
		pos := image.Pt(
			prev.X+offset.X/5+hooks.random(-3, 3),
			prev.Y+hooks.random(-3, 3)+offset.Y/5,
		)
		spark := hooks.spawn(typ, pos)
		if spark != nil {
			spark.DrawFuncPtr = hooks.drawFunc
			spark.SetLightColor(255, 200, 75)
			effect := spark.UnionSpark()
			effect.PositionXFixed12 = uint32(pos.X) << 12
			effect.PositionYFixed12 = uint32(pos.Y) << 12
			spark.AngleOrIdleState = 0
			effect.Speed = 0
			effect.ExpireFrame = hooks.frame() + uint32(hooks.random(2, 10))
			effect.StartFrame = hooks.frame()
			spark.Elevation = trail.Elevation
			spark.SpriteZOffset = trail.SpriteZOffset
			spark.VerticalSpeed = 0
			hooks.activate(spark)
		}
		offset = offset.Add(delta)
	}
	return 1
}

func (c *Client) updateSparkleTrailDrawable4CDBF0(trail *client.Drawable) int {
	return updateSparkleTrailDrawable4CDBF0(trail, sparkleTrailDrawableHooks4CDBF0{
		typeID:   c.Things.IndByID,
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		spawn:    c.LoadAndLinkDrawable_45A360,
		drawFunc: legacy.Get_nox_thing_pixie_dust_draw(),
		activate: c.Objs.LinkEvictableDrawable_45A110,
	})
}
