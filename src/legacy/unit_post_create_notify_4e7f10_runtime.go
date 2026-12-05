package legacy

import "github.com/opennox/opennox/v1/server"

// InitObjectFriendList_4E7F10 initializes a new object's friend-list state for the connected players.
func InitObjectFriendList_4E7F10(obj *server.Object) *server.Player {
	return initObjectFriendListNative4E7F10(obj, initObjectFriendListNativeDeps4E7F10{
		firstPlayer: func() *server.Player {
			return GetServer().S().Players.First()
		},
		nextPlayer: func(player *server.Player) *server.Player {
			return GetServer().S().Players.Next(player)
		},
		isFriendlyForSync: func(unit, created *server.Object) int32 {
			if GetServer().S().IsFriendlyForSync_4E7F90(unit, created) {
				return 1
			}
			return 0
		},
	})
}

// Deprecated: Use InitObjectFriendList_4E7F10.
func Nox_xxx_unitPostCreateNotify_4E7F10(obj *server.Object) *server.Player {
	return InitObjectFriendList_4E7F10(obj)
}
