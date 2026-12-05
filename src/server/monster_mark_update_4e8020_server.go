package server

type refreshObjectFriendListNativeDeps4E8020 struct {
	firstPlayer       func() *Player
	nextPlayer        func(*Player) *Player
	isFriendlyForSync func(*Object, *Object) int32
}

func refreshObjectFriendListNative4E8020(
	obj *Object,
	deps refreshObjectFriendListNativeDeps4E8020,
) {
	refreshObjectFriendList4E8020(obj, refreshObjectFriendListHooks4E8020[*Object, *Player]{
		firstPlayer: deps.firstPlayer,
		loadPlayerInd: func(player *Player) uint8 {
			return player.PlayerInd
		},
		loadPlayerUnit: func(player *Player) *Object {
			return player.PlayerUnit
		},
		isFriendlyForSync: deps.isFriendlyForSync,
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
		nextPlayer: deps.nextPlayer,
	})
}

// RefreshObjectFriendList_4E8020 checks the object's relation to each player and marks changes for replication.
func (s *Server) RefreshObjectFriendList_4E8020(obj *Object) {
	refreshObjectFriendListNative4E8020(obj, refreshObjectFriendListNativeDeps4E8020{
		firstPlayer:       s.Players.First,
		nextPlayer:        s.Players.Next,
		isFriendlyForSync: s.friendListRelationResult_4E7F90,
	})
}

func (obj *Object) RefreshObjectFriendList_4E8020() {
	obj.Server().RefreshObjectFriendList_4E8020(obj)
}

// Deprecated: Use RefreshObjectFriendList_4E8020.
func (s *Server) Nox_xxx_monsterMarkUpdate_4E8020(obj *Object) {
	s.RefreshObjectFriendList_4E8020(obj)
}

// Deprecated: Use RefreshObjectFriendList_4E8020.
func (obj *Object) Nox_xxx_monsterMarkUpdate_4E8020() {
	obj.RefreshObjectFriendList_4E8020()
}
