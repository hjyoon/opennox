package server

const (
	spellManaPreflightMonsterClass4FCEF0 = uint8(0x02)
	spellManaPreflightSummonFirst4FCEF0  = int32(75)
	spellManaPreflightSummonLast4FCEF0   = int32(114)
)

type spellManaPreflightHooks4FCEF0[Unit, Sequence comparable] struct {
	loadUnitArg     func() Unit
	loadSequenceArg func() Sequence
	loadCountArg    func() int32
	loadGodMode     func() int32
	loadClassLow    func(Unit) uint8
	loadCurrentMana func(Unit) uint16
	loadSpell       func(Sequence, int32) int32
	summonCost      func(int32, Unit) int32
	spellManaCost   func(int32, int32) int32
}

// hasEnoughManaForSpells_4FCEF0 preserves GAME.EXE 004FCEF0's gate, callback,
// and signed-arithmetic order without imposing PE32 pointer width on either
// pointer-bearing argument. A zero spell count fails before any engine or object
// observation. A negative count reads current mana and then succeeds before
// looking at the spell IDs. For a positive count, the caller supplies the
// readable extent of the spell sequence.
func hasEnoughManaForSpells_4FCEF0[Unit, Sequence comparable](
	hooks spellManaPreflightHooks4FCEF0[Unit, Sequence],
) int32 {
	caster := hooks.loadUnitArg()
	var nilUnit Unit
	if caster == nilUnit {
		return 0
	}

	spellIDs := hooks.loadSequenceArg()
	var nilSequence Sequence
	if spellIDs == nilSequence {
		return 0
	}

	spellCount := hooks.loadCountArg()
	if spellCount == 0 {
		return 0
	}
	if hooks.loadGodMode() != 0 {
		return 1
	}
	if hooks.loadClassLow(caster)&spellManaPreflightMonsterClass4FCEF0 != 0 {
		return 1
	}

	remainingMana := int32(hooks.loadCurrentMana(caster))
	if spellCount < 0 {
		return 1
	}

	for index := int32(0); ; index++ {
		spellID := hooks.loadSpell(spellIDs, index)
		var manaCost int32
		if spellID >= spellManaPreflightSummonFirst4FCEF0 && spellID <= spellManaPreflightSummonLast4FCEF0 {
			manaCost = hooks.summonCost(spellID, caster)
		} else {
			manaCost = hooks.spellManaCost(spellID, 2)
		}
		if manaCost > remainingMana {
			return 0
		}
		remainingMana = int32(uint32(remainingMana) - uint32(manaCost))
		if index+1 >= spellCount {
			return 1
		}
	}
}
