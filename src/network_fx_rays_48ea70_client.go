//go:build !server

package opennox

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/legacy"
)

func (c *Client) handleRayFXPacketNative48EA70(op netmsg.Op, data []byte) int {
	return handleRayFXNative48EA70(op, data, rayFXHooks48EA70{
		connected:       nox_client_isConnected,
		drawRay:         legacy.SpawnTransientRayFromPacket_49BDD0,
		lightningSparks: legacy.SpawnPacketLightningSparks_492103,
		plasmaEndSparks: legacy.SpawnPacketPlasmaSparks_4920DD,
	})
}
