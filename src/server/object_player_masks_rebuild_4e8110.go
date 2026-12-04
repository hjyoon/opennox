package server

type objectPlayerMasksRebuildHooks4E8110[O, P comparable] struct {
	playerByInd             func(int32) P
	firstObject             func() O
	loadHostilityMask       func(O) uint32
	loadHostilityDirtyMask  func(O) uint32
	loadClassLow            func(O) uint8
	storeHostilityMask      func(O, uint32)
	storeHostilityDirtyMask func(O, uint32)
	loadPlayerUnit          func(P) O
	isHostile               func(O, O) int32
	nextObject              func(O) O
}

// objectPlayerMasksRebuild4E8110 preserves GAME.EXE 004E8110. The IA-32
// shift count is masked to five bits before the player lookup. For every
// object, HostilityMask, HostilityDirtyMask, and the low class byte are cached in that order;
// both player bits are cleared before a qualifying unit is tested again.
func objectPlayerMasksRebuild4E8110[O, P comparable](
	playerInd int32,
	hooks objectPlayerMasksRebuildHooks4E8110[O, P],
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
		hostilityMask := hooks.loadHostilityMask(obj)
		hostilityDirtyMask := hooks.loadHostilityDirtyMask(obj)
		classLow := hooks.loadClassLow(obj)
		hooks.storeHostilityMask(obj, hostilityMask&clear)
		hooks.storeHostilityDirtyMask(obj, hostilityDirtyMask&clear)

		if classLow&0x6 != 0 {
			unit := hooks.loadPlayerUnit(player)
			if unit != zeroObject {
				hostile := hooks.isHostile(unit, obj)
				liveHostilityMask := hooks.loadHostilityMask(obj)
				if hostile == 1 {
					if liveHostilityMask&bit == 0 {
						hooks.storeHostilityMask(obj, liveHostilityMask|bit)
						liveHostilityDirtyMask := hooks.loadHostilityDirtyMask(obj)
						hooks.storeHostilityDirtyMask(obj, liveHostilityDirtyMask|bit)
					}
				} else if liveHostilityMask&bit != 0 {
					reloadedHostilityMask := hooks.loadHostilityMask(obj)
					hooks.storeHostilityMask(obj, reloadedHostilityMask&clear)
					liveHostilityDirtyMask := hooks.loadHostilityDirtyMask(obj)
					hooks.storeHostilityDirtyMask(obj, liveHostilityDirtyMask|bit)
				}
			}
		}
		obj = hooks.nextObject(obj)
	}
	return obj
}
