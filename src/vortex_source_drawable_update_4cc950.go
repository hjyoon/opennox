package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
)

type vortexSourceCache struct {
	glowColor_748294  uint32
	pointColor_748298 uint32
	orbType_74829C    int
}

type vortexSourceDrawableHooks4CC950 struct {
	typeID       func(string) int
	color        func(r, g, b int) uint32
	random       func(min, max int) int
	spawn        func(typ int, pos image.Point) *client.Drawable
	activate     func(*client.Drawable)
	sightDestroy func(*client.Drawable)
}

// updateVortexSourceDrawable4CC950 captures the cached type and colors
// before rolling the origin angle.
func updateVortexSourceDrawable4CC950(source *client.Drawable, cache *vortexSourceCache, hooks vortexSourceDrawableHooks4CC950) int {
	if cache.orbType_74829C == 0 {
		cache.orbType_74829C = hooks.typeID("WhiteVortexOrb")
		cache.glowColor_748294 = hooks.color(200, 200, 200)
		cache.pointColor_748298 = hooks.color(255, 255, 255)
	}
	orbType, glowColor, pointColor := cache.orbType_74829C, cache.glowColor_748294, cache.pointColor_748298
	angle := byte(hooks.random(0, 255))
	direction := sincosTable16[angle]
	center := source.Pos()
	position := image.Pt(
		int(int32(center.X)+int32(50*direction.X/16)),
		int(int32(center.Y)+int32(50*direction.Y/16)),
	)
	orb := hooks.spawn(orbType, position)
	if orb == nil {
		return 1
	}

	effect := orb.UnionVortex()
	effect.OrbitParameters = effect.OrbitParameters&^0xff | uint32(angle)
	source.Elevation = 0
	spin := byte(hooks.random(2, 3))
	effect.OrbitParameters = effect.OrbitParameters&^0xff00 | uint32(spin)<<8
	if hooks.random(0, 100) > 50 {
		spin = -byte(effect.OrbitParameters >> 8)
		effect.OrbitParameters = effect.OrbitParameters&^0xff00 | uint32(spin)<<8
	}
	effect.OrbitParameters = uint32(uint16(effect.OrbitParameters)) | 50<<16 | 1<<24
	center = source.Pos()
	effect.CenterX, effect.CenterY = uint32(center.X), uint32(center.Y)
	effect.GlowColor, effect.PointColor = glowColor, pointColor
	hooks.activate(orb)
	hooks.sightDestroy(orb)
	return 1
}

func (c *Client) updateVortexSourceDrawable4CC950(source *client.Drawable) int {
	return updateVortexSourceDrawable4CC950(source, &c.vortexSourceCache, vortexSourceDrawableHooks4CC950{
		typeID:       c.Things.IndByID,
		color:        nox_color_rgb_4344A0,
		random:       c.srv.Rand.Other.Int,
		spawn:        c.LoadAndLinkDrawable_45A360,
		activate:     c.Objs.LinkEvictableDrawable_45A110,
		sightDestroy: c.Objs.LinkOffscreenCleanupDrawable_49BAB0,
	})
}
