package server

type monsterMarkUpdateHooks4E8020[O, P comparable] struct {
	firstPlayer             func() P
	loadPlayerInd           func(P) uint8
	loadPlayerUnit          func(P) O
	isHostile               func(O, O) int32
	loadHostilityMask       func(O) uint32
	loadHostilityDirtyMask  func(O) uint32
	storeHostilityMask      func(O, uint32)
	storeHostilityDirtyMask func(O, uint32)
	nextPlayer              func(P) P
}

// monsterMarkUpdate4E8020 preserves GAME.EXE 004E8020. The player-list head
// is requested before the object is touched. Per player, the index precedes
// the unit pointer and the IA-32 variable shift masks the count to five bits.
// A nil unit clears both cached masks unconditionally; for a non-nil unit,
// HostilityDirtyMask is marked only when the HostilityMask state bit changes.
func monsterMarkUpdate4E8020[O, P comparable](
	obj O,
	hooks monsterMarkUpdateHooks4E8020[O, P],
) {
	var zeroPlayer P
	var zeroObject O
	for player := hooks.firstPlayer(); player != zeroPlayer; player = hooks.nextPlayer(player) {
		playerInd := hooks.loadPlayerInd(player)
		unit := hooks.loadPlayerUnit(player)
		bit := uint32(1) << (playerInd & 31)

		if unit == zeroObject {
			hostilityMask := hooks.loadHostilityMask(obj)
			hostilityDirtyMask := hooks.loadHostilityDirtyMask(obj)
			clear := ^bit
			hooks.storeHostilityMask(obj, hostilityMask&clear)
			hooks.storeHostilityDirtyMask(obj, hostilityDirtyMask&clear)
			continue
		}

		hostile := hooks.isHostile(unit, obj)
		hostilityMask := hooks.loadHostilityMask(obj)
		if hostile == 1 {
			if hostilityMask&bit == 0 {
				hooks.storeHostilityMask(obj, hostilityMask|bit)
				hostilityDirtyMask := hooks.loadHostilityDirtyMask(obj)
				hooks.storeHostilityDirtyMask(obj, hostilityDirtyMask|bit)
			}
		} else if hostilityMask&bit != 0 {
			hooks.storeHostilityMask(obj, hostilityMask&^bit)
			hostilityDirtyMask := hooks.loadHostilityDirtyMask(obj)
			hooks.storeHostilityDirtyMask(obj, hostilityDirtyMask|bit)
		}
	}
}
