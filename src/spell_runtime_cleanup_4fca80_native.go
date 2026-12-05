package opennox

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type spellRuntimeCleanupNativeDeps4FCA80 struct {
	freeDurations        func()
	loadMagicClass       func() alloc.ClassT[server.MagicEntityClass]
	freeMagicClass       func(alloc.ClassT[server.MagicEntityClass])
	loadImaginaryCaster  func() *server.Object
	clearMagicEntityHead func()
	delayedDelete        func(*server.Object)
	clearImaginaryCaster func()
}

func spellRuntimeCleanupNative4FCA80(deps spellRuntimeCleanupNativeDeps4FCA80) int32 {
	return spellRuntimeCleanup4FCA80(
		spellRuntimeCleanupHooks4FCA80[alloc.ClassT[server.MagicEntityClass], *server.Object]{
			freeDurations:        deps.freeDurations,
			loadMagicClass:       deps.loadMagicClass,
			freeMagicClass:       deps.freeMagicClass,
			loadImaginaryCaster:  deps.loadImaginaryCaster,
			clearMagicEntityHead: deps.clearMagicEntityHead,
			delayedDelete:        deps.delayedDelete,
			clearImaginaryCaster: deps.clearImaginaryCaster,
		},
	)
}

// releaseSpellRuntime_4FCA80 releases duration and gesture storage and
// schedules the scripted caster for deletion. GAME.EXE PE32 offset 0xFCA80.
func (s *Server) releaseSpellRuntime_4FCA80() int32 {
	return spellRuntimeCleanupNative4FCA80(spellRuntimeCleanupNativeDeps4FCA80{
		freeDurations: s.Spells.Free,
		loadMagicClass: func() alloc.ClassT[server.MagicEntityClass] {
			return spellGesturePool_753918
		},
		freeMagicClass: func(value alloc.ClassT[server.MagicEntityClass]) {
			value.Free()
		},
		loadImaginaryCaster: func() *server.Object {
			return scriptSpellCaster_753914
		},
		clearMagicEntityHead: func() {
			spellGestureQueueHead_75391C = nil
		},
		delayedDelete: s.DelayedDelete,
		clearImaginaryCaster: func() {
			scriptSpellCaster_753914 = nil
		},
	})
}
