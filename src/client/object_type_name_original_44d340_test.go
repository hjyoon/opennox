package client

import (
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestThingNamesMatchOriginalDuplicateLookup_44D340(t *testing.T) {
	types := clientObjTypes{sm: strman.New()}
	types.Nox_things_free_44C580_B()
	t.Cleanup(types.Nox_things_free_44C580_B)
	readType := func(name string) {
		raw := append([]byte{byte(len(name))}, name...)
		raw = append(raw, 0)
		blob, _ := alloc.CloneSlice(raw)
		file := binfile.NewMemFile(unsafe.Pointer(&blob[0]), len(blob))
		defer file.Free()
		if err := types.ReadType(file, nil); err != nil {
			t.Fatal(err)
		}
	}
	names := []string{
		"Beacon", "Bramble", "Birch", "BEACON", "Beryl", "Bison", "Burl", "Bay",
		"Bantam", "Beacon", "!Spec", "!SPEC", "Western", "Braid", "Bait", "Belltower",
	}
	// These are the indices from the original name table at each count.
	// The eighth and ninth entries also cover both original sort paths.
	wantBeacon := map[int]int{3: 1, 4: 4, 8: 4, 9: 4, 10: 10, 12: 10}
	for i, name := range names {
		readType(name)
		if want, ok := wantBeacon[i+1]; ok {
			if got := types.IndByID("beacon"); got != want {
				t.Errorf("beacon after %d types = %d, want %d", i+1, got, want)
			}
		}
	}
	queries := map[string]int{"bEacOn": 4, "Bramble\x00ignored": 2, "BURL": 7, "!spec": 11, "western": 13, "missing": 0}
	var readers sync.WaitGroup
	for query, want := range queries {
		readers.Go(func() {
			if got := types.IndByID(query); got != want {
				t.Errorf("lookup %q = %d, want %d", query, got, want)
			}
		})
	}
	readers.Wait()
	types.Nox_things_free_44C580_B()
	if got := types.IndByID("beacon"); got != 0 {
		t.Errorf("lookup after unloading all types = %d", got)
	}
	readType("Beacon")
	if got := types.IndByID("beacon"); got != 1 {
		t.Errorf("lookup after reloading one type = %d, want 1", got)
	}
}
