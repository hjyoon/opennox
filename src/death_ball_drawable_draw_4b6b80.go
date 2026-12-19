//go:build !server

package opennox

import (
	"image"
	"math"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	legacy.Nox_thing_glow_orb_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(legacy.DrawGlowOrb_4B6B80(vp, dr, false))
	}
	legacy.Nox_thing_glow_orb_move_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(legacy.DrawGlowOrb_4B6B80(vp, dr, true))
	}
}

func init() {
	// Registered C entries use the same palette selection, RNG, lifetime,
	// clipping and raster implementation as the existing native world route.
	legacy.DrawLifetimeSparkle = func(dr *client.Drawable, vp *noxrender.Viewport, bright, dim noxcolor.RGBA5551) int {
		return noxClient.drawSparkle4B6770(dr, vp, bright, dim)
	}
	legacy.Nox_thing_magic_sparkle_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		bright, dim, _ := sparkleDrawColors4B6770(legacy.Get_nox_thing_magic_sparkle_draw(), noxClient.srv.Rand.Other.Int)
		return noxClient.drawSparkle4B6770(dr, vp, bright, dim)
	}
	legacy.Nox_thing_pixie_dust_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		bright, dim, _ := sparkleDrawColors4B6770(legacy.Get_nox_thing_pixie_dust_draw(), noxClient.srv.Rand.Other.Int)
		return noxClient.drawSparkle4B6770(dr, vp, bright, dim)
	}
}

func init() {
	// The registered PixieDraw entry keeps the existing altitude, RNG,
	// tail geometry, clipping and raster implementation used by the world.
	legacy.Nox_thing_pixie_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawPixie4B6E80(dr, vp)
	}
}

func init() {
	// The registered BlueRainSparkDraw entry uses the existing movement,
	// bounce, replacement activation/deletion, RNG and raster world route.
	legacy.Nox_thing_blue_rain_spark_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawBlueRainSpark4B7060(dr, vp)
	}
}

var (
	charmOrbBright4B6B80    = noxcolor.RGB5551Color(150, 255, 150)
	charmOrbDim4B6B80       = noxcolor.RGB5551Color(0, 220, 0)
	healOrbBright4B6B80     = noxcolor.RGB5551Color(255, 255, 0)
	healOrbDim4B6B80        = noxcolor.RGB5551Color(255, 100, 0)
	deathBallSparkDim4B6880 = noxcolor.RGB5551Color(100, 255, 50)
	blueSparkBright4B6880   = noxcolor.RGB5551Color(0, 200, 255)
	blueSparkDim4B6880      = noxcolor.RGB5551Color(0, 0, 255)
	pixieSparkBright4B6770  = noxcolor.RGB5551Color(255, 255, 100)
	pixieSparkDim4B6770     = noxcolor.RGB5551Color(255, 200, 0)
	cyanSparkBright4B6880   = noxcolor.RGB5551Color(50, 255, 255)
	cyanSparkDim4B6880      = noxcolor.RGB5551Color(0, 200, 200)
	violetSparkBright4B6880 = noxcolor.RGB5551Color(255, 200, 255)
	violetSparkDim4B6880    = noxcolor.RGB5551Color(255, 0, 255)
	manaBombOrbBright4B6B80 = noxcolor.RGB5551Color(255, 255, 255)
	manaBombOrbDim4B6B80    = noxcolor.RGB5551Color(200, 200, 200)
)

// callDrawableDraw4B6B80 keeps migrated effects out of the PE32 C drawers.
// Other draw functions retain their existing dispatch.
func (c *Client) callDrawableDraw4B6B80(dr *client.Drawable, vp *noxrender.Viewport) int {
	if dr == nil {
		return 0
	}
	typ := c.Things.TypeByInd(int(dr.TypeIDVal))
	if restoreDrawableDrawFunc4B6B80(dr, typ, client.ThingDrawDefault) && dr.DrawFuncPtr == nil {
		// Update-only things such as VortexSource intentionally have no draw
		// callback. Treat the repaired no-op as handled so the caller can
		// finish its bookkeeping without entering C through a mismatched ABI.
		return 1
	}
	if dr.DrawFuncPtr == nil {
		return 1
	}
	if result, ok := c.callIndicatorDraw4B9790(dr, vp); ok {
		return result
	}
	if result, ok := c.callBubbleVortexDraw4B7540(dr, vp); ok {
		return result
	}
	if result, ok := c.callSimpleProjectileDraw4B9D70(dr, vp); ok {
		return result
	}
	if result, ok := c.callBoulderDraw4B9B50(dr, vp); ok {
		return result
	}
	if result, ok := c.callMonsterGeneratorDraw4BC750(dr, vp); ok {
		return result
	}
	if result, ok := c.callUndeadKillerDraw4B7A80(dr, vp); ok {
		return result
	}
	if result, ok := c.callSummonEffectDraw4B7D00(dr, vp); ok {
		return result
	}
	if result, ok := c.callSphericalShieldDraw4B8020(dr, vp); ok {
		return result
	}
	if result, ok := c.callArrowDraw4B7920(dr, vp); ok {
		return result
	}
	if result, ok := c.callArrowTailDraw4B6050(dr, vp); ok {
		return result
	}
	if result, ok := c.callMagicDrawableDraw4B98A0(dr, vp); ok {
		return result
	}
	if result, ok := c.callGlyphDraw4B9C70(dr, vp); ok {
		return result
	}
	if result, ok := c.callRainDrawableDraw4B7310(dr, vp); ok {
		return result
	}
	if dr.DrawFuncPtr == legacy.Get_nox_thing_death_ball_spark_draw() {
		return c.drawDeathBallSpark4B6970(dr, vp)
	}
	if dr.DrawFuncPtr == legacy.Get_nox_thing_blue_rain_spark_draw() {
		return c.drawBlueRainSpark4B7060(dr, vp)
	}
	if dr.DrawFuncPtr == legacy.Get_nox_thing_pixie_draw() {
		return c.drawPixie4B6E80(dr, vp)
	}
	if bright, dim, ok := sparkleDrawColors4B6770(dr.DrawFuncPtr, c.srv.Rand.Other.Int); ok {
		return c.drawSparkle4B6770(dr, vp, bright, dim)
	}
	if bright, dim, ok := sparkDrawColors4B6970(dr.DrawFuncPtr); ok {
		return c.drawSpark4B6970(dr, vp, bright, dim)
	}
	// Revalidate immediately before the indirect call so the generic fallback
	// never dispatches a pointer outside the registered DRAW callback set.
	if restoreDrawableDrawFunc4B6B80(dr, typ, client.ThingDrawDefault) && dr.DrawFuncPtr == nil {
		return 1
	}
	if dr.DrawFuncPtr == nil {
		return 1
	}
	return legacy.CallDrawFunc(dr, vp)
}

// restoreDrawableDrawFunc4B6B80 repairs the observed 64-bit corruption where
// a client-update callback is copied into the draw callback slot. The object
// type is the canonical source; an invalid/missing type falls back to the
// normal debug drawer. A canonical nil preserves intentionally invisible
// update-only things.
func restoreDrawableDrawFunc4B6B80(dr *client.Drawable, typ *client.ObjectType, fallback unsafe.Pointer) bool {
	if dr == nil || drawableDrawFuncSafe4B6B80(dr, fallback) {
		return false
	}
	if typ != nil {
		dr.DrawFuncPtr = typ.DrawFunc
	} else {
		dr.DrawFuncPtr = fallback
	}
	if !drawableDrawFuncSafe4B6B80(dr, fallback) {
		dr.DrawFuncPtr = fallback
	}
	if !drawableDrawFuncSafe4B6B80(dr, fallback) {
		dr.DrawFuncPtr = nil
	}
	return true
}

func drawableDrawFuncSafe4B6B80(dr *client.Drawable, fallback unsafe.Pointer) bool {
	if dr == nil || dr.DrawFuncPtr == nil {
		return true
	}
	if dr.ClientUpdateFuncPtr != nil && dr.DrawFuncPtr == dr.ClientUpdateFuncPtr {
		return false
	}
	if isDrawableUpdateCallback49BD70(dr.DrawFuncPtr) {
		return false
	}
	if dr.DrawFuncPtr == fallback {
		return true
	}
	return client.IsRegisteredDrawFunc(dr.DrawFuncPtr)
}

func sparkleDrawColors4B6770(fn unsafe.Pointer, random func(min, max int) int) (bright, dim noxcolor.RGBA5551, ok bool) {
	switch fn {
	case legacy.Get_nox_thing_magic_sparkle_draw():
		if random(0, 10) >= 5 {
			return manaBombOrbBright4B6B80, blueSparkBright4B6880, true
		}
		return blueSparkBright4B6880, blueSparkDim4B6880, true
	case legacy.Get_nox_thing_pixie_dust_draw():
		if random(0, 10) >= 5 {
			return manaBombOrbBright4B6B80, pixieSparkBright4B6770, true
		}
		return pixieSparkBright4B6770, pixieSparkDim4B6770, true
	default:
		return 0, 0, false
	}
}

func sparkleLifetime4B6770(dr *client.Drawable, frame uint32) (remaining, duration int32, alive bool) {
	effect := dr.UnionSpark()
	duration = int32(effect.ExpireFrame - effect.StartFrame)
	remaining = int32(effect.ExpireFrame - frame)
	if remaining == duration {
		remaining--
	}
	return remaining, duration, remaining > 0 && duration > 0
}

// MagicSparkleDraw and PixieDustDraw both use sub_4B6770. The original C
// routine derives the drawable fields through PE32 byte offsets, truncating
// native 64-bit pointers before its first position read.
func (c *Client) drawSparkle4B6770(dr *client.Drawable, vp *noxrender.Viewport, bright, dim noxcolor.RGBA5551) int {
	remaining, duration, alive := sparkleLifetime4B6770(dr, c.srv.Frame())
	if !alive {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	point := vp.ToScreenPos(dr.WorldPosition).Add(image.Pt(0, -int(int16(dr.SpriteZOffset))-int(int16(dr.Elevation))))
	if point.X-10 >= vp.Screen.Min.X && point.Y-10 >= vp.Screen.Min.Y &&
		point.X+10 < vp.Screen.Max.X && point.Y+10 < vp.Screen.Max.Y {
		radius := int(int64(remaining) * int64(c.srv.Rand.Other.Int(0, 4)) / int64(duration))
		if radius != 0 {
			c.r.DrawGlow_4B6720(point, dim, 2*radius+1, radius+1)
			c.r.Data().SetColor2(bright)
			c.r.DrawPoint(point, radius, bright)
		}
	}
	return 1
}

func advancePixieZ4B6E80(dr *client.Drawable, roll int) {
	z := int16(dr.Elevation)
	if roll < 50 {
		if z > 0 {
			z--
		}
	} else if z < 35 {
		z++
	}
	dr.Elevation = uint16(z)
}

func pixieDrawPoints4B6E80(dr *client.Drawable, vp *noxrender.Viewport) (point, tail image.Point) {
	z := int(int16(dr.Elevation))
	point = vp.ToScreenPos(dr.WorldPosition).Add(image.Pt(0, -int(int16(dr.SpriteZOffset))-z))
	previous := image.Pt(int(int32(dr.PreviousPositionX)), int(int32(dr.PreviousPositionY)))
	tail = vp.ToScreenPos(previous).Add(image.Pt(0, -z))
	dx, dy := point.X-tail.X, point.Y-tail.Y
	distanceSquared := int64(dx)*int64(dx) + int64(dy)*int64(dy)
	if distanceSquared > 400 {
		distance := int(math.Sqrt(float64(distanceSquared)))
		tail = image.Pt(point.X-20*dx/distance, point.Y-20*dy/distance)
	}
	return point, tail
}

// PixieDraw used an int copy of the drawable pointer before reading its
// position, altitude, and previous position. Keep those reads native-width.
func (c *Client) drawPixie4B6E80(dr *client.Drawable, vp *noxrender.Viewport) int {
	advancePixieZ4B6E80(dr, c.srv.Rand.Other.Int(0, 100))
	point, tail := pixieDrawPoints4B6E80(dr, vp)
	if point.X-10 >= vp.Screen.Min.X && point.Y-10 >= vp.Screen.Min.Y &&
		point.X+10 < vp.Screen.Max.X && point.Y+10 < vp.Screen.Max.Y {
		c.r.DrawGlow_4B6720(point, pixieSparkDim4B6770, 10, 4)
		c.r.Data().SetColor2(pixieSparkBright4B6770)
		c.r.DrawLine(point, tail, pixieSparkBright4B6770)
	}
	return 1
}

type blueRainSparkDrawHooks4B7060 struct {
	typeID   func(string) int
	spawn    func(int, image.Point) *client.Drawable
	random   func(int, int) int
	frame    func() uint32
	activate func(*client.Drawable)
	delete   func(*client.Drawable)
}

func finishBlueRainSparkDraw4B7060(source *client.Drawable, result int, hooks blueRainSparkDrawHooks4B7060) int {
	if result != 1 || byte(source.VerticalSpeed) < 5 {
		return result
	}
	typ := hooks.typeID("WhiteSpark")
	spark := hooks.spawn(typ, source.WorldPosition)
	if spark != nil {
		effect := spark.UnionSpark()
		effect.PositionXFixed12 = uint32(source.WorldPosition.X) << 12
		effect.PositionYFixed12 = uint32(source.WorldPosition.Y) << 12
		spark.AngleOrIdleState = byte(hooks.random(0, 255))
		effect.Speed = uint32(hooks.random(1, 1611))
		effect.ExpireFrame = hooks.frame() + uint32(hooks.random(10, 96))
		effect.StartFrame = hooks.frame()
		spark.Elevation = uint16(hooks.random(5, 15))
		spark.SpriteZOffset = 0
		spark.VerticalSpeed = int8(hooks.random(0, 8))
		hooks.activate(spark)
	}
	hooks.delete(source)
	return 0
}

// BlueRainSparkDraw first uses the regular spark renderer, then turns a fast
// falling spark into a WhiteSpark. Its C wrapper also truncated both drawable
// pointers while initializing the replacement.
func (c *Client) drawBlueRainSpark4B7060(dr *client.Drawable, vp *noxrender.Viewport) int {
	result := c.drawSpark4B6970(dr, vp, manaBombOrbBright4B6B80, blueSparkBright4B6880)
	return finishBlueRainSparkDraw4B7060(dr, result, blueRainSparkDrawHooks4B7060{
		typeID:   c.Things.IndByID,
		spawn:    c.LoadAndLinkDrawable_45A360,
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		activate: c.Objs.LinkEvictableDrawable_45A110,
		delete:   c.DeleteDrawable_45A4E0,
	})
}

func sparkDrawColors4B6970(fn unsafe.Pointer) (bright, dim noxcolor.RGBA5551, ok bool) {
	switch fn {
	case legacy.Get_nox_thing_red_spark_draw():
		return healOrbBright4B6B80, healOrbDim4B6B80, true
	case legacy.Get_nox_thing_blue_spark_draw():
		return blueSparkBright4B6880, blueSparkDim4B6880, true
	case legacy.Get_nox_thing_cyan_spark_draw():
		return cyanSparkBright4B6880, cyanSparkDim4B6880, true
	case legacy.Get_nox_thing_green_spark_draw():
		return charmOrbBright4B6B80, charmOrbDim4B6B80, true
	case legacy.Get_nox_thing_yellow_spark_draw():
		return healOrbBright4B6B80, healOrbBright4B6B80, true
	case legacy.Get_nox_thing_violet_spark_draw():
		return violetSparkBright4B6880, violetSparkDim4B6880, true
	case legacy.Get_nox_thing_white_spark_draw():
		return manaBombOrbBright4B6B80, blueSparkBright4B6880, true
	default:
		return 0, 0, false
	}
}

func advanceDeathBallSpark4B6970(dr *client.Drawable, frame uint32) (image.Point, int32, int32) {
	effect := dr.UnionSpark()
	direction := sincosTable16[dr.AngleOrIdleState]
	speed := int32(effect.Speed)
	effect.PositionXFixed12 += uint32(speed * int32(direction.X))
	effect.PositionYFixed12 += uint32(speed * int32(direction.Y))
	pos := image.Pt(int(int32(effect.PositionXFixed12)>>12), int(int32(effect.PositionYFixed12)>>12))
	velocity := dr.VerticalSpeed
	z := int16(dr.Elevation) + int16(velocity)
	if z >= 0 {
		dr.Elevation = uint16(z)
		if frame&1 != 0 {
			dr.VerticalSpeed = velocity - 1
		}
	} else {
		dr.Elevation = uint16(-z)
		dr.VerticalSpeed = int8(-9 * int(velocity) / 10)
		if dr.VerticalSpeed < 2 {
			dr.Elevation = 0
			dr.VerticalSpeed = 0
		}
	}
	duration := int32(effect.ExpireFrame - effect.StartFrame)
	remaining := int32(effect.ExpireFrame - frame)
	if remaining == duration {
		remaining--
	}
	return pos, remaining, duration
}

func (c *Client) drawDeathBallSpark4B6970(dr *client.Drawable, vp *noxrender.Viewport) int {
	return c.drawSpark4B6970(dr, vp, charmOrbBright4B6B80, deathBallSparkDim4B6880)
}

func (c *Client) drawSpark4B6970(dr *client.Drawable, vp *noxrender.Viewport, bright, dim noxcolor.RGBA5551) int {
	frame := c.srv.Frame()
	pos, remaining, duration := advanceDeathBallSpark4B6970(dr, frame)
	c.SetDrawablePosition_49AA90(dr, pos.X, pos.Y)
	if remaining <= 0 || duration <= 0 {
		c.DeleteDrawable_45A4E0(dr)
		return 0
	}
	point := vp.ToScreenPos(dr.WorldPosition).Add(image.Pt(0, -int(int16(dr.SpriteZOffset))-int(int16(dr.Elevation))))
	if point.X-10 >= vp.Screen.Min.X && point.Y-10 >= vp.Screen.Min.Y &&
		point.X+10 < vp.Screen.Max.X && point.Y+10 < vp.Screen.Max.Y {
		rad := int(4 * remaining / duration)
		c.r.DrawGlow_4B6720(point, dim, 2*rad+1, int(5*remaining/duration))
		c.r.Data().SetColor2(bright)
		c.r.DrawPoint(point, rad, bright)
	}
	return 1
}
