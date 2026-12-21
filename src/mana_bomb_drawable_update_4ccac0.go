package opennox

import (
	"image"
	"math"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type manaBombProjectileTypes struct {
	orb_7482A0         int
	violetSpark_7482A4 int
}

type manaBombDrawableHooks4CCAC0 struct {
	projectileSparkRuntime
	radius func() int
}

func (c *Client) manaBombDrawableHooks4CCAC0() manaBombDrawableHooks4CCAC0 {
	return manaBombDrawableHooks4CCAC0{
		projectileSparkRuntime: c.projectileSparkRuntime(),
		radius: func() int {
			value := c.srv.Balance.Float("ManaBombOutRadius")
			// Original 004CCAD4 -> 00419A70 converts to a signed DWORD.
			// Invalid values retain integer-indefinite before any radius arithmetic.
			if math.IsNaN(value) || value >= 2147483648 || value < -2147483648 {
				return math.MinInt32
			}
			return int(value)
		},
	}
}

// The orb type guards both lookups, even on frames that only emit sparks.
func updateManaBombCharge4CCAC0(dr *client.Drawable, types *manaBombProjectileTypes, hooks manaBombDrawableHooks4CCAC0) int {
	rad := int32(hooks.radius())
	if types.orb_7482A0 == 0 {
		types.orb_7482A0 = hooks.typeID("ManaBombOrb")
		types.violetSpark_7482A4 = hooks.typeID("VioletSpark")
	}
	radQuarter := uint32(rad) >> 2
	radSixteenth := uint16(uint32(rad) >> 4)
	for range 20 {
		distance := int32(radQuarter + uint32(int32(hooks.random(0, int(rad)))))
		if distance > rad {
			distance = rad
		}
		angle := uint8(hooks.random(0, 255))
		dir := sincosTable16[angle]
		center := dr.Pos()
		pos := image.Pt(
			int(int32(center.X)+distance*int32(dir.X)/16),
			int(int32(center.Y)+distance*int32(dir.Y)/16),
		)
		spark := hooks.spawn(types.violetSpark_7482A4, pos)
		if spark == nil {
			continue
		}
		effect := spark.UnionSpark()
		effect.PositionXFixed12 = uint32(spark.WorldPosition.X) << 12
		effect.PositionYFixed12 = uint32(spark.WorldPosition.Y) << 12
		spark.AngleOrIdleState = 0
		effect.Speed = 0
		hooks.setProjectileSparkLifetime_4CDB0A(effect, 10, 30)
		spark.Elevation = 0
		spark.VerticalSpeed = int8(hooks.random(2, 8))
		hooks.activate(spark)
	}

	frame := hooks.frame()
	if frame&1 != 0 && frame-dr.LastActivationFrame < 10 {
		center := dr.Pos()
		route := [4]uint16{uint16(center.X), uint16(center.Y)}
		for angle := int(frame % 51); angle < 256; angle += 51 {
			dir := sincosTable16[angle]
			route[2] = route[0] + radSixteenth*uint16(dir.X)
			route[3] = route[1] + radSixteenth*uint16(dir.Y)
			spawnManaBombOrb_499520(types.orb_7482A0, &route, uint16(angle), 0, 0, hooks.projectileSparkRuntime)
			spawnManaBombOrb_499520(types.orb_7482A0, &route, uint16(angle), 1, 0, hooks.projectileSparkRuntime)
		}
	}
	return 1
}

func (c *Client) updateManaBombCharge4CCAC0(dr *client.Drawable) int {
	return updateManaBombCharge4CCAC0(dr, &c.projectileTrailTypes.manaBomb, c.manaBombDrawableHooks4CCAC0())
}

// spawnManaBombOrb_499520 uses the captured spawn point and reads the
// route's center after allocation. Only the orbit angle is narrowed to a byte.
func spawnManaBombOrb_499520(typ int, route *[4]uint16, direction uint16, reverse, fadeInterval byte, runtime projectileSparkRuntime) {
	endX, endY := route[2], route[3]
	orb := runtime.spawn(typ, image.Pt(int(endX), int(endY)))
	if orb == nil {
		return
	}
	startX, startY := route[0], route[1]
	dx, dy := int32(endX)-int32(startX), int32(endY)-int32(startY)
	square := dx*dx + dy*dy
	length := uint16(colorLightTruncate4CE960(aiDependencySqrtChop53_546B63(float64(square))))
	effect := orb.UnionManaBombOrb()
	effect.CenterXY = uint32(startX) | uint32(startY)<<16
	effect.SpawnXY = uint32(endX) | uint32(endY)<<16
	effect.OrbitParameters = uint32(length) | uint32(byte(direction))<<16 | uint32(reverse)<<24
	radius := byte(runtime.random(3, 10))
	effect.RadiusAndFade = effect.RadiusAndFade&0xff000000 | uint32(radius) | uint32(fadeInterval)<<8 | uint32(fadeInterval)<<16
	orb.ClientUpdateFuncPtr = legacy.ManaBombOrbUpdateCallback_4CA720()
	orb.EffectDirectionWord = orb.EffectDirectionWord&0xffff0000 | uint32(direction)
	runtime.activate(orb)
}

func manaBombOrbStep4CA720(dr *client.Drawable, frame uint32) (image.Point, bool) {
	effect := dr.UnionManaBombOrb()
	age := int32(frame - dr.AnimationStartFrame)
	startX, startY := int32(uint16(effect.CenterXY)), int32(uint16(effect.CenterXY>>16))
	// PE32 abs, multiplication, shifts and additions all retain DWORD wrap.
	dx, dy := int32(dr.WorldPosition.X)-startX, int32(dr.WorldPosition.Y)-startY
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if age >= 60 || dx < 10 && dy < 10 {
		return image.Point{}, true
	}
	distance := int32(int16(effect.OrbitParameters))
	remaining := distance - age*distance/60
	turn := (age << 8) / 120
	angle := int32(byte(effect.OrbitParameters >> 16))
	if byte(effect.OrbitParameters>>24) != 0 {
		angle += turn
	} else {
		angle -= turn
	}
	dir := sincosTable16[uint8(angle)]
	return image.Pt(
		int(startX+remaining*int32(dir.X)/16),
		int(startY+remaining*int32(dir.Y)/16),
	), false
}

func (c *Client) updateManaBombOrb4CA720(dr *client.Drawable) int {
	next, done := manaBombOrbStep4CA720(dr, c.srv.Frame())
	if done {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	c.SetDrawablePosition_49AA90(dr, next.X, next.Y)
	dr.PreviousPositionX, dr.PreviousPositionY = uint32(next.X), uint32(next.Y)
	return 1
}
