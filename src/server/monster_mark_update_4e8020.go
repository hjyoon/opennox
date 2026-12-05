package server

type refreshObjectFriendListHooks4E8020[O, P comparable] struct {
	firstPlayer               func() P
	loadPlayerInd             func(P) uint8
	loadPlayerUnit            func(P) O
	isFriendlyForSync         func(O, O) int32
	loadFriendListPlayerMask  func(O) uint32
	loadFriendListDirtyMask   func(O) uint32
	storeFriendListPlayerMask func(O, uint32)
	storeFriendListDirtyMask  func(O, uint32)
	nextPlayer                func(P) P
}

// refreshObjectFriendList4E8020 preserves GAME.EXE 004E8020. The player-list head
// is requested before the object is touched. Per player, the index precedes
// the unit pointer and the IA-32 variable shift masks the count to five bits.
// A nil unit clears both cached masks unconditionally; for a non-nil unit,
// FriendListDirtyMask is marked only when the FriendListPlayerMask state bit changes.
func refreshObjectFriendList4E8020[O, P comparable](
	obj O,
	hooks refreshObjectFriendListHooks4E8020[O, P],
) {
	var zeroPlayer P
	var zeroObject O
	for player := hooks.firstPlayer(); player != zeroPlayer; player = hooks.nextPlayer(player) {
		playerInd := hooks.loadPlayerInd(player)
		unit := hooks.loadPlayerUnit(player)
		bit := uint32(1) << (playerInd & 31)

		if unit == zeroObject {
			friendListPlayerMask := hooks.loadFriendListPlayerMask(obj)
			friendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
			clear := ^bit
			hooks.storeFriendListPlayerMask(obj, friendListPlayerMask&clear)
			hooks.storeFriendListDirtyMask(obj, friendListDirtyMask&clear)
			continue
		}

		friendly := hooks.isFriendlyForSync(unit, obj)
		friendListPlayerMask := hooks.loadFriendListPlayerMask(obj)
		if friendly == 1 {
			if friendListPlayerMask&bit == 0 {
				hooks.storeFriendListPlayerMask(obj, friendListPlayerMask|bit)
				friendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
				hooks.storeFriendListDirtyMask(obj, friendListDirtyMask|bit)
			}
		} else if friendListPlayerMask&bit != 0 {
			hooks.storeFriendListPlayerMask(obj, friendListPlayerMask&^bit)
			friendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
			hooks.storeFriendListDirtyMask(obj, friendListDirtyMask|bit)
		}
	}
}
