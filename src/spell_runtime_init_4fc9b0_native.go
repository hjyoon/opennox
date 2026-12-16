package opennox

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const spellRuntimePixieTypeOffset_753920 = 0x753920 - 0x5D4594

var spellRuntimeObjectTypeOffsets4FC9B0 = [...]uintptr{
	spellRuntimePixieTypeOffset_753920,
	1569680,
	1569684,
	1569688,
	1569692,
	1569696,
	1569700,
}

type spellRuntimeInitNativeDeps4FC9B0 struct {
	initDurations          func() int32
	newMagicClass          func(name string, recordSize uintptr, capacity int) alloc.ClassT[server.MagicEntityClass]
	storeMagicClass        func(alloc.ClassT[server.MagicEntityClass])
	newObjectByTypeID      func(name string) *server.Object
	storeImaginaryCaster   func(*server.Object)
	createObjectAt         func(object, owner *server.Object, pos types.Pointf)
	objectTypeIDByName     func(name string) int32
	storeSpellObjectTypeID func(index int, value uint32)
}

func spellRuntimeInitNative4FC9B0(deps spellRuntimeInitNativeDeps4FC9B0) int32 {
	return spellRuntimeInit4FC9B0(
		unsafe.Sizeof(server.MagicEntityClass{}),
		spellRuntimeInitHooks4FC9B0[alloc.ClassT[server.MagicEntityClass], *server.Object]{
			initDurations:        deps.initDurations,
			newMagicClass:        deps.newMagicClass,
			storeMagicClass:      deps.storeMagicClass,
			newObjectByTypeID:    deps.newObjectByTypeID,
			storeImaginaryCaster: deps.storeImaginaryCaster,
			createObjectAt: func(object, owner *server.Object, x, y float32) {
				deps.createObjectAt(object, owner, types.Pointf{X: x, Y: y})
			},
			objectTypeIDByName: func(name string) uint32 {
				return uint32(deps.objectTypeIDByName(name))
			},
			storeSpellObjectTypeID: deps.storeSpellObjectTypeID,
		},
	)
}

// initializeSpellRuntime_4FC9B0 creates the duration and gesture pools,
// the scripted caster, and the type caches. GAME.EXE PE32 offset 0xFC9B0.
func (s *Server) initializeSpellRuntime_4FC9B0() int32 {
	return spellRuntimeInitNative4FC9B0(spellRuntimeInitNativeDeps4FC9B0{
		initDurations: func() int32 {
			if s.Spells.Init() {
				return 1
			}
			return 0
		},
		newMagicClass: func(name string, recordSize uintptr, capacity int) alloc.ClassT[server.MagicEntityClass] {
			return alloc.ClassT[server.MagicEntityClass]{
				Class: alloc.NewClass(name, recordSize, capacity),
			}
		},
		storeMagicClass: func(value alloc.ClassT[server.MagicEntityClass]) {
			spellGesturePool_753918 = value
		},
		newObjectByTypeID: s.NewObjectByTypeID,
		storeImaginaryCaster: func(value *server.Object) {
			scriptSpellCaster_753914 = value
		},
		createObjectAt: func(object, owner *server.Object, pos types.Pointf) {
			s.CreateObjectAt(object, owner, pos)
		},
		objectTypeIDByName: func(name string) int32 {
			return int32(s.Types.IndByID(name))
		},
		storeSpellObjectTypeID: func(index int, value uint32) {
			*memmap.PtrUint32(0x5D4594, spellRuntimeObjectTypeOffsets4FC9B0[index]) = value
		},
	})
}
