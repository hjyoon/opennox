package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapGenSpellbookRuntime5220E0 struct {
	allocate func() *server.Object
	release  func(*server.Object)
	random   func(int32, int32) int32
	spellID  func() int
	finish   func(*server.Object, byte)
}

func mapGenMakeSpellbook5220E0(theme *mapgenThemeRecord, name func() string, runtime mapGenSpellbookRuntime5220E0) *server.Object {
	if theme.spellCount == 0 {
		return nil
	}
	book := runtime.allocate()
	if book == nil {
		return nil
	}

	var id byte
	if name() == "*" {
		// The allocator can replace the count. The original reads it again
		// before calling the signed-range map RNG.
		index := runtime.random(0, int32(theme.spellCount-1))
		// GAME.EXE 00522153 reads the first byte of the selected DWORD.
		id = *(*byte)(unsafe.Add(unsafe.Pointer(&theme.spellIDs[0]), int(index)*int(unsafe.Sizeof(theme.spellIDs[0]))))
	} else {
		id = byte(runtime.spellID())
		if id == 0 {
			runtime.release(book)
			return nil
		}
	}
	runtime.finish(book, id)
	return book
}

func mapGenFinishSpellbook527DB0(unit *server.Object, id byte, transfersSpellReward func(*server.Object) bool) bool {
	if unit == nil || !transfersSpellReward(unit) || unit.UseData.Ptr == nil {
		return false
	}
	*(*byte)(unit.UseData.Ptr) = id
	return true
}

func makeMapgenSpellbook(theme *mapgenThemeRecord, name *byte) *server.Object {
	binding := GetServer().S()
	return mapGenMakeSpellbook5220E0(theme, func() string { return alloc.GoString(name) }, mapGenSpellbookRuntime5220E0{
		allocate: func() *server.Object { return binding.NewObjectByTypeID("SpellBook") },
		release:  func(unit *server.Object) { binding.Objs.FreeObject(unit) },
		random:   mapgenRandomRange_526AC0,
		spellID:  func() int { return int(mapgenSpellIDByName(alloc.GoString(name))) },
		finish:   func(unit *server.Object, id byte) { finishMapgenSpellbook(unit, id) },
	})
}

func mapgenObjectTypeXfer(unit *server.Object) unsafe.Pointer {
	return mapgenObjectTypeXferInWorld(unit, nil)
}

func mapgenObjectTypeXferInWorld(unit *server.Object, world *server.Server) unsafe.Pointer {
	types := &mapgenServerInWorld(world).Types
	name := types.ByInd(int(unit.TypeInd)).ID()
	if definition := types.ByID(name); definition != nil {
		return definition.Xfer
	}
	return nil
}

func finishMapgenSpellbook(unit *server.Object, id byte) bool {
	return mapGenFinishSpellbook527DB0(unit, id, func(unit *server.Object) bool {
		return mapgenObjectTypeXfer(unit) == Get_nox_xxx_XFerSpellReward_4F5F30()
	})
}
