//go:build !server

package opennox

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	legacy.ClientUpdateCharm4CD400 = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.updateCharmRay4CD400(vp, dr)
	}
	legacy.ClientUpdateHeal4CD450 = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.updateHealRay4CD450(vp, dr)
	}
	legacy.ClientUpdateDrainMana4CD690 = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.updateDrainManaRay4CD690(vp, dr)
	}
}
