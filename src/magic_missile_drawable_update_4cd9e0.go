package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

// updateMagicMissileDrawable4CD9E0 emits sparks before advancing the tail.
// The signed spark count is read again after each attempt, and the previous
// position is saved before rolling that attempt's two offsets.
func updateMagicMissileDrawable4CD9E0(missile *client.Drawable, types *magicProjectileTypes, sparkCount func() int32, runtime projectileSparkRuntime) int {
	if types.missileSpark_7482BC == 0 {
		types.missileSpark_7482BC = runtime.typeID("Spark")
		types.missilePuff_7482C0 = runtime.typeID("Puff")
		types.missileTail_7482C4 = runtime.typeID("MagicMissileTailLink")
	}

	dx, dy := projectileDelta_4CDE1F(missile)
	for i := int32(0); i < sparkCount(); i++ {
		x, y := int32(missile.PreviousPositionX), int32(missile.PreviousPositionY)
		x += dx * int32(runtime.random(0, 100)) / 100
		y += dy * int32(runtime.random(0, 100)) / 100
		spark := runtime.spawn(types.missileSpark_7482BC, image.Pt(int(x), int(y)))
		if spark != nil {
			effect := spark.UnionSpark()
			effect.PositionXFixed12 = uint32(x) << 12
			effect.PositionYFixed12 = uint32(y) << 12
			spark.AngleOrIdleState = byte(runtime.random(0, 255))
			effect.Speed = 0
			runtime.setProjectileSparkLifetime_4CDB0A(effect, 3, 10)
			spark.Elevation = 20
			spark.VerticalSpeed = int8(runtime.random(0, 6))
			runtime.activate(spark)
		}
	}

	trail := missile.UnionTrail()
	if projectileTrailNeedsSegment_4B7959(missile.Pos(), trail.AnchorX, trail.AnchorY) {
		runtime.spawnProjectileTrail_4B7970(missile, &trail.AnchorX, &trail.AnchorY, types.missileTail_7482C4, 3)
	}
	return 1
}

func (c *Client) updateMagicMissileDrawable4CD9E0(missile *client.Drawable) int {
	const sparkCountOffset_5B569C = 0x5B569C - 0x587000
	sparkCount := func() int32 { return memmap.Int32(0x587000, sparkCountOffset_5B569C) }
	return updateMagicMissileDrawable4CD9E0(missile, &c.projectileTrailTypes.magic, sparkCount, c.projectileSparkRuntime())
}
