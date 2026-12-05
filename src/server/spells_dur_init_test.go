package server

import "testing"

func TestSpellsDurationInitAllocatesNativeRecords(t *testing.T) {
	var spells SpellsDuration
	if !spells.Init() {
		t.Fatal("Init returned false")
	}
	defer spells.Free()

	first := spells.NewRaw()
	second := spells.NewRaw()
	if first == nil || second == nil {
		t.Fatalf("allocated records = (%p, %p), want two non-nil records", first, second)
	}
	if first.ID != 1 || second.ID != 2 {
		t.Fatalf("allocated IDs = (%d, %d), want (1, 2)", first.ID, second.ID)
	}
}

func TestSpellsDurationFreeClearsListAfterAllocator(t *testing.T) {
	var spells SpellsDuration
	if !spells.Init() {
		t.Fatal("Init returned false")
	}
	record := spells.NewRaw()
	if record == nil {
		t.Fatal("NewRaw returned nil")
	}
	spells.ListHead_753954 = record
	allocator := spells.recordPool_753950.Class
	lastID := spells.lastIssuedID_753958

	spells.Free()

	if spells.ListHead_753954 != nil {
		t.Fatalf("list = %p, want nil", spells.ListHead_753954)
	}
	if spells.recordPool_753950.Class != allocator {
		t.Fatalf("allocator global changed from %p to %p", allocator, spells.recordPool_753950.Class)
	}
	if spells.lastIssuedID_753958 != lastID {
		t.Fatalf("last ID = %d, want preserved %d", spells.lastIssuedID_753958, lastID)
	}
}
