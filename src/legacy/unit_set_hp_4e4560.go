package legacy

import "github.com/opennox/opennox/v1/server"

func unitSetHPNative4E4560(obj *server.Object, amount uint16) uintptr {
	return obj.SetHP4E4560(amount, server.UnitSetHPRuntime4E4560{
		CheckHeld: func(token uint32, item *server.Object) {
			updatePlayerProtectionItem(int32(token), item)
		},
		SetPlayerHP: func(token uint32, value uint16) {
			setPlayerProtectedIntegerStat_56F780(token, uint32(value))
		},
		ProtectHeld: func(token uint32, item *server.Object) int32 {
			return updatePlayerProtectionItem(int32(token), item)
		},
	})
}

func Nox_xxx_unitSetHP_4E4560(obj *server.Object, amount uint16) {
	unitSetHPNative4E4560(obj, amount)
}
