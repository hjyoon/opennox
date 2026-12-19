package legacy

import (
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestPendingOwnStore516EE0Lifecycle(t *testing.T) {
	var store pendingMapOwnershipQueue
	if store.enqueue_516F90(1, 2) {
		t.Fatal("add succeeded before allocator initialization")
	}
	if !store.initialize_516EE0() || !store.enqueue_516F90(1, 2) || !store.enqueue_516F90(3, 4) {
		t.Fatal("initialized store rejected a pending ownership record")
	}
	if !reflect.DeepEqual(store.entries, []pendingMapOwnershipRecord{{1, 2}, {3, 4}}) {
		t.Fatalf("queue = %#v", store.entries)
	}
	store.resolve_516FC0(func(int32) *server.Object { return nil }, nil)
	if len(store.entries) != 0 {
		t.Fatalf("resolution left %d records", len(store.entries))
	}
	if !store.enqueue_516F90(5, 6) {
		t.Fatal("resolution unexpectedly deactivated the store")
	}
	store.clear_516F30()
	if len(store.entries) != 0 {
		t.Fatalf("clear left %d records", len(store.entries))
	}
	if got := store.release_516F10(); got != 0 {
		t.Fatalf("free = %d, want 0", got)
	}
	if store.enqueue_516F90(7, 8) {
		t.Fatal("add succeeded after allocator teardown")
	}
}

func TestPendingMapOwnershipCapacity_516EE0(t *testing.T) {
	var queue pendingMapOwnershipQueue
	queue.initialize_516EE0()
	for index := range 512 {
		if !queue.enqueue_516F90(1000, int32(index)) {
			t.Fatalf("record %d rejected", index+1)
		}
	}
	if queue.enqueue_516F90(1000, 512) {
		t.Fatal("record 513 accepted")
	}
	if len(queue.entries) != 512 || queue.entries[511].ownedScriptID != 511 {
		t.Fatalf("expected the original 512 records, got %d", len(queue.entries))
	}
	queue.resolve_516FC0(func(int32) *server.Object { return nil }, nil)
	if !queue.enqueue_516F90(1000, 513) {
		t.Fatal("new load could not reuse the queue")
	}
}

func TestResolvePendingOwns516FC0PreservesLIFOAndSkipsMissing(t *testing.T) {
	objects := map[int32]*server.Object{
		1: {ScriptIDVal: 1},
		2: {ScriptIDVal: 2},
		3: {ScriptIDVal: 3},
		4: {ScriptIDVal: 4},
	}
	entries := []pendingMapOwnershipRecord{
		{ownerScriptID: 1, ownedScriptID: 2},
		{ownerScriptID: 99, ownedScriptID: 2},
		{ownerScriptID: 3, ownedScriptID: 4},
		{ownerScriptID: 1, ownedScriptID: 98},
	}
	var queue pendingMapOwnershipQueue
	queue.initialize_516EE0()
	for _, record := range entries {
		queue.enqueue_516F90(record.ownerScriptID, record.ownedScriptID)
	}
	var got [][2]int32
	queue.resolve_516FC0(func(id int32) *server.Object {
		return objects[id]
	}, func(owner, owned *server.Object) {
		got = append(got, [2]int32{owner.ScriptIDVal, owned.ScriptIDVal})
	})
	want := [][2]int32{{3, 4}, {1, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("resolved ownership = %v, want %v", got, want)
	}
}

func TestPendingMapOwnershipResolutionRetainsNewLoad(t *testing.T) {
	var queue pendingMapOwnershipQueue
	queue.initialize_516EE0()
	queue.enqueue_516F90(1, 2)
	lookup := func(id int32) *server.Object { return &server.Object{ScriptIDVal: id} }
	var got [][2]int32
	record := func(owner, object *server.Object) {
		got = append(got, [2]int32{owner.ScriptIDVal, object.ScriptIDVal})
	}
	queue.resolve_516FC0(lookup, func(_, _ *server.Object) {
		queue.initialize_516EE0()
		queue.enqueue_516F90(3, 4)
		queue.resolve_516FC0(lookup, record)
		queue.enqueue_516F90(5, 6)
	})
	queue.resolve_516FC0(lookup, record)
	if !reflect.DeepEqual(got, [][2]int32{{3, 4}, {5, 6}}) {
		t.Fatalf("resolved ownership for new load = %v", got)
	}
}
