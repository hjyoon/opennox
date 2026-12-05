package legacy

import (
	"math"
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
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
	if got := store.drain(); !reflect.DeepEqual(got, []pendingMapOwnershipRecord{{1, 2}, {3, 4}}) {
		t.Fatalf("take = %#v", got)
	}
	if got := store.drain(); len(got) != 0 {
		t.Fatalf("second take returned %d records", len(got))
	}
	if !store.enqueue_516F90(5, 6) {
		t.Fatal("take unexpectedly deactivated the store")
	}
	store.clear_516F30()
	if got := store.drain(); len(got) != 0 {
		t.Fatalf("clear left %d records", len(got))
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
	entries := queue.drain()
	if len(entries) != 512 || entries[511].ownedScriptID != 511 {
		t.Fatalf("expected the original 512 records, got %d", len(entries))
	}
	if !queue.enqueue_516F90(1000, 513) {
		t.Fatal("new load could not reuse the queue")
	}
}

func TestPendingOwnerCResult516F90(t *testing.T) {
	store := &pendingMapOwnership_81B17C
	store.Lock()
	active, entries := store.active, store.entries
	store.active, store.entries = false, nil
	store.Unlock()
	t.Cleanup(func() {
		store.Lock()
		store.active, store.entries = active, entries
		store.Unlock()
	})

	const owner, owned = math.MaxInt32, math.MinInt32
	if got := cfixture.PendingOwnerCResult516F90(owner, owned); got != 0 {
		t.Fatalf("uninitialized store result = %#x, want 0", got)
	}
	store.initialize_516EE0()
	if got := cfixture.PendingOwnerCResult516F90(owner, owned); got != 1 {
		t.Fatalf("queued store result = %#x, want 1", got)
	}
	want := []pendingMapOwnershipRecord{{ownerScriptID: owner, ownedScriptID: owned}}
	if got := store.drain(); !reflect.DeepEqual(got, want) {
		t.Fatalf("queued records = %+v, want %+v", got, want)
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
	var got [][2]int32
	resolvePendingMapOwnership_516FC0(entries, func(id int32) *server.Object {
		return objects[id]
	}, func(owner, owned *server.Object) {
		got = append(got, [2]int32{owner.ScriptIDVal, owned.ScriptIDVal})
	})
	want := [][2]int32{{3, 4}, {1, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("resolved ownership = %v, want %v", got, want)
	}
}
