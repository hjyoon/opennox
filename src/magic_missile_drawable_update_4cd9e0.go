package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

type magicMissileDrawableHooks4CD9E0 struct {
	sparkCount func() int32
	typeID     func(string) int
	random     func(min, max int) int
	frame      func() uint32
	fps        func() uint32
	spawn      func(typ int, pos image.Point) *client.Drawable
	activate   func(*client.Drawable)
	decay      func(*client.Drawable, int)
}

// updateMagicMissileDrawable4CD9E0 replaces the PE32 callback, which stored
// both spriteLoadAdd results in 32-bit integers before dereferencing them.
func updateMagicMissileDrawable4CD9E0(missile *client.Drawable, hooks magicMissileDrawableHooks4CD9E0) int {
	sparkType := hooks.typeID("Spark")
	_ = hooks.typeID("Puff")
	tailType := hooks.typeID("MagicMissileTailLink")

	prev := image.Pt(int(int32(missile.PreviousPositionX)), int(int32(missile.PreviousPositionY)))
	dx := int(int32(uint32(missile.WorldPosition.X) - missile.PreviousPositionX))
	dy := int(int32(uint32(missile.WorldPosition.Y) - missile.PreviousPositionY))
	count := hooks.sparkCount()
	if uint32(count) != 0 {
		for i := int32(0); ; {
			pos := image.Pt(
				prev.X+dx*hooks.random(0, 100)/100,
				prev.Y+dy*hooks.random(0, 100)/100,
			)
			spark := hooks.spawn(sparkType, pos)
			if spark != nil {
				effect := spark.UnionSpark()
				effect.PositionXFixed12 = uint32(pos.X) << 12
				effect.PositionYFixed12 = uint32(pos.Y) << 12
				spark.AngleOrIdleState = byte(hooks.random(0, 255))
				effect.Speed = 0
				effect.ExpireFrame = hooks.frame() + uint32(hooks.random(3, 10))
				effect.StartFrame = hooks.frame()
				spark.Elevation = 20
				spark.VerticalSpeed = int8(hooks.random(0, 6))
				hooks.activate(spark)
			}
			i++
			if i >= count {
				break
			}
		}
	}

	effect := missile.UnionTrail()
	tailDX := uint32(missile.WorldPosition.X) - effect.AnchorX
	tailDY := uint32(missile.WorldPosition.Y) - effect.AnchorY
	if tailDX*tailDX+tailDY*tailDY <= 200 {
		return 1
	}
	tail := hooks.spawn(tailType, image.Pt(
		int(int32(effect.AnchorX)),
		int(int32(effect.AnchorY)),
	))
	if tail == nil {
		return 1
	}
	tailEffect := tail.UnionTrail()
	tailEffect.AnchorX = uint32(missile.WorldPosition.X)
	tailEffect.AnchorY = uint32(missile.WorldPosition.Y)
	hooks.activate(tail)
	effect.AnchorX = uint32(missile.WorldPosition.X)
	effect.AnchorY = uint32(missile.WorldPosition.Y)
	hooks.decay(tail, int(hooks.fps()/3))
	return 1
}

func (c *Client) updateMagicMissileDrawable4CD9E0(missile *client.Drawable) int {
	return updateMagicMissileDrawable4CD9E0(missile, magicMissileDrawableHooks4CD9E0{
		sparkCount: func() int32 {
			return memmap.Int32(0x587000, 190108)
		},
		typeID:   c.Things.IndByID,
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		fps:      c.srv.TickRate,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
		decay:    c.Objs.ScheduleDrawableExpiry_49B950,
	})
}
