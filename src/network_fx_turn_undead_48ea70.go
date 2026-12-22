package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/legacy"
)

const (
	turnUndeadFXPacketSize48EA70    = 5
	turnUndeadFXDrawableCount48EA70 = 43
)

func handleTurnUndeadFXNative48EA70(data []byte, connected func() bool, hooks legacy.TurnUndeadEffectHooks499880) int {
	if len(data) < turnUndeadFXPacketSize48EA70 {
		return -1
	}
	if !connected() {
		return turnUndeadFXPacketSize48EA70
	}
	legacy.SpawnTurnUndeadEffect_499880(func() image.Point {
		return readSignedProjectileFXPoint(data[1:5])
	}, hooks)
	return turnUndeadFXPacketSize48EA70
}

func (c *Client) handleTurnUndeadFXPacketNative48EA70(data []byte) int {
	return handleTurnUndeadFXNative48EA70(data, nox_client_isConnected, legacy.TurnUndeadEffectHooks499880{
		Lookup:       c.Things.IndByID,
		Frame:        c.srv.Frame,
		Spawn:        c.LoadAndLinkDrawable_45A360,
		Activate:     c.Objs.LinkUpdatingDrawable_49BC80,
		SightDestroy: c.Objs.LinkOffscreenCleanupDrawable_49BAB0,
	})
}
