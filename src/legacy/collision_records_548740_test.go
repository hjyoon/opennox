package legacy

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestCollisionRecordsReloadPairAndNormal_548740(t *testing.T) {
	handles.InitHigh()
	t.Cleanup(handles.Release)
	previous := game5Collisions
	previousEnchant := Nox_xxx_collide_4FDF90
	buckets := memmap.PtrT[[256]uint32](0x5D4594, collisionBucketsOffset_83462C)
	previousBuckets, previousHead := *buckets, legacyWords.collisionRecordHeadPE32_834A2C
	game5Collisions.allocator, game5Collisions.owners = nil, nil
	Nox_xxx_allocHitArray_5486D0()
	t.Cleanup(func() {
		alloc.AsClass(game5Collisions.allocator).Free()
		game5Collisions, Nox_xxx_collide_4FDF90 = previous, previousEnchant
		*buckets, legacyWords.collisionRecordHeadPE32_834A2C = previousBuckets, previousHead
	})

	first, second := &server.Object{NetCode: 255}, &server.Object{NetCode: 2}
	replacement, newFirst := &server.Object{NetCode: 10}, &server.Object{NetCode: 11}
	type dispatch struct {
		kind          string
		first, second *server.Object
		normal        types.Pointf
	}
	var trace []dispatch
	callback := unsafe.Pointer(new(byte))
	server.RegisterObjectCollideGo(fmt.Sprintf("test collision record %p", callback), callback,
		func(a, b *server.Object, data unsafe.Pointer) {
			normal := (*types.Pointf)(data)
			trace = append(trace, dispatch{"collision", a, b, *normal})
			if a == first && b == second {
				game5Collisions.head.peer = replacement
				*normal = types.Ptf(7, -9)
			} else if a == replacement {
				game5Collisions.head.first = newFirst
			}
		}, 0)
	first.Collide, second.Collide, replacement.Collide = callback, callback, callback
	Nox_xxx_collide_4FDF90 = func(a, b *server.Object) {
		trace = append(trace, dispatch{"enchantment", a, b, types.Pointf{}})
	}

	normal := types.Ptf(3, 4)
	addPairCollision(first, second, normal)
	// 00548630 checks the reversed pair before accessing the new normal.
	addCollisionRecord_548630(second, first, collisionWallContact, nil)
	Nox_xxx_collide_548740()
	want := []dispatch{
		{"collision", first, second, normal},
		{"enchantment", first, replacement, types.Pointf{}},
		{"collision", replacement, first, types.Ptf(-7, 9)},
		{"enchantment", replacement, newFirst, types.Pointf{}},
	}
	if !slices.Equal(trace, want) {
		t.Fatalf("pair dispatch = %+v, want %+v", trace, want)
	}

	trace = nil
	Nox_xxx_allocHitArray_5486D0()
	addWallCollision(first, normal)
	addCollisionFromABI_548630(first, 3, &normal) // Preserve the Go guard for unused small contact words.
	Nox_xxx_collide_548740()
	if !slices.Equal(trace, []dispatch{{"collision", first, nil, normal}}) {
		t.Fatalf("wall dispatch = %+v", trace)
	}
}
