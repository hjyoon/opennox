package opennox

import "github.com/opennox/libs/object"

const (
	observerMonsterClassBit = uint8(object.ClassMonster)
	observerSummonedStatus  = uint8(object.MonStatusSummoned)
)

type firstSummonedCreatureHooks[O comparable, D any] struct {
	loadFirstOwned func(O) O
	loadClassByte  func(O) uint8
	loadUpdateData func(O) D
	loadStatusByte func(D) uint8
	loadNextOwned  func(O) O
}

// firstSummonedCreature preserves GAME.EXE 004EC3E0.
// Only Monster candidates load update data. A rejected candidate's next-owned
// link is read after its class and optional status, while an accepted candidate
// returns without reading that link.
func firstSummonedCreature[O comparable, D any](
	owner O,
	hooks firstSummonedCreatureHooks[O, D],
) O {
	var zero O
	if owner == zero {
		return zero
	}
	candidate := hooks.loadFirstOwned(owner)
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
