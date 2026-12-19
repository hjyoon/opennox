package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
)

// The PE32 update caches its own BlueSpark type before the first roll, then
// reads each coordinate after that axis's jitter.
func updateTeleportWakeDrawable4CD8D0(wake *client.Drawable, typeID *int, runtime projectileSparkRuntime) int {
	cachedProjectileType(typeID, "BlueSpark", runtime.typeID)
	jitterX := int32(runtime.random(-5, 5))
	x := int32(wake.Pos().X) + jitterX
	jitterY := int32(runtime.random(-5, 5))
	y := int32(wake.Pos().Y) + jitterY
	spark := runtime.spawn(*typeID, image.Pt(int(x), int(y)))
	if spark == nil {
		return 1
	}
	effect := spark.UnionSpark()
	pos := spark.Pos()
	effect.PositionXFixed12 = uint32(pos.X) << 12
	effect.PositionYFixed12 = uint32(pos.Y) << 12
	spark.AngleOrIdleState = byte(runtime.random(0, 255))
	effect.Speed = uint32(runtime.random(1, 100))
	runtime.setProjectileSparkLifetime_4CDB0A(effect, 10, 32)
	spark.Elevation = 0
	spark.VerticalSpeed = int8(runtime.random(3, 8))
	runtime.activate(spark)
	return 1
}

func (c *Client) updateTeleportWakeDrawable4CD8D0(wake *client.Drawable) int {
	return updateTeleportWakeDrawable4CD8D0(wake, &c.projectileTrailTypes.teleportWakeSpark_7482B8, c.projectileSparkRuntime())
}
