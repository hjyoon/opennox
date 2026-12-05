package server

import "github.com/opennox/libs/object"

type friendListRelationHooks4E7F90[O comparable] struct {
	loadMimicTypeID  func() uint32
	lookupType       func(string) uint32
	storeMimicTypeID func(uint32)
	isEnemy          func(O, O) int32
	isQuest          func() int32
	loadType         func(O) uint16
	loadClassLow     func(O) uint8
	loadOwner        func(O) O
}

// friendListRelation4E7F90 preserves GAME.EXE 004E7F90. Mimic cache
// initialization precedes both null checks. The cache is loaded again after
// the enemy and Quest callbacks, and only the complete Quest exception clears
// the base result produced by an exact zero enemy result.
func friendListRelation4E7F90[O comparable](
	observer, target O,
	hooks friendListRelationHooks4E7F90[O],
) int32 {
	mimicTypeID := hooks.loadMimicTypeID()
	if mimicTypeID == 0 {
		mimicTypeID = hooks.lookupType("Mimic")
		hooks.storeMimicTypeID(mimicTypeID)
	}

	var zero O
	if observer == zero || target == zero {
		return 0
	}

	var friendly int32
	if hooks.isEnemy(observer, target) == 0 {
		friendly = 1
	}
	if hooks.isQuest() == 0 {
		return friendly
	}

	mimicTypeID = hooks.loadMimicTypeID()
	if uint32(hooks.loadType(target)) != mimicTypeID {
		return friendly
	}
	if hooks.loadClassLow(observer)&uint8(object.ClassPlayer) == 0 {
		return friendly
	}
	if hooks.loadOwner(target) != zero {
		return friendly
	}
	return 0
}
