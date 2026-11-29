package legacy

import "github.com/opennox/opennox/v1/server"

func playerManaRechargeCall4FD030(unit *server.Object, amount int16) uint16 {
	return GetServer().S().PlayerManaRecharge4FD030(unit, amount, func(unit *server.Object, amount int16) uint16 {
		return playerManaAddCall4EEB80(unit, int32(amount))
	})
}
