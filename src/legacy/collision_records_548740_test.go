package legacy

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func initCollisionRecordsFixture(t *testing.T) {
	t.Helper()
	previous := game5Collisions
	buckets := memmap.PtrT[[256]uint32](0x5D4594, collisionBucketsOffset_83462C)
	previousBuckets, previousHead := *buckets, legacyWords.collisionRecordHeadPE32_834A2C
	game5Collisions = collisionRecordPool{}
	Nox_xxx_allocHitArray_5486D0()
	t.Cleanup(func() {
		game5Collisions = previous
		*buckets, legacyWords.collisionRecordHeadPE32_834A2C = previousBuckets, previousHead
	})
}

func TestCollisionRecordsReuseOriginalCapacity_5486D0(t *testing.T) {
	initCollisionRecordsFixture(t)
	const capacity = 1024
	objects := make([]server.Object, capacity+1)
	for i := range objects {
		objects[i].NetCode = uint32(i + 1)
		addWallCollision(&objects[i], types.Ptf(1, -1))
	}
	record := game5Collisions.head
	for i := capacity - 1; i >= 0; i-- {
		if record == nil || record.first != &objects[i] {
			t.Fatalf("collision record after filling pool has wrong object at index %d", i)
		}
		record = record.allNext
	}
	if record != nil {
		t.Fatal("collision pool allowed more than 1024 records")
	}

	Nox_xxx_allocHitArray_5486D0()
	addWallCollision(&objects[capacity], types.Pointf{})
	addWallCollision(&objects[0], types.Pointf{})
	record = game5Collisions.head
	if record == nil || record.first != &objects[0] || record.allNext == nil ||
		record.allNext.first != &objects[capacity] || record.allNext.allNext != nil {
		t.Fatal("reset collision pool did not accept both new records")
	}
}

func TestCollisionRecordsReloadPairAndNormal_548740(t *testing.T) {
	handles.InitHigh()
	t.Cleanup(handles.Release)
	initCollisionRecordsFixture(t)
	previousEnchant := Nox_xxx_collide_4FDF90
	t.Cleanup(func() { Nox_xxx_collide_4FDF90 = previousEnchant })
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
