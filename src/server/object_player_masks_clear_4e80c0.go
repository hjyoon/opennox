package server

type clearPlayerFriendListStateHooks4E80C0[O comparable] struct {
	firstObject               func() O
	loadFriendListPlayerMask  func(O) uint32
	loadFriendListDirtyMask   func(O) uint32
	storeFriendListPlayerMask func(O, uint32)
	storeFriendListDirtyMask  func(O, uint32)
	nextObject                func(O) O
}

// clearPlayerFriendListState4E80C0 preserves GAME.EXE 004E80C0. IA-32 masks
// the variable shift count to five bits. Each object caches FriendListPlayerMask and
// FriendListDirtyMask, in that order, before storing both cleared masks in the same order.
func clearPlayerFriendListState4E80C0[O comparable](
	playerInd uint32,
	hooks clearPlayerFriendListStateHooks4E80C0[O],
) O {
	bit := uint32(1) << (playerInd & 31)
	var zero O
	obj := hooks.firstObject()
	if obj == zero {
		return zero
	}
	clear := ^bit
	for obj != zero {
		friendListPlayerMask := hooks.loadFriendListPlayerMask(obj)
		friendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
		hooks.storeFriendListPlayerMask(obj, friendListPlayerMask&clear)
		hooks.storeFriendListDirtyMask(obj, friendListDirtyMask&clear)
		obj = hooks.nextObject(obj)
	}
	return obj
}
