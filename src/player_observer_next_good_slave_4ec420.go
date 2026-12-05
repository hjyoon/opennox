package opennox

type nextSummonedCreatureHooks[O comparable, D any] struct {
	loadOwner      func(O) O
	loadNextOwned  func(O) O
	loadClassByte  func(O) uint8
	loadUpdateData func(O) D
	loadStatusByte func(D) uint8
}

// nextSummonedCreature preserves GAME.EXE 004EC420.
// The current object's owner is used only as a non-nil guard. Traversal starts
// at the current object's next-owned link and otherwise follows the original
// low-byte Monster/summoned tests and live-link load ordering.
func nextSummonedCreature[O comparable, D any](
	current O,
	hooks nextSummonedCreatureHooks[O, D],
) O {
	var zero O
	if current == zero || hooks.loadOwner(current) == zero {
		return zero
	}
	candidate := hooks.loadNextOwned(current)
	for candidate != zero {
		if hooks.loadClassByte(candidate)&observerMonsterClassBit != 0 {
			data := hooks.loadUpdateData(candidate)
			if hooks.loadStatusByte(data)&observerSummonedStatus != 0 {
				return candidate
			}
		}
		candidate = hooks.loadNextOwned(candidate)
	}
	return zero
}
