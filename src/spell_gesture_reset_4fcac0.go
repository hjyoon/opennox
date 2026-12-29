package opennox

type spellGestureResetHooks4FCAC0[Allocator, Unit comparable, Update any, Object comparable] struct {
	resetDurations             func(int32)
	loadMagicClass             func() Allocator
	freeAllMagicObjects        func(Allocator)
	clearMagicEntityHead       func()
	firstPlayerUnit            func() Unit
	loadPlayerUpdate           func(Unit) Update
	storeBookCastInProgress    func(Update, uint8)
	storeSpellCastStartFrame   func(Update, uint32)
	storePreparedSpell         func(Update, int, uint32)
	storePreparedSpellCountLow func(Update, uint8)
	nextPlayerUnit             func(Unit) Unit
	newObjectByTypeID          func(string) Object
	storeImaginaryCaster       func(Object)
	createObjectAt             func(object, owner Object, x, y float32)
}

// resetMapSpellState_4FCAC0 preserves GAME.EXE 004FCAC0's observable callback,
// load, and store order. All pointer-bearing values remain native-width tokens.
// The allocator is deliberately forwarded even when nil, and only the low byte
// of the player's trap-spell count is cleared.
func resetMapSpellState_4FCAC0[Allocator, Unit comparable, Update any, Object comparable](
	preservePlayerDurations, createImaginaryCaster int32,
	hooks spellGestureResetHooks4FCAC0[Allocator, Unit, Update, Object],
) int32 {
	hooks.resetDurations(preservePlayerDurations)
	magicClass := hooks.loadMagicClass()
	hooks.freeAllMagicObjects(magicClass)
	hooks.clearMagicEntityHead()

	var nilUnit Unit
	for unit := hooks.firstPlayerUnit(); unit != nilUnit; unit = hooks.nextPlayerUnit(unit) {
		update := hooks.loadPlayerUpdate(unit)
		hooks.storeBookCastInProgress(update, 0)
		hooks.storeSpellCastStartFrame(update, 0)
		for i := 0; i < 5; i++ {
			hooks.storePreparedSpell(update, i, 0)
		}
		hooks.storePreparedSpellCountLow(update, 0)
	}

	if createImaginaryCaster == 0 {
		return 1
	}
	caster := hooks.newObjectByTypeID(spellRuntimeCasterType4FC9B0)
	hooks.storeImaginaryCaster(caster)
	var nilObject Object
	if caster == nilObject {
		return 0
	}
	hooks.createObjectAt(
		caster,
		nilObject,
		spellRuntimeMapCenter4FC9B0,
		spellRuntimeMapCenter4FC9B0,
	)
	return 1
}
