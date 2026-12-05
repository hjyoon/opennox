package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
)

type teleportWakeDrawableHooks4CD8D0 struct {
	typeID   func() int
	random   func(min, max int) int
	frame    func() uint32
	spawn    func(typ int, pos image.Point) *client.Drawable
	activate func(*client.Drawable)
}

// updateTeleportWakeDrawable4CD8D0 replaces the PE32 client update, whose
// int return from spriteLoadAdd truncates newly allocated drawable pointers.
func updateTeleportWakeDrawable4CD8D0(wake *client.Drawable, hooks teleportWakeDrawableHooks4CD8D0) int {
	pos := wake.WorldPosition.Add(image.Pt(hooks.random(-5, 5), hooks.random(-5, 5)))
	spark := hooks.spawn(hooks.typeID(), pos)
	if spark == nil {
		return 1
	}
	effect := spark.UnionSpark()
	effect.PositionXFixed12 = uint32(spark.WorldPosition.X) << 12
	effect.PositionYFixed12 = uint32(spark.WorldPosition.Y) << 12
	spark.AngleOrIdleState = byte(hooks.random(0, 255))
	effect.Speed = uint32(hooks.random(1, 100))
	effect.ExpireFrame = hooks.frame() + uint32(hooks.random(10, 32))
	effect.StartFrame = hooks.frame()
	spark.Elevation = 0
	spark.VerticalSpeed = int8(hooks.random(3, 8))
	hooks.activate(spark)
	return 1
}

func (c *Client) updateTeleportWakeDrawable4CD8D0(wake *client.Drawable) int {
	return updateTeleportWakeDrawable4CD8D0(wake, teleportWakeDrawableHooks4CD8D0{
		typeID: func() int {
			return resolvePointSpriteFXTypeNative48EA70(
				&c.fxPointSparkTypes[0], "BlueSpark", c.Things.IndByID,
			)
		},
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	})
}
