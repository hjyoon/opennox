package server

import "github.com/opennox/opennox/v1/common/ntype"

type clearPlayerFriendListStateNativeDeps4E80C0 struct {
	firstObject func() *Object
	nextObject  func(*Object) *Object
}

func clearPlayerFriendListStateNative4E80C0(
	playerInd uint32,
	deps clearPlayerFriendListStateNativeDeps4E80C0,
) *Object {
	return clearPlayerFriendListState4E80C0(playerInd, clearPlayerFriendListStateHooks4E80C0[*Object]{
		firstObject: deps.firstObject,
		loadFriendListPlayerMask: func(obj *Object) uint32 {
			return obj.FriendListPlayerMask
		},
		loadFriendListDirtyMask: func(obj *Object) uint32 {
			return obj.FriendListDirtyMask
		},
		storeFriendListPlayerMask: func(obj *Object, value uint32) {
			obj.FriendListPlayerMask = value
		},
		storeFriendListDirtyMask: func(obj *Object, value uint32) {
			obj.FriendListDirtyMask = value
		},
		nextObject: deps.nextObject,
	})
}

// ClearPlayerFriendListState_4E80C0 clears a player's friend-list bits from every active object.
func (s *Server) ClearPlayerFriendListState_4E80C0(playerInd ntype.PlayerInd) {
	clearPlayerFriendListStateNative4E80C0(uint32(playerInd), clearPlayerFriendListStateNativeDeps4E80C0{
		firstObject: s.Objs.First,
		nextObject: func(obj *Object) *Object {
			return obj.Next()
		},
	})
}

// Deprecated: Use ClearPlayerFriendListState_4E80C0.
func (s *Server) ClearObjectPlayerMasks4E80C0(playerInd ntype.PlayerInd) {
	s.ClearPlayerFriendListState_4E80C0(playerInd)
}
