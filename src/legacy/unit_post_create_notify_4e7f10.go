package legacy

type initObjectFriendListHooks4E7F10[O, P comparable] struct {
	storeFriendListDirtyMask  func(O, uint32)
	storeFriendListPlayerMask func(O, uint32)
	firstPlayer               func() P
	loadPlayerInd             func(P) uint8
	loadPlayerUnit            func(P) O
	isFriendlyForSync         func(O, O) int32
	loadFriendListDirtyMask   func(O) uint32
	loadFriendListPlayerMask  func(O) uint32
	nextPlayer                func(P) P
}

// initObjectFriendList4E7F10 preserves GAME.EXE 004E7F10. The two object
// masks are cleared before the player-list head is requested. Per player, the
// index is read before the unit pointer, and only an exact friendly result of
// one sets the cached x86 shift bit in both live masks. The successor is read
// after every callback and mask update.
func initObjectFriendList4E7F10[O, P comparable](
	obj O,
	hooks initObjectFriendListHooks4E7F10[O, P],
) P {
	hooks.storeFriendListDirtyMask(obj, 0)
	hooks.storeFriendListPlayerMask(obj, 0)

	var zeroObject O
	var zeroPlayer P
	for player := hooks.firstPlayer(); player != zeroPlayer; player = hooks.nextPlayer(player) {
		playerInd := hooks.loadPlayerInd(player)
		unit := hooks.loadPlayerUnit(player)
		// IA-32 masks a variable shift count to five bits. Preserve that
		// behavior for malformed or synthetic player indices as well.
		bit := uint32(1) << (playerInd & 31)
		if unit != zeroObject && hooks.isFriendlyForSync(unit, obj) == 1 {
			friendListDirtyMask := hooks.loadFriendListDirtyMask(obj)
			friendListPlayerMask := hooks.loadFriendListPlayerMask(obj)
			hooks.storeFriendListDirtyMask(obj, friendListDirtyMask|bit)
			hooks.storeFriendListPlayerMask(obj, friendListPlayerMask|bit)
		}
	}
	return zeroPlayer
}
