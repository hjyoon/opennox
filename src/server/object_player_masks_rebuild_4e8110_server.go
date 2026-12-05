package server

import "github.com/opennox/opennox/v1/common/ntype"

type rebuildPlayerFriendListStateNativeDeps4E8110 struct {
	playerByInd       func(int32) *Player
	firstObject       func() *Object
	nextObject        func(*Object) *Object
	isFriendlyForSync func(*Object, *Object) int32
}

func rebuildPlayerFriendListStateNative4E8110(
	playerInd int32,
	deps rebuildPlayerFriendListStateNativeDeps4E8110,
) *Object {
	return rebuildPlayerFriendListState4E8110(playerInd, rebuildPlayerFriendListStateHooks4E8110[*Object, *Player]{
		playerByInd: deps.playerByInd,
		firstObject: deps.firstObject,
		loadFriendListPlayerMask: func(obj *Object) uint32 {
			return obj.FriendListPlayerMask
		},
		loadFriendListDirtyMask: func(obj *Object) uint32 {
			return obj.FriendListDirtyMask
		},
		loadClassLow: func(obj *Object) uint8 {
			return uint8(obj.ObjClass)
		},
		storeFriendListPlayerMask: func(obj *Object, value uint32) {
			obj.FriendListPlayerMask = value
		},
		storeFriendListDirtyMask: func(obj *Object, value uint32) {
			obj.FriendListDirtyMask = value
		},
		loadPlayerUnit: func(player *Player) *Object {
			return player.PlayerUnit
		},
		isFriendlyForSync: deps.isFriendlyForSync,
		nextObject:        deps.nextObject,
	})
}

// RebuildPlayerFriendListState_4E8110 refreshes a player's friend-list bits across the active object list.
func (s *Server) RebuildPlayerFriendListState_4E8110(playerInd int32) *Object {
	return rebuildPlayerFriendListStateNative4E8110(playerInd, rebuildPlayerFriendListStateNativeDeps4E8110{
		playerByInd: func(ind int32) *Player {
			return s.Players.ByInd(ntype.PlayerInd(ind))
		},
		firstObject: s.Objs.First,
		nextObject: func(obj *Object) *Object {
			return obj.Next()
		},
		isFriendlyForSync: s.friendListRelationResult_4E7F90,
	})
}

// Deprecated: Use RebuildPlayerFriendListState_4E8110.
func (s *Server) RebuildObjectPlayerMasks4E8110(playerInd int32) *Object {
	return s.RebuildPlayerFriendListState_4E8110(playerInd)
}
