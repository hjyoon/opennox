//go:build cgo

package legacy

import (
	"math"
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestPendingOwnerCResult516F90(t *testing.T) {
	store := &pendingMapOwnership_81B17C
	store.Lock()
	active, entries, generation, resolving := store.active, store.entries, store.generation, store.resolving
	store.resetLocked()
	store.active = false
	store.Unlock()
	t.Cleanup(func() {
		store.Lock()
		store.active, store.entries, store.generation, store.resolving = active, entries, generation, resolving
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
	store.Lock()
	got := append([]pendingMapOwnershipRecord(nil), store.entries...)
	store.Unlock()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("queued records = %+v, want %+v", got, want)
	}
}
