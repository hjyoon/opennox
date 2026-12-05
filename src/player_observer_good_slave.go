package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

const observerCreatureUnavailableFlags_4E6280 = object.FlagDestroyed | object.FlagDead

// nextObserverCreature_4E6280 searches summoned creatures at PE32 offset 0xE6280.
// The fallback pass reloads PlayerUnit before restarting the search.
func nextObserverCreature_4E6280(
	observer *server.Player,
	firstSummon func(*server.Object) *server.Object,
	nextSummon func(*server.Object) *server.Object,
) *server.Object {
	currentTarget := observer.CameraFollowTarget
	var candidate *server.Object
	if currentTarget != nil {
		candidate = nextSummon(currentTarget)
	} else {
		candidate = firstSummon(observer.PlayerUnit)
	}
	if candidate = firstAvailableObserverCreature_4E6280(candidate, nextSummon); candidate != nil {
		return candidate
	}
	return firstAvailableObserverCreature_4E6280(firstSummon(observer.PlayerUnit), nextSummon)
}

func firstAvailableObserverCreature_4E6280(
	candidate *server.Object,
	nextSummon func(*server.Object) *server.Object,
) *server.Object {
	for candidate != nil && candidate.ObjFlags&observerCreatureUnavailableFlags_4E6280 != 0 {
		candidate = nextSummon(candidate)
	}
	return candidate
}

// firstSummonedCreature_4EC3E0 follows the owner's list at PE32 offset 0xEC3E0.
func firstSummonedCreature_4EC3E0(owner *server.Object) *server.Object {
	return firstSummonedCreature(owner, firstSummonedCreatureHooks[
		*server.Object,
		*server.MonsterUpdateData,
	]{
		loadFirstOwned: func(owner *server.Object) *server.Object {
			return owner.OwnedFirst
		},
		loadClassByte: func(candidate *server.Object) uint8 {
			return uint8(candidate.ObjClass)
		},
		loadUpdateData: func(candidate *server.Object) *server.MonsterUpdateData {
			return (*server.MonsterUpdateData)(candidate.UpdateData)
		},
		loadStatusByte: func(data *server.MonsterUpdateData) uint8 {
			return uint8(data.StatusFlags)
		},
		loadNextOwned: func(candidate *server.Object) *server.Object {
			return candidate.OwnedNext
		},
	})
}

// nextSummonedCreature_4EC420 advances in that list at PE32 offset 0xEC420.
func nextSummonedCreature_4EC420(current *server.Object) *server.Object {
	return nextSummonedCreature(current, nextSummonedCreatureHooks[
		*server.Object,
		*server.MonsterUpdateData,
	]{
		loadOwner: func(current *server.Object) *server.Object {
			return current.ObjOwner
		},
		loadNextOwned: func(obj *server.Object) *server.Object {
			return obj.OwnedNext
		},
		loadClassByte: func(candidate *server.Object) uint8 {
			return uint8(candidate.ObjClass)
		},
		loadUpdateData: func(candidate *server.Object) *server.MonsterUpdateData {
			return (*server.MonsterUpdateData)(candidate.UpdateData)
		},
		loadStatusByte: func(data *server.MonsterUpdateData) uint8 {
			return uint8(data.StatusFlags)
		},
	})
}
