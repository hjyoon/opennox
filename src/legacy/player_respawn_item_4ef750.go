package legacy

import "github.com/opennox/opennox/v1/server"

func playerRespawnItemRuntime4EF750() server.PlayerRespawnItemRuntime4EF750 {
	return server.PlayerRespawnItemRuntime4EF750{
		ApplyModifierAttrs: func(item *server.Object, attrs *server.ModifierInitData) {
			setObjectModifierAttrs4E4990(item, attrs)
		},
		PlaceInventory: func(player, item *server.Object, pickupReport, equipReport int32) bool {
			return Nox_xxx_inventoryServPlace_4F36F0(
				player,
				item,
				int(pickupReport),
				int(equipReport),
			)
		},
	}
}

func playerRespawnItemCall4EF750(
	player *server.Object,
	typeID string,
	attrs *server.ModifierInitData,
	pickupReport int32,
	equipReport int32,
) *server.Object {
	return GetServer().S().PlayerRespawnItem4EF750(
		player,
		typeID,
		attrs,
		pickupReport,
		equipReport,
		playerRespawnItemRuntime4EF750(),
	)
}
