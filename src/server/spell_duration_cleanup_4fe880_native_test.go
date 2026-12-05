package server

import (
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSpellDurationCleanupNative4FE880PreservesAllocatorIdentityAndOrder(t *testing.T) {
	class := new(alloc.Class)
	allocator := alloc.ClassT[DurSpell]{Class: class}
	var events []string

	spellDurationCleanupNative4FE880(spellDurationCleanupNativeDeps4FE880{
		loadAllocator: func() alloc.ClassT[DurSpell] {
			events = append(events, "load-allocator")
			return allocator
		},
		freeAllocator: func(value alloc.ClassT[DurSpell]) {
			events = append(events, "free-allocator")
			if value.Class != class {
				t.Fatalf("allocator pointer = %p, want exact %p", value.Class, class)
			}
		},
		clearList: func() {
			events = append(events, "clear-list")
		},
	})

	want := []string{"load-allocator", "free-allocator", "clear-list"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
}

func TestSpellFreeDurations4FE880NativeStateEffects(t *testing.T) {
	var spells SpellsDuration
	if got := spells.SpellCreateDurations4FE850(); got != 1 {
		t.Fatalf("allocator result = %d, want canonical 1", got)
	}
	record := spells.NewRaw()
	if record == nil {
		t.Fatal("native allocation returned nil")
	}
	spells.ListHead_753954 = record
	class := spells.recordPool_753950.Class

	spells.SpellFreeDurations4FE880()

	if spells.recordPool_753950.Class != class {
		t.Fatalf("allocator handle = %p, want preserved stale handle %p", spells.recordPool_753950.Class, class)
	}
	if spells.ListHead_753954 != nil {
		t.Fatalf("duration list = %p, want nil", spells.ListHead_753954)
	}
	if spells.lastIssuedID_753958 != 1 {
		t.Fatalf("last duration ID = %d, want preserved 1", spells.lastIssuedID_753958)
	}
}

func TestSpellFreeDurations4FE880NativeNilAllocator(t *testing.T) {
	spells := SpellsDuration{
		ListHead_753954:     &DurSpell{ID: 0x1234},
		lastIssuedID_753958: 0xabcd,
	}
	spells.SpellFreeDurations4FE880()
	if spells.recordPool_753950.Class != nil || spells.ListHead_753954 != nil || spells.lastIssuedID_753958 != 0xabcd {
		t.Fatalf(
			"allocator/list/lastID = (%p, %p, %#x), want (nil, nil, %#x)",
			spells.recordPool_753950.Class, spells.ListHead_753954, spells.lastIssuedID_753958, uint16(0xabcd),
		)
	}
}
