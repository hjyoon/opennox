package server

// SetRemainingAbilityFrames_4FC070 adds the signed frame count to the current
// frame and replaces the end frame on the first matching record, as in
// GAME.EXE 004FC070.
//
//go:noinline
func (a *serverAbilities) SetRemainingAbilityFrames_4FC070(unit *Object, ability Ability, remainingFrames int32) {
	activeAbilityDeadline4FC070(activeAbilityDeadlineHooks4FC070[
		*ExecAbilityClass,
		*Object,
	]{
		loadHead: func() *ExecAbilityClass {
			return a.execList
		},
		loadAbilityArg: func() Ability {
			return ability
		},
		loadUnitArg: func() *Object {
			return unit
		},
		loadUnit: func(record *ExecAbilityClass) *Object {
			return record.Unit
		},
		loadAbility: func(record *ExecAbilityClass) Ability {
			return record.Ability
		},
		loadNext: func(record *ExecAbilityClass) *ExecAbilityClass {
			return record.Next
		},
		loadDeltaArg: func() int32 {
			return remainingFrames
		},
		loadFrame: a.s.Frame,
		storeDeadline: func(record *ExecAbilityClass, deadline uint32) {
			record.EndFrame = deadline
		},
	})
}
