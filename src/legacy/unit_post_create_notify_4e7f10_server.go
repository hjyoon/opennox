package legacy

import "github.com/opennox/opennox/v1/server"

type initObjectFriendListNativeDeps4E7F10 struct {
	firstPlayer       func() *server.Player
	nextPlayer        func(*server.Player) *server.Player
	isFriendlyForSync func(*server.Object, *server.Object) int32
}

func initObjectFriendListNative4E7F10(
	obj *server.Object,
	deps initObjectFriendListNativeDeps4E7F10,
) *server.Player {
	return initObjectFriendList4E7F10(obj, initObjectFriendListHooks4E7F10[*server.Object, *server.Player]{
		storeFriendListDirtyMask: func(obj *server.Object, value uint32) {
			obj.FriendListDirtyMask = value
		},
		storeFriendListPlayerMask: func(obj *server.Object, value uint32) {
			obj.FriendListPlayerMask = value
		},
		firstPlayer: deps.firstPlayer,
		loadPlayerInd: func(player *server.Player) uint8 {
			return player.PlayerInd
		},
		loadPlayerUnit: func(player *server.Player) *server.Object {
			return player.PlayerUnit
		},
		isFriendlyForSync: deps.isFriendlyForSync,
		loadFriendListDirtyMask: func(obj *server.Object) uint32 {
			return obj.FriendListDirtyMask
		},
		loadFriendListPlayerMask: func(obj *server.Object) uint32 {
			return obj.FriendListPlayerMask
		},
		nextPlayer: deps.nextPlayer,
	})
}
