package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

// updateSparkleTrailDrawable4CDBF0 uses five BlueSpark samples with the
// fixed position set to each spawn point. GAME.EXE PE32 offset 0x0CDBF0.
func updateSparkleTrailDrawable4CDBF0(trail *client.Drawable, types *magicProjectileTypes, drawFunc unsafe.Pointer, runtime projectileSparkRuntime) int {
	deltaX, deltaY := projectileDelta_4CDE1F(trail)
	cachedProjectileType(&types.sparkleTrail_7482C8, "BlueSpark", runtime.typeID)
	runtime.spawnBlueSparkTrail_4CDE52(trail, deltaX, deltaY, blueSparkTrail{
		typeID: &types.sparkleTrail_7482C8, drawFunc: drawFunc,
		light: noxrender.RGB{R: 255, G: 200, B: 75}, samples: 5, jitter: 3,
		minLife: 2, maxLife: 10,
	})
	return 1
}

func (c *Client) updateSparkleTrailDrawable4CDBF0(trail *client.Drawable) int {
	return updateSparkleTrailDrawable4CDBF0(trail, &c.projectileTrailTypes.magic,
		legacy.Get_nox_thing_pixie_dust_draw(), c.projectileSparkRuntime())
}
