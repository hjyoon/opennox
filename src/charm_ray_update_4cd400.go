package opennox

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Charm takes the cached type before rolling each of its two endpoint attempts.
func updateCharmRay4CD400(vp *noxrender.Viewport, dr *client.Drawable, typeID *int, runtime rayOrbRuntime) int {
	cachedProjectileType(typeID, "CharmOrb", runtime.typeID)
	for _, fromTarget := range [...]bool{true, false} {
		typ := *typeID
		if pos, destination, ok := rayOrbRoute_4CD150(vp, dr, fromTarget, runtime); ok {
			spawnRayOrb_4CD397(typ, pos, destination, runtime)
		}
	}
	return 1
}

func (c *Client) updateCharmRay4CD400(vp *noxrender.Viewport, dr *client.Drawable) int {
	return updateCharmRay4CD400(vp, dr, &c.projectileTrailTypes.rayOrbs.charm_7482AC, c.rayOrbRuntime())
}
