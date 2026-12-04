package opennox

import "github.com/opennox/libs/object"

type spellProjectileExpire4E71F0Hooks[T comparable, U any] struct {
	updateData    func(T) U
	search        func(T, float32, *targetSearchArg4E6EA0[T]) T
	level         func(U) int32
	owner         func(U) T
	spell         func(U) int32
	source        func(U) T
	accept        func(int32, T, T, T, T, int32) int32
	delayedDelete func(T)
}

// spellProjectileExpire4E71F0 preserves the observable load and call order of
// GAME.EXE at 004E71F0. The update-data pointer is cached before target search.
// If a target is found, level is read first, owner is read once and reused for
// the owner and casting-object arguments, then spell and source are read.
// The spell result is ignored and the projectile is always delayed-delete
// queued after a normal search or dispatch return.
func spellProjectileExpire4E71F0[T comparable, U any](projectile T, h spellProjectileExpire4E71F0Hooks[T, U]) {
	update := h.updateData(projectile)
	target := h.search(projectile, 50, &targetSearchArg4E6EA0[T]{
		DirectionMask:      15,
		RequireInteraction: 1,
		EnemiesOnly:        0,
		AllowedClasses:     object.MaskUnits,
		ExcludedClasses:    0,
		AllowedSubclasses:  object.SubClass(^uint32(0)),
		ExcludedSubclasses: 0,
		AllowedFlags:       object.Flags(^uint32(0)),
		ExcludedFlags:      object.FlagDead | object.FlagDestroyed,
	})
	var zero T
	if target != zero {
		level := h.level(update)
		owner := h.owner(update)
		spellID := h.spell(update)
		source := h.source(update)
		_ = h.accept(spellID, source, owner, owner, target, level)
	}
	h.delayedDelete(projectile)
}
