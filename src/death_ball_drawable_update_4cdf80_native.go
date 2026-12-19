//go:build !server

package opennox

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	legacy.ClientUpdateDeathBallSparks4CDF80 = func(_ *noxrender.Viewport, dr *client.Drawable, count int) int {
		return noxClient.updateDeathBallSparks4CDF80(dr, count)
	}
	legacy.ClientUpdateDeathBallCharge4CE0C0 = func(_ *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.updateDeathBallCharge4CE0C0(dr)
	}
	legacy.ClientUpdateLinearOrb4CA650 = func(_ *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.updateLinearOrb4CA650(dr)
	}
}
