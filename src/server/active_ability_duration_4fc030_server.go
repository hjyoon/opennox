package server

// RemainingAbilityFrames_4FC030 subtracts the current frame from the first
// matching record's end frame, preserving the signed 32-bit result from
// GAME.EXE 004FC030. A missing record returns -1.
//
//go:noinline
func (a *serverAbilities) RemainingAbilityFrames_4FC030(unit *Object, ability Ability) int32 {
	return activeAbilityDuration4FC030(unit, ability, activeAbilityDurationHooks4FC030[
		*ExecAbilityClass,
		*Object,
	]{
		loadHead: func() *ExecAbilityClass {
			return a.execList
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
		loadDeadline: func(record *ExecAbilityClass) uint32 {
			return record.EndFrame
		},
		loadFrame: a.s.Frame,
	})
}
