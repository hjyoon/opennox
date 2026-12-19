package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

// updateMagicDrawable4CDD80 advances the tail before capturing the motion
// for the four BlueSpark samples. Their fixed position comes from the live
// source after allocation. GAME.EXE PE32 file offset 0x0CDD80.
func updateMagicDrawable4CDD80(magic *client.Drawable, types *magicProjectileTypes, drawFunc unsafe.Pointer, runtime projectileSparkRuntime) int {
	trail := magic.UnionTrail()
	if projectileTrailNeedsSegment_4B7959(magic.Pos(), trail.AnchorX, trail.AnchorY) {
		typeID := cachedProjectileType(&types.magicTail_7482CC, "MagicTailLink", runtime.typeID)
		runtime.spawnProjectileTrail_4B7970(magic, &trail.AnchorX, &trail.AnchorY, typeID, 1)
	}

	deltaX, deltaY := projectileDelta_4CDE1F(magic)
	cachedProjectileType(&types.magicSpark_7482D0, "BlueSpark", runtime.typeID)
	runtime.spawnBlueSparkTrail_4CDE52(magic, deltaX, deltaY, blueSparkTrail{
		typeID: &types.magicSpark_7482D0, drawFunc: drawFunc,
		light: noxrender.RGB{R: 128, G: 128, B: 255}, samples: 4, jitter: 8,
		minLife: 10, maxLife: 20, fixedAtSource: true,
	})
	return 1
}

func (c *Client) updateMagicDrawable4CDD80(magic *client.Drawable) int {
	return updateMagicDrawable4CDD80(magic, &c.projectileTrailTypes.magic,
		legacy.Get_nox_thing_magic_sparkle_draw(), c.projectileSparkRuntime())
}
