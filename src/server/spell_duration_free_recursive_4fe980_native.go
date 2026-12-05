package server

import "github.com/opennox/opennox/v1/legacy/common/alloc"

type spellDurationFreeRecursiveNativeDeps4FE980 struct {
	loadCurrentRayHead  func(*DurSpell) *DurSpell
	loadPreviousRayHead func(*DurSpell) *DurSpell
	loadNext            func(*DurSpell) *DurSpell
	loadAllocator       func() alloc.ClassT[DurSpell]
	freeObjectFirst     func(alloc.ClassT[DurSpell], *DurSpell)
}

func spellDurationFreeRecursiveNative4FE980(
	record *DurSpell,
	deps spellDurationFreeRecursiveNativeDeps4FE980,
) {
	SpellDurationFreeRecursive4FE980(
		SpellDurationFreeRecursiveHooks4FE980[alloc.ClassT[DurSpell], *DurSpell]{
			LoadCurrentRayHead:  deps.loadCurrentRayHead,
			LoadPreviousRayHead: deps.loadPreviousRayHead,
			LoadNext:            deps.loadNext,
			LoadAllocator:       deps.loadAllocator,
			FreeObjectFirst:     deps.freeObjectFirst,
		},
		record,
	)
}

// SpellDurationFreeRecursive4FE980 binds GAME.EXE 004FE980 to native-width
// DurSpell child and sibling links and the native allocation class. The
// original PE32 offsets widen through typed fields without truncating record
// identity on 64-bit targets.
//
//go:noinline
func (sp *SpellsDuration) SpellDurationFreeRecursive4FE980(record *DurSpell) {
	spellDurationFreeRecursiveNative4FE980(record, spellDurationFreeRecursiveNativeDeps4FE980{
		loadCurrentRayHead: func(value *DurSpell) *DurSpell {
			return value.CurrentRayHead
		},
		loadPreviousRayHead: func(value *DurSpell) *DurSpell {
			return value.PreviousRayHead
		},
		loadNext: func(value *DurSpell) *DurSpell {
			return value.Next
		},
		loadAllocator: func() alloc.ClassT[DurSpell] {
			return sp.recordPool_753950
		},
		freeObjectFirst: func(allocator alloc.ClassT[DurSpell], value *DurSpell) {
			allocator.FreeObjectFirst(value)
		},
	})
}
