package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const collisionBucketsOffset_83462C = 0x83462C - 0x5D4594

// abiCollisionHits548630 serves the address-based entries without a world argument.
var abiCollisionHits548630 server.CollisionHits548630

func collisionHitsInWorld(world *server.Server) *server.CollisionHits548630 {
	if world != nil {
		return &world.CollisionHits
	}
	return &abiCollisionHits548630
}

func Nox_xxx_collSysAddCollision_548630(first *server.Object, word uintptr, normal types.Pointf) {
	addCollisionFromABI_548630(first, word, &normal)
}

func addCollisionFromABI_548630(first *server.Object, word uintptr, normal *types.Pointf) {
	if word <= uintptr(server.CollisionLavaContact) {
		abiCollisionHits548630.Add_548630(first, nil, server.CollisionContactKind(word), normal)
		return
	}
	peer := (*server.Object)(alloc.PointerFromNativeWord(word))
	abiCollisionHits548630.Add_548630(first, peer, server.CollisionWallContact, normal)
}

func resetCollisionABISlots_5486D0() {
	clear(memmap.PtrT[[256]uint32](0x5D4594, collisionBucketsOffset_83462C)[:])
	legacyWords.collisionRecordHeadPE32_834A2C = 0
}

func Nox_xxx_allocHitArray_5486D0() {
	abiCollisionHits548630.Reset_5486D0()
	resetCollisionABISlots_5486D0()
}

// ResetMapCollisionHits_511840 follows the original jump to the ABI pool reset.
func ResetMapCollisionHits_511840() { Nox_xxx_allocHitArray_5486D0() }

// Deprecated: Use ResetMapCollisionHits_511840.
func Nox_xxx_j_allocHitArray_511840() { ResetMapCollisionHits_511840() }

func Nox_xxx_collide_548740() {
	abiCollisionHits548630.Resolve_548740(func(first, second *server.Object) {
		Nox_xxx_collide_4FDF90(first, second)
	}, QueueObjectCollision_537610)
}
