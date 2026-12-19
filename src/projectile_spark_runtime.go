package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type magicProjectileTypes struct {
	missileSpark_7482BC int
	missilePuff_7482C0  int
	missileTail_7482C4  int
	sparkleTrail_7482C8 int
	magicTail_7482CC    int
	magicSpark_7482D0   int
}

type projectileSparkRuntime struct {
	projectileTrailRuntime
	random func(min, max int) int
	frame  func() uint32
}

func (c *Client) projectileSparkRuntime() projectileSparkRuntime {
	return projectileSparkRuntime{
		projectileTrailRuntime: c.projectileTrailRuntime(),
		random:                 c.srv.Rand.Other.Int,
		frame:                  c.srv.Frame,
	}
}

// projectileDelta_4CDE1F captures a signed DWORD delta before type lookup or
// particle allocation can update the source. GAME.EXE PE32 offset 0x0CDE1F.
func projectileDelta_4CDE1F(source *client.Drawable) (int32, int32) {
	pos := source.Pos()
	return int32(pos.X) - int32(source.PreviousPositionX),
		int32(pos.Y) - int32(source.PreviousPositionY)
}

// setProjectileSparkLifetime_4CDB0A rolls the duration before reading the
// frame and reads the frame again for the start field.
func (r projectileSparkRuntime) setProjectileSparkLifetime_4CDB0A(spark *client.DrawableUnionSpark, minLife, maxLife int) {
	duration := uint32(r.random(minLife, maxLife))
	spark.ExpireFrame = r.frame() + duration
	spark.StartFrame = r.frame()
}

type blueSparkTrail struct {
	typeID           *int
	drawFunc         unsafe.Pointer
	light            noxrender.RGB
	samples          int32
	jitter           int
	minLife, maxLife int
	fixedAtSource    bool
}

// spawnBlueSparkTrail_4CDE52 implements the fixed sample loops at 004CDE52
// and 004CDC30. Offsets accumulate as signed DWORDs. Each axis reads its
// current previous coordinate after rolling that axis's jitter.
func (r projectileSparkRuntime) spawnBlueSparkTrail_4CDE52(source *client.Drawable, deltaX, deltaY int32, trail blueSparkTrail) {
	var offsetX, offsetY int32
	for range trail.samples {
		jitterX := int32(r.random(-trail.jitter, trail.jitter))
		x := int32(source.PreviousPositionX) + offsetX/trail.samples + jitterX
		jitterY := int32(r.random(-trail.jitter, trail.jitter))
		y := int32(source.PreviousPositionY) + offsetY/trail.samples + jitterY
		pos := image.Pt(int(x), int(y))
		spark := r.spawn(*trail.typeID, pos)
		if spark != nil {
			spark.DrawFuncPtr = trail.drawFunc
			spark.SetLightColorRGB(trail.light)
			fixedPos := pos
			if trail.fixedAtSource {
				fixedPos = source.Pos()
			}
			effect := spark.UnionSpark()
			effect.PositionXFixed12 = uint32(fixedPos.X) << 12
			effect.PositionYFixed12 = uint32(fixedPos.Y) << 12
			spark.AngleOrIdleState = 0
			effect.Speed = 0
			r.setProjectileSparkLifetime_4CDB0A(effect, trail.minLife, trail.maxLife)
			spark.Elevation = source.Elevation
			spark.SpriteZOffset = source.SpriteZOffset
			spark.VerticalSpeed = 0
			r.activate(spark)
		}
		offsetX += deltaX
		offsetY += deltaY
	}
}
