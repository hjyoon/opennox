package server

type objectPlayerMasksClearHooks4E80C0[O comparable] struct {
	firstObject             func() O
	loadHostilityMask       func(O) uint32
	loadHostilityDirtyMask  func(O) uint32
	storeHostilityMask      func(O, uint32)
	storeHostilityDirtyMask func(O, uint32)
	nextObject              func(O) O
}

// objectPlayerMasksClear4E80C0 preserves GAME.EXE 004E80C0. IA-32 masks
// the variable shift count to five bits. Each object caches HostilityMask and
// HostilityDirtyMask, in that order, before storing both cleared masks in the same order.
func objectPlayerMasksClear4E80C0[O comparable](
	playerInd uint32,
	hooks objectPlayerMasksClearHooks4E80C0[O],
) O {
	bit := uint32(1) << (playerInd & 31)
	var zero O
	obj := hooks.firstObject()
	if obj == zero {
		return zero
	}
	clear := ^bit
	for obj != zero {
		hostilityMask := hooks.loadHostilityMask(obj)
		hostilityDirtyMask := hooks.loadHostilityDirtyMask(obj)
		hooks.storeHostilityMask(obj, hostilityMask&clear)
		hooks.storeHostilityDirtyMask(obj, hostilityDirtyMask&clear)
		obj = hooks.nextObject(obj)
	}
	return obj
}
