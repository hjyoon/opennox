package legacy

import (
	"image"
	"math"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
	"github.com/opennox/opennox/v1/server"
)

type game3EffectServices struct {
	frame       func() uint32
	typeID      func(string) uint32
	load        func(uint32, image.Point) *client.Drawable
	newChild    func(uint16) *client.Drawable
	deleteSelf  func(*client.Drawable)
	deleteChild func(*client.Drawable)
	update      func(*client.Drawable, image.Point)
	first       func() *client.Drawable
	byCode      func(uint32) *client.Drawable
	each        func(image.Rectangle, func(*client.Drawable))
	pointFX     func(uint32, image.Point)
	direction   func(byte) byte
	render      Render2
}

func game3EffectsRuntime() game3EffectServices {
	cl := GetClient()
	c := cl.Cli()
	return game3EffectServices{
		frame: func() uint32 { return GetServer().S().Frame() }, typeID: func(s string) uint32 { return uint32(c.Things.IndByID(s)) },
		load: func(id uint32, p image.Point) *client.Drawable {
			return cl.LoadAndLinkDrawable_45A360(int(id), p)
		}, newChild: func(id uint16) *client.Drawable { return cl.NewDrawableForThing_45A240(int(id)) },
		deleteSelf: cl.DeleteDrawable_45A4E0, deleteChild: func(d *client.Drawable) { cl.FreeDrawable_45A4B0(d) },
		update: func(d *client.Drawable, p image.Point) { c.SetDrawablePosition_49AA90(d, p.X, p.Y) }, first: c.Objs.FirstDrawable_45A060,
		byCode: c.Objs.ByNetCode32,
		each:   c.Objs.ForEachDrawableInRect_49AB00, pointFX: func(id uint32, p image.Point) {
			spawnPointSparks_499610(int32(id), 50, 1000, 30, int32(p.X), int32(p.Y))
		},
		direction: func(v byte) byte { return byte(server.DirectionOctant509EA0(int32(v))) }, render: cl.R2(),
	}
}

var game3EffectsFactory = game3EffectsRuntime

// ResolveSummonBlueSparkType_715160 serves both summon drawing and cancellation.
func ResolveSummonBlueSparkType_715160(lookup func(string) uint32) uint32 {
	if worldWordStorage.summonBlueSparkTypeIndex_715160 == 0 {
		worldWordStorage.summonBlueSparkTypeIndex_715160 = lookup("BlueSpark")
	}
	return worldWordStorage.summonBlueSparkTypeIndex_715160
}

// updateSparkBounce_4B69F0 applies the signed altitude and velocity update.
func updateSparkBounce_4B69F0(d *client.Drawable, frame func() uint32) int16 {
	v := d.VerticalSpeed
	d.Elevation += uint16(int16(v))
	z := int16(d.Elevation)
	result := z
	if z >= 0 {
		if frame()&1 != 0 {
			d.VerticalSpeed = v - 1
		}
	} else {
		d.Elevation = uint16(-z)
		result = int16(26209 * int32(v))
		d.VerticalSpeed = int8(-9 * int32(v) / 10)
		if d.VerticalSpeed < 2 {
			d.Elevation = 0
			d.VerticalSpeed = 0
		}
	}
	return result
}

func drawSparkLifetime_4B6880(viewport *noxrender.Viewport, drawable *client.Drawable, bright, dim uint32, services game3EffectServices) int32 {
	frame := services.frame()
	spark := drawable.UnionSpark()
	duration := int32(spark.ExpireFrame - spark.StartFrame)
	remaining := int32(spark.ExpireFrame - frame)
	if remaining == duration {
		remaining--
	}
	if remaining <= 0 || duration <= 0 {
		services.deleteSelf(drawable)
		return 0
	}
	screenX := int32(drawable.WorldPosition.X) - int32(viewport.World.Min.X) + int32(viewport.Screen.Min.X)
	screenY := int32(drawable.WorldPosition.Y) - int32(viewport.World.Min.Y) + int32(viewport.Screen.Min.Y) -
		int32(int16(drawable.SpriteZOffset)) - int32(int16(drawable.Elevation))
	if screenX-10 >= int32(viewport.Screen.Min.X) && screenY-10 >= int32(viewport.Screen.Min.Y) &&
		screenX+10 < int32(viewport.Screen.Max.X) && screenY+10 < int32(viewport.Screen.Max.Y) {
		position := image.Pt(int(screenX), int(screenY))
		radius := 4 * remaining / duration
		render := services.render
		render.DrawGlow_4B6720(position, noxcolor.RGBA5551(dim), int(2*radius+1), int(5*remaining/duration))
		render.Data().SetColor2Packed(bright)
		render.DrawPointPacked(position, int(radius), bright)
	}
	return 1
}

func drawMovingSpark(vp *noxrender.Viewport, d *client.Drawable, bright, dim uint32) int32 {
	return drawMovingSpark_4B6970(vp, d, bright, dim, game3EffectsFactory())
}

func drawMovingSpark_4B6970(viewport *noxrender.Viewport, drawable *client.Drawable, bright, dim uint32, services game3EffectServices) int32 {
	spark := drawable.UnionSpark()
	directionX, directionY := blobdata.Direction16_5B5E58(drawable.AngleOrIdleState)
	speed := int32(spark.Speed)
	spark.PositionXFixed12 += uint32(speed * directionX)
	spark.PositionYFixed12 += uint32(speed * directionY)
	// 004B69BB and 004B69C5 shift the signed 20.12 coordinates before relocation.
	worldX, worldY := int32(spark.PositionXFixed12)>>12, int32(spark.PositionYFixed12)>>12
	services.update(drawable, image.Pt(int(worldX), int(worldY)))
	updateSparkBounce_4B69F0(drawable, services.frame)
	return drawSparkLifetime_4B6880(viewport, drawable, bright, dim, services)
}

// GAME.EXE 004B6BA3 through 004B6BFB cache these seven orb drawable types.
const (
	drainManaOrbTypeOffset_715110 = uintptr(1313660)
	healOrbTypeOffset_715114      = uintptr(1313664)
	charmOrbTypeOffset_715118     = uintptr(1313668)
	whiteOrbTypeOffset_71511C     = uintptr(1313672)
	manaBombOrbTypeOffset_715120  = uintptr(1313676)
	whiteMoveOrbTypeOffset_715124 = uintptr(1313680)
	blueMoveOrbTypeOffset_715128  = uintptr(1313684)
)

func glowOrbPalette_4B6C00(drawable *client.Drawable, typeID func(string) uint32) (dim, bright uint32) {
	if memmap.Uint32(0x5D4594, drainManaOrbTypeOffset_715110) == 0 {
		for _, slot := range [...]struct {
			name   string
			offset uintptr
		}{
			{"DrainManaOrb", drainManaOrbTypeOffset_715110},
			{"HealOrb", healOrbTypeOffset_715114},
			{"CharmOrb", charmOrbTypeOffset_715118},
			{"WhiteOrb", whiteOrbTypeOffset_71511C},
			{"ManaBombOrb", manaBombOrbTypeOffset_715120},
			{"WhiteMoveOrb", whiteMoveOrbTypeOffset_715124},
			{"BlueMoveOrb", blueMoveOrbTypeOffset_715128},
		} {
			*memmap.PtrUint32(0x5D4594, slot.offset) = typeID(slot.name)
		}
	}
	switch drawable.TypeIDVal {
	case memmap.Uint32(0x5D4594, drainManaOrbTypeOffset_715110), memmap.Uint32(0x5D4594, blueMoveOrbTypeOffset_715128):
		return uint32(legacyWords.effectBlueColor_715094), uint32(legacyWords.effectLightBlueColor_715098)
	case memmap.Uint32(0x5D4594, charmOrbTypeOffset_715118):
		return memmap.Uint32(0x5D4594, effectGreenColorOffset_7150C0), memmap.Uint32(0x5D4594, effectPaleGreenColorOffset_7150C4)
	case memmap.Uint32(0x5D4594, whiteOrbTypeOffset_71511C), memmap.Uint32(0x5D4594, manaBombOrbTypeOffset_715120), memmap.Uint32(0x5D4594, whiteMoveOrbTypeOffset_715124):
		return memmap.Uint32(0x5D4594, effectGrayColorOffset_7150C8), memmap.Uint32(0x5D4594, effectWhiteColorOffset_7150CC)
	default:
		return memmap.Uint32(0x5D4594, effectOrangeColorOffset_71508C), uint32(legacyWords.effectYellowColor_715090)
	}
}

// DrawGlowOrb_4B6B80 serves both registered orb draw callbacks.
func DrawGlowOrb_4B6B80(viewport *noxrender.Viewport, drawable *client.Drawable, moving bool) int32 {
	return drawGlowOrb_4B6B80(viewport, drawable, moving, game3EffectsFactory())
}

func drawGlowOrb_4B6B80(viewport *noxrender.Viewport, drawable *client.Drawable, moving bool, services game3EffectServices) int32 {
	dim, bright := glowOrbPalette_4B6C00(drawable, services.typeID)
	orb := drawable.UnionGlowOrb()
	if moving {
		worldX, worldY := int32(drawable.WorldPosition.X), int32(drawable.WorldPosition.Y)
		deltaX := int32(uint16(orb.DestinationXY)) - worldX
		deltaY := int32(uint16(orb.DestinationXY>>16)) - worldY
		divisor := int32(approximateDistance32(deltaX, deltaY)) + 1 // 004B6CAA.
		if divisor <= 10 {
			services.deleteSelf(drawable)
			return 0
		}
		speed := int32(byte(orb.TravelSpeedWord >> 24))
		services.update(drawable, image.Pt(int(worldX+deltaX*speed/divisor), int(worldY+deltaY*speed/divisor)))
	}
	screenX := int32(drawable.WorldPosition.X) - int32(viewport.World.Min.X) + int32(viewport.Screen.Min.X)
	screenY := int32(drawable.WorldPosition.Y) - int32(viewport.World.Min.Y) + int32(viewport.Screen.Min.Y) - 22
	radius := int32(byte(orb.RadiusAndFade))
	if screenX-radius < int32(viewport.Screen.Min.X) || screenY-radius < int32(viewport.Screen.Min.Y) ||
		screenX+radius >= int32(viewport.Screen.Max.X) || screenY+radius >= int32(viewport.Screen.Max.Y) {
		return 1
	}
	position := image.Pt(int(screenX), int(screenY))
	render := services.render
	render.DrawGlow_4B6720(position, noxcolor.RGBA5551(dim), int(radius), 5)
	render.Data().SetColor2Packed(bright)
	render.DrawPointPacked(position, int(byte(orb.RadiusAndFade)>>1), bright)
	tailX := int32(drawable.PreviousPositionX) - int32(drawable.WorldPosition.X)
	tailY := int32(drawable.PreviousPositionY) - int32(drawable.WorldPosition.Y)
	render.Data().SetColor2Packed(bright)
	render.AddPoint(position)
	render.AddPointRel(image.Pt(int(tailX), int(tailY)))
	render.DrawLineFromPointsPacked(render.Data().Color2Packed())

	fade := orb.RadiusAndFade
	interval := byte(fade >> 8)
	if interval == 0 {
		return 1
	}
	countdown := byte(fade>>16) - 1
	if countdown != 0 {
		orb.RadiusAndFade = fade&^0xff0000 | uint32(countdown)<<16
		return 1
	}
	nextRadius := byte(fade) - 1
	orb.RadiusAndFade = fade&^0xff00ff | uint32(interval)<<16 | uint32(nextRadius)
	if nextRadius == 0 {
		services.deleteSelf(drawable)
		return 0
	}
	return 1
}

func approximateDistance32(dx, dy int32) uint32 {
	return blobdata.ApproxSqrt32(uint32(dx*dx + dy*dy))
}

// sparkMotionAt_49964C copies the world position into the spark's 12-bit
// fixed-point coordinates. GAME.EXE PE32 file offsets 0x09964C, 0x099742 and 0x099A8B.
func sparkMotionAt_49964C(spark *client.Drawable, worldPosition image.Point) *client.DrawableUnionSpark {
	motion := spark.UnionSpark()
	motion.PositionXFixed12, motion.PositionYFixed12 = uint32(worldPosition.X)<<12, uint32(worldPosition.Y)<<12
	return motion
}

func setSparkMotion_499610(spark *client.Drawable, speed, startFrame, expireFrame uint32, angle byte) {
	state := sparkMotionAt_49964C(spark, spark.Pos())
	spark.AngleOrIdleState = angle
	state.Speed, state.StartFrame, state.ExpireFrame = speed, startFrame, expireFrame
}

func drawFXRandom(min, max, _ int32) int32 {
	return commonRandomIntMinMax(min, max)
}

// sampleSparkMotion_499675 draws the angle, speed and lifetime from the
// cosmetic RNG before sampling the scene frame. GAME.EXE PE32 file offsets
// 0x099675, 0x099769 and 0x099AB1.
func sampleSparkMotion_499675(spark *client.Drawable, worldPosition image.Point, maxSpeed, minLifetime, maxLifetime int32) {
	motion := sparkMotionAt_49964C(spark, worldPosition)
	spark.AngleOrIdleState = byte(commonRandomIntMinMax(0, 255))
	motion.Speed = uint32(commonRandomIntMinMax(1, maxSpeed))
	lifetime := commonRandomIntMinMax(minLifetime, maxLifetime)
	motion.ExpireFrame = gameFrame() + uint32(lifetime)
	motion.StartFrame = gameFrame()
}

// spawnPointSparks_499610 emits a burst of sparks from the loaded sprite's
// position. GAME.EXE PE32 file offset 0x099610.
func spawnPointSparks_499610(typeID, count, maxSpeed, minLifetime, x, y int32) int32 {
	worldPosition := image.Pt(int(x), int(y))
	for ; count > 0; count-- {
		spark := GetClient().LoadAndLinkDrawable_45A360(int(typeID), worldPosition)
		if spark == nil {
			continue
		}
		sampleSparkMotion_499675(spark, spark.Pos(), maxSpeed, minLifetime, 64)
		spark.Elevation = 0
		spark.VerticalSpeed = int8(commonRandomIntMinMax(2, 10))
		GetClient().Cli().Objs.LinkEvictableDrawable_45A110(spark)
	}
	return count
}

// spawnEnergyBoltSparks_499710 emits two sparks at the supplied world point.
// GAME.EXE PE32 file offset 0x099710.
func spawnEnergyBoltSparks_499710(x, y int32, elevation int16, typeID int32) int32 {
	worldPosition := image.Pt(int(x), int(y))
	for range 2 {
		spark := GetClient().LoadAndLinkDrawable_45A360(int(typeID), worldPosition)
		if spark == nil {
			continue
		}
		sampleSparkMotion_499675(spark, worldPosition, 3000, 5, 20)
		spark.Elevation = uint16(int32(elevation) + commonRandomIntMinMax(0, 20))
		spark.VerticalSpeed = int8(commonRandomIntMinMax(0, 4))
		GetClient().Cli().Objs.LinkEvictableDrawable_45A110(spark)
	}
	return 0
}

// spawnLightningSparks_4999D0 samples integer positions along the bolt at
// random intervals. GAME.EXE PE32 file offset 0x0999D0.
func spawnLightningSparks_4999D0(typeID int32, start, end *rayPoint) int32 {
	deltaX, deltaY := end.x-start.x, end.y-start.y
	squaredLength := deltaX*deltaX + deltaY*deltaY
	if squaredLength <= 0 {
		return 0
	}
	length := int32(math.Sqrt(float64(squaredLength)))
	distanceAlongBolt := commonRandomIntMinMax(0, length)
	spacing := distanceAlongBolt
	for distanceAlongBolt <= length {
		worldPosition := image.Pt(
			int(start.x+deltaX*distanceAlongBolt/length),
			int(start.y+deltaY*distanceAlongBolt/length),
		)
		if spark := GetClient().LoadAndLinkDrawable_45A360(int(typeID), worldPosition); spark != nil {
			sampleSparkMotion_499675(spark, worldPosition, 3000, 5, 20)
			spark.Elevation = uint16(commonRandomIntMinMax(15, 30))
			spark.VerticalSpeed = int8(commonRandomIntMinMax(-4, 4))
			GetClient().Cli().Objs.LinkEvictableDrawable_45A110(spark)
		}
		spacing = commonRandomIntMinMax(8, 100)
		distanceAlongBolt += spacing
	}
	return spacing
}
