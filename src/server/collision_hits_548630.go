package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

type CollisionContactKind uint32

const (
	CollisionWallContact CollisionContactKind = 0
	CollisionLavaContact CollisionContactKind = 6
	collisionRecordLimit                      = 1024 // GAME.EXE 005486DB.
)

type collisionHit struct {
	bucketNext, allNext *collisionHit
	first, peer         *Object
	normal              types.Pointf
	kind                CollisionContactKind // Contact code when there is no peer.
}

// CollisionHits548630 owns the fixed hit pool and its two lists for a movement pass.
type CollisionHits548630 struct {
	buckets [256]*collisionHit
	head    *collisionHit
	records []collisionHit
	used    int
}

// Reset_5486D0 discards the previous pass and reuses the hit storage.
func (hits *CollisionHits548630) Reset_5486D0() {
	if hits.records == nil {
		hits.records = make([]collisionHit, collisionRecordLimit)
	}
	clear(hits.buckets[:])
	hits.head = nil
	clear(hits.records[:hits.used])
	hits.used = 0
}

func (hits *CollisionHits548630) AddPair(first, second *Object, normal types.Pointf) {
	hits.Add_548630(first, second, CollisionWallContact, &normal)
}

func (hits *CollisionHits548630) AddWall(first *Object, normal types.Pointf) {
	hits.Add_548630(first, nil, CollisionWallContact, &normal)
}

// Add_548630 checks both orders of an object pair before reading the normal.
func (hits *CollisionHits548630) Add_548630(first, peer *Object, kind CollisionContactKind, normal *types.Pointf) {
	hash := first.NetCode
	if peer != nil {
		hash += peer.NetCode
	}
	bucket := hash % uint32(len(hits.buckets))
	for hit := hits.buckets[bucket]; hit != nil; hit = hit.bucketNext {
		if hit.first == first && hit.peer == peer && hit.kind == kind ||
			peer != nil && hit.first == peer && hit.peer == first {
			return
		}
	}
	if hits.used == len(hits.records) {
		return
	}
	hit := &hits.records[hits.used]
	hits.used++
	hit.first, hit.peer, hit.kind = first, peer, kind
	hit.normal = *normal
	hit.bucketNext, hit.allNext = hits.buckets[bucket], hits.head
	hits.buckets[bucket], hits.head = hit, hit
}

// Resolve_548740 dispatches the newest hits first and reads the live record
// again after each callback.
func (hits *CollisionHits548630) Resolve_548740(enchant func(*Object, *Object), wake func(*Object)) {
	for hit := hits.head; hit != nil; hit = hit.allNext {
		if hit.peer != nil || hit.kind == CollisionWallContact {
			CallObjectCollide(hit.first.Collide, hit.first, hit.peer, unsafe.Pointer(&hit.normal))
			// GAME.EXE 00548770 and 0054877B read the pair after the callback.
			if hit.peer != nil {
				enchant(hit.first, hit.peer)
			}
		}
		if hit.peer == nil && hit.kind == CollisionLavaContact {
			if hit.first.Damage != nil {
				hit.first.CallDamage(nil, nil, 2, object.DamageLava)
			}
			wake(hit.first)
		} else if hit.peer != nil {
			reverse := types.Ptf(-hit.normal.X, -hit.normal.Y)
			CallObjectCollide(hit.peer.Collide, hit.peer, hit.first, unsafe.Pointer(&reverse))
			// 005487D8 reloads the pair for enchantment. 005487E5 and
			// 005487F6 read it again for the wake checks.
			enchant(hit.peer, hit.first)
			if hit.first.Flags().Has(object.FlagAllowOverlap) {
				wake(hit.peer)
			} else if hit.peer.Flags().Has(object.FlagAllowOverlap) {
				wake(hit.first)
			}
		}
	}
}
