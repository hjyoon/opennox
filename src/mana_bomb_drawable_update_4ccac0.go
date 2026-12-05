package opennox

import (
	"image"
	"math"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type manaBombDrawableHooks4CCAC0 struct {
	radius   func() int
	typeID   func(string) int
	random   func(int, int) int
	frame    func() uint32
	spawn    func(int, image.Point) *client.Drawable
	activate func(*client.Drawable)
}

func (c *Client) manaBombDrawableHooks4CCAC0() manaBombDrawableHooks4CCAC0 {
	return manaBombDrawableHooks4CCAC0{
		radius: func() int {
			value := c.srv.Balance.Float("ManaBombOutRadius")
			// Original 004CCAD4 -> 00419A70 converts to a signed DWORD.
			// Invalid values retain integer-indefinite before any radius arithmetic.
			if math.IsNaN(value) || value >= 2147483648 || value < -2147483648 {
				return math.MinInt32
			}
			return int(value)
		},
		typeID:   c.Things.IndByID,
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	}
}

// updateManaBombCharge4CCAC0 replaces the PE32 client update, which stored
// every spawned drawable pointer in an int before initializing its effect.
func updateManaBombCharge4CCAC0(dr *client.Drawable, hooks manaBombDrawableHooks4CCAC0) int {
	rad := int32(hooks.radius())
	radQuarter := uint32(rad) >> 2
	radSixteenth := uint16(uint32(rad) >> 4)
	sparkType := hooks.typeID("VioletSpark")
	for range 20 {
		distance := int32(radQuarter + uint32(int32(hooks.random(0, int(rad)))))
		if distance > rad {
			distance = rad
		}
		angle := uint8(hooks.random(0, 255))
		dir := sincosTable16[angle]
		pos := image.Pt(
			int(int32(dr.WorldPosition.X)+distance*int32(dir.X)/16),
			int(int32(dr.WorldPosition.Y)+distance*int32(dir.Y)/16),
		)
		spark := hooks.spawn(sparkType, pos)
		if spark == nil {
			continue
		}
		effect := spark.UnionSpark()
		effect.PositionXFixed12 = uint32(spark.WorldPosition.X) << 12
		effect.PositionYFixed12 = uint32(spark.WorldPosition.Y) << 12
		spark.AngleOrIdleState = 0
		effect.Speed = 0
		lifetime := hooks.random(10, 30)
		effect.ExpireFrame = hooks.frame() + uint32(lifetime)
		effect.StartFrame = hooks.frame()
		spark.Elevation = 0
		spark.VerticalSpeed = int8(hooks.random(2, 8))
		hooks.activate(spark)
	}

	frame := hooks.frame()
	if frame&1 != 0 && frame-dr.LastActivationFrame < 10 {
		orbType := hooks.typeID("ManaBombOrb")
		start := image.Pt(int(uint16(dr.WorldPosition.X)), int(uint16(dr.WorldPosition.Y)))
		for angle := int(frame % 51); angle < 256; angle += 51 {
			dir := sincosTable16[angle]
			end := image.Pt(
				int(uint16(start.X)+uint16(int32(radSixteenth)*int32(dir.X))),
				int(uint16(start.Y)+uint16(int32(radSixteenth)*int32(dir.Y))),
			)
			spawnManaBombOrb4CA720(orbType, start, end, byte(angle), false, hooks)
			spawnManaBombOrb4CA720(orbType, start, end, byte(angle), true, hooks)
		}
	}
	return 1
}

// spawnManaBombOrb4CA720 mirrors sub_499520 without narrowing a drawable to
// a 32-bit integer. The first two effect words pack PE32's four int16 points.
func spawnManaBombOrb4CA720(typ int, start, end image.Point, angle byte, reverse bool, hooks manaBombDrawableHooks4CCAC0) {
	startX, startY := uint16(start.X), uint16(start.Y)
	endX, endY := uint16(end.X), uint16(end.Y)
	orb := hooks.spawn(typ, image.Pt(int(endX), int(endY)))
	if orb == nil {
		return
	}
	dx, dy := int32(endX)-int32(startX), int32(endY)-int32(startY)
	square := int32(uint32(dx)*uint32(dx) + uint32(dy)*uint32(dy))
	length := uint16(colorLightTruncate4CE960(aiDependencySqrtChop53_546B63(float64(square))))
	effect := orb.UnionManaBombOrb()
	effect.CenterXY = uint32(uint16(startX)) | uint32(uint16(startY))<<16
	effect.SpawnXY = uint32(uint16(endX)) | uint32(uint16(endY))<<16
	effect.OrbitParameters = uint32(length) | uint32(angle)<<16
	if reverse {
		effect.OrbitParameters |= 1 << 24
	}
	effect.RadiusAndFade = effect.RadiusAndFade&0xff000000 | uint32(byte(hooks.random(3, 10)))
	orb.ClientUpdateFuncPtr = legacy.Get_sub_4CA720()
	orb.EffectDirectionWord = orb.EffectDirectionWord&0xffff0000 | uint32(angle)
	hooks.activate(orb)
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
