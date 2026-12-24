package server

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestCollisionRecordsReuseOriginalCapacity_5486D0(t *testing.T) {
	var hits CollisionHits548630
	hits.Reset_5486D0()
	const capacity = 1024
	objects := make([]Object, capacity+1)
	for i := range objects {
		objects[i].NetCode = uint32(i + 1)
		hits.AddWall(&objects[i], types.Ptf(1, -1))
	}
	record := hits.head
	for i := capacity - 1; i >= 0; i-- {
		if record == nil || record.first != &objects[i] {
			t.Fatalf("collision record after filling pool has wrong object at index %d", i)
		}
		record = record.allNext
	}
	if record != nil {
		t.Fatal("collision pool allowed more than 1024 records")
	}

	hits.Reset_5486D0()
	hits.AddWall(&objects[capacity], types.Pointf{})
	hits.AddWall(&objects[0], types.Pointf{})
	record = hits.head
	if record == nil || record.first != &objects[0] || record.allNext == nil ||
		record.allNext.first != &objects[capacity] || record.allNext.allNext != nil {
		t.Fatal("reset collision pool did not accept both new records")
	}
}

func TestCollisionRecordsReloadPairAndNormal_548740(t *testing.T) {
	handles.InitHigh()
	t.Cleanup(handles.Release)
	var hits CollisionHits548630
	hits.Reset_5486D0()
	first, second := &Object{NetCode: 255}, &Object{NetCode: 2}
	replacement, newFirst := &Object{NetCode: 10}, &Object{NetCode: 11}
	type dispatch struct {
		kind          string
		first, second *Object
		normal        types.Pointf
	}
	var trace []dispatch
	callback := unsafe.Pointer(new(byte))
	RegisterObjectCollideGo(fmt.Sprintf("test collision record %p", callback), callback,
		func(a, b *Object, data unsafe.Pointer) {
			normal := (*types.Pointf)(data)
			trace = append(trace, dispatch{"collision", a, b, *normal})
			if a == first && b == second {
				hits.head.peer = replacement
				*normal = types.Ptf(7, -9)
			} else if a == replacement {
				hits.head.first = newFirst
			}
		}, 0)
	first.Collide, second.Collide, replacement.Collide = callback, callback, callback
	enchant := func(a, b *Object) {
		trace = append(trace, dispatch{"enchantment", a, b, types.Pointf{}})
	}

	wake := func(obj *Object) { t.Errorf("unexpected collision wake for %p", obj) }
	normal := types.Ptf(3, 4)
	hits.AddPair(first, second, normal)
	// 00548630 checks the reversed pair before accessing the new normal.
	hits.Add_548630(second, first, CollisionWallContact, nil)
	hits.Resolve_548740(enchant, wake)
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
	hits.Reset_5486D0()
	hits.AddWall(first, normal)
	hits.Add_548630(first, nil, 3, &normal) // Preserve the Go guard for unused small contact words.
	hits.Resolve_548740(enchant, wake)
	if !slices.Equal(trace, []dispatch{{"collision", first, nil, normal}}) {
		t.Fatalf("wall dispatch = %+v", trace)
	}
}
