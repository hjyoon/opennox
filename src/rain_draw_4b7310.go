//go:build !server

package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	// Registered C entries use the same native spawning, RNG, raster and
	// natural landing implementation as the existing world dispatch.
	legacy.Nox_thing_blue_rain_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return spawnBlueRain4B7810(dr, vp, noxflags.HasGame(noxflags.GameMapEditor), noxClient.rainSpawnHooks4B7310())
	}
	legacy.Nox_thing_levelup_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return spawnFallingRainOrbs4B7740(dr, vp, "RainOrbWhite", noxClient.rainSpawnHooks4B7310())
	}
	legacy.Nox_thing_oblivion_up_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return spawnFallingRainOrbs4B7740(dr, vp, "RainOrbBlue", noxClient.rainSpawnHooks4B7310())
	}
	legacy.Nox_thing_rain_orb_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawRainOrb4B7310(dr, vp)
	}
}

type rainDrawKind4B7310 uint8

const (
	rainDrawUnknown4B7310 rainDrawKind4B7310 = iota
	rainDrawBlueRain4B7810
	rainDrawLevelUp4B7700
	rainDrawOblivionUp4B77D0
	rainDrawOrb4B7310
)

func rainDrawKindFor4B7310(fn unsafe.Pointer) rainDrawKind4B7310 {
	switch fn {
	case legacy.Get_nox_thing_blue_rain_draw():
		return rainDrawBlueRain4B7810
	case legacy.Get_nox_thing_levelup_draw():
		return rainDrawLevelUp4B7700
	case legacy.Get_nox_thing_oblivion_up_draw():
		return rainDrawOblivionUp4B77D0
	case legacy.Get_nox_thing_rain_orb_draw():
		return rainDrawOrb4B7310
	default:
		return rainDrawUnknown4B7310
	}
}

type rainSpawnHooks4B7310 struct {
	typeID   func(string) int
	spawn    func(int, image.Point) *client.Drawable
	random   func(int, int) int
	frame    func() uint32
	activate func(*client.Drawable)
}

func spawnBlueRain4B7810(source *client.Drawable, vp *noxrender.Viewport, disabled bool, hooks rainSpawnHooks4B7310) int {
	if disabled {
		return 1
	}
	typeID := hooks.typeID("BlueRainSpark")
	for range 2 {
		pos := source.WorldPosition.Add(image.Pt(hooks.random(-10, 10), hooks.random(-10, 10)))
		spark := hooks.spawn(typeID, pos)
		if spark == nil {
			continue
		}
		effect := spark.UnionSpark()
		effect.PositionXFixed12 = uint32(pos.X) << 12
		effect.PositionYFixed12 = uint32(pos.Y) << 12
		spark.AngleOrIdleState = 0
		effect.Speed = 0
		effect.ExpireFrame = hooks.frame() + uint32(hooks.random(90, 120))
		effect.StartFrame = hooks.frame()
		spark.SpriteZOffset = 0
		spark.VerticalSpeed = -5
		spark.Elevation = uint16(pos.Y - vp.World.Min.Y)
		hooks.activate(spark)
	}
	return 1
}

func spawnFallingRainOrbs4B7740(source *client.Drawable, vp *noxrender.Viewport, typeName string, hooks rainSpawnHooks4B7310) int {
	typeID := hooks.typeID(typeName)
	for range 2 {
		pos := source.WorldPosition.Add(image.Pt(hooks.random(-15, 15), hooks.random(-15, 15)))
		z := uint16(pos.Y - vp.World.Min.Y)
		velocity := int8(-hooks.random(8, 12))
		orb := hooks.spawn(typeID, pos)
		if orb == nil {
			continue
		}
		orb.Elevation = z
		orb.SpriteZOffset = 0
		orb.VerticalSpeed = velocity
		effect := orb.UnionRainOrb()
		effect.LastHeightAndRadius = effect.LastHeightAndRadius&0xff000000 | uint32(z) | uint32(byte(hooks.random(3, 10)))<<16
		effect.OriginX = uint32(source.WorldPosition.X)
		effect.OriginY = uint32(source.WorldPosition.Y)
		hooks.activate(orb)
	}
	return 1
}

func advanceRainOrbFall4B7310(dr *client.Drawable) (z int16, radius byte, lineDelta int) {
	effect := dr.UnionRainOrb()
	z = int16(dr.Elevation)
	radius = byte(effect.LastHeightAndRadius >> 16)
	lineDelta = int(z - int16(uint16(effect.LastHeightAndRadius)))
	effect.LastHeightAndRadius = effect.LastHeightAndRadius&0xffff0000 | uint32(dr.Elevation)
	dr.Elevation = uint16(z + int16(dr.VerticalSpeed))
	return z, radius, lineDelta
}

type rainOrbMoveHooks4B7310 struct {
	typeID    func(string) int
	spawn     func(int, image.Point) *client.Drawable
	random    func(int, int) int
	activate  func(*client.Drawable)
	delete    func(*client.Drawable)
	direction func(types.Pointf) byte
	sinCos    func(byte) (float32, float32)
}

func rainOrbDestinationCoordinate4B7310(origin uint32, direction float32) uint16 {
	offset := float64(direction) * 150
	position := legacycrt.Add53TowardZero(float64(int32(origin)), offset)
	return uint16(legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(position)))
}

func finishRainOrb4B7310(source *client.Drawable, whiteRainOrbType int, hooks rainOrbMoveHooks4B7310) int {
	effect := source.UnionRainOrb()
	sourcePosition := source.WorldPosition
	deltaX := int32(sourcePosition.X) - int32(effect.OriginX)
	deltaY := int32(sourcePosition.Y) - int32(effect.OriginY)
	vector := types.Ptf(
		legacycrt.Float32TowardZero(float64(deltaX)),
		legacycrt.Float32TowardZero(float64(deltaY)),
	)
	direction := hooks.direction(vector)
	cosine, sine := hooks.sinCos(direction)
	destinationX := rainOrbDestinationCoordinate4B7310(effect.OriginX, cosine)
	destinationY := rainOrbDestinationCoordinate4B7310(effect.OriginY, sine)
	moveType := "BlueMoveOrb"
	if int(source.TypeIDVal) == whiteRainOrbType {
		moveType = "WhiteMoveOrb"
	}
	typeID := hooks.typeID(moveType)
	travelSpeed := byte(hooks.random(6, 8))
	move := hooks.spawn(typeID, image.Pt(int(uint16(sourcePosition.X)), int(uint16(sourcePosition.Y+20))))
	if move != nil {
		moveEffect := move.UnionGlowOrb()
		moveEffect.DestinationXY = uint32(destinationX) | uint32(destinationY)<<16
		moveEffect.TravelSpeedWord = moveEffect.TravelSpeedWord&0x00ffffff | uint32(travelSpeed)<<24
		moveEffect.RadiusAndFade = moveEffect.RadiusAndFade&0xff000000 |
			uint32(byte(hooks.random(3, 10))) | 1<<8 | 1<<16
		hooks.activate(move)
	}
	hooks.delete(source)
	return 0
}

func (c *Client) rainSpawnHooks4B7310() rainSpawnHooks4B7310 {
	return rainSpawnHooks4B7310{
		typeID:   c.Things.IndByID,
		spawn:    c.LoadAndLinkDrawable_45A360,
		random:   c.srv.Rand.Other.Int,
		frame:    c.srv.Frame,
		activate: c.Objs.LinkEvictableDrawable_45A110,
	}
}

func (c *Client) rainOrbMoveHooks4B7310() rainOrbMoveHooks4B7310 {
	return rainOrbMoveHooks4B7310{
		typeID:   c.Things.IndByID,
		spawn:    c.LoadAndLinkDrawable_45A360,
		random:   c.srv.Rand.Other.Int,
		activate: c.Objs.LinkEvictableDrawable_45A110,
		delete:   c.DeleteDrawable_45A4E0,
		direction: func(vector types.Pointf) byte {
			return byte(server.DirFromVec(vector))
		},
		sinCos: server.SinCosDir,
	}
}

func (c *Client) drawRainOrb4B7310(dr *client.Drawable, vp *noxrender.Viewport) int {
	whiteRainOrbType := c.Things.IndByID("RainOrbWhite")
	if int16(dr.Elevation) <= 0 {
		return finishRainOrb4B7310(dr, whiteRainOrbType, c.rainOrbMoveHooks4B7310())
	}
	z, radius, lineDelta := advanceRainOrbFall4B7310(dr)
	point := vp.ToScreenPos(dr.WorldPosition).Add(image.Pt(0, -int(z)))
	glow := blueSparkDim4B6880
	if int(dr.TypeIDVal) == whiteRainOrbType {
		glow = manaBombOrbDim4B6B80
	}
	c.r.DrawGlow_4B6720(point, glow, int(radius), 5)
	c.r.Data().SetColor2(glow)
	c.r.DrawLine(point, point.Add(image.Pt(0, lineDelta)), glow)
	c.r.Data().SetColor2(manaBombOrbBright4B6B80)
	c.r.DrawPoint(point, int(radius)/3, manaBombOrbBright4B6B80)
	return 1
}

func (c *Client) callRainDrawableDraw4B7310(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	switch rainDrawKindFor4B7310(dr.DrawFuncPtr) {
	case rainDrawBlueRain4B7810:
		return spawnBlueRain4B7810(dr, vp, noxflags.HasGame(noxflags.GameMapEditor), c.rainSpawnHooks4B7310()), true
	case rainDrawLevelUp4B7700:
		return spawnFallingRainOrbs4B7740(dr, vp, "RainOrbWhite", c.rainSpawnHooks4B7310()), true
	case rainDrawOblivionUp4B77D0:
		return spawnFallingRainOrbs4B7740(dr, vp, "RainOrbBlue", c.rainSpawnHooks4B7310()), true
	case rainDrawOrb4B7310:
		return c.drawRainOrb4B7310(dr, vp), true
	default:
		return 0, false
	}
}
