package server

type rebuildPlayerFriendListStateHooks4E8110[O, P comparable] struct {
	playerByInd               func(int32) P
	firstObject               func() O
	loadFriendListPlayerMask  func(O) uint32
	loadFriendListDirtyMask   func(O) uint32
	loadClassLow              func(O) uint8
	storeFriendListPlayerMask func(O, uint32)
	storeFriendListDirtyMask  func(O, uint32)
	loadPlayerUnit            func(P) O
	isFriendlyForSync         func(O, O) int32
	nextObject                func(O) O
}

// rebuildPlayerFriendListState4E8110 preserves GAME.EXE 004E8110. The IA-32
// shift count is masked to five bits before the player lookup. For every
// object, FriendListPlayerMask, FriendListDirtyMask, and the low class byte are cached in that order;
// both player bits are cleared before a qualifying unit is tested again.
func rebuildPlayerFriendListState4E8110[O, P comparable](
	playerInd int32,
	hooks rebuildPlayerFriendListStateHooks4E8110[O, P],
) O {
	bit := uint32(1) << (uint32(playerInd) & 31)
	var zeroObject O
	var zeroPlayer P
	player := hooks.playerByInd(playerInd)
	if player == zeroPlayer {
		return zeroObject
	}
	obj := hooks.firstObject()
	if obj == zeroObject {
		return zeroObject
	}
	clear := ^bit
	for obj != zeroObject {
		friendListPlayerMask := hooks.loadFriendListPlayerMask(obj)
		friendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
		classLow := hooks.loadClassLow(obj)
		hooks.storeFriendListPlayerMask(obj, friendListPlayerMask&clear)
		hooks.storeFriendListDirtyMask(obj, friendListDirtyMask&clear)

		if classLow&0x6 != 0 {
			unit := hooks.loadPlayerUnit(player)
			if unit != zeroObject {
				friendly := hooks.isFriendlyForSync(unit, obj)
				liveFriendListPlayerMask := hooks.loadFriendListPlayerMask(obj)
				if friendly == 1 {
					if liveFriendListPlayerMask&bit == 0 {
						hooks.storeFriendListPlayerMask(obj, liveFriendListPlayerMask|bit)
						liveFriendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
						hooks.storeFriendListDirtyMask(obj, liveFriendListDirtyMask|bit)
					}
				} else if liveFriendListPlayerMask&bit != 0 {
					reloadedFriendListPlayerMask := hooks.loadFriendListPlayerMask(obj)
					hooks.storeFriendListPlayerMask(obj, reloadedFriendListPlayerMask&clear)
					liveFriendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
					hooks.storeFriendListDirtyMask(obj, liveFriendListDirtyMask|bit)
				}
			}
		}
		obj = hooks.nextObject(obj)
	}
	return obj
}
