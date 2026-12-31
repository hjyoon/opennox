package server

import (
	"log/slog"
	"testing"
)

func TestObjectTypeByIndex4E3B70(t *testing.T) {
	// Leave a real entry under the reserved ID so this check is independent
	// of the slice bounds check.
	types := &serverObjTypes{byInd: make([]*ObjectType, 1<<16)}
	types.byInd[0], types.byInd[1], types.byInd[0xffff] = new(ObjectType), new(ObjectType), new(ObjectType)
	for _, index := range []int{0, 1, 2, 0xfffe} {
		if got := types.ByInd(index); got != types.byInd[index] {
			t.Fatalf("index %d = %p, want %p", index, got, types.byInd[index])
		}
	}
	for _, index := range []int{-1, 0xffff, len(types.byInd)} {
		if got := types.ByInd(index); got != nil {
			t.Fatalf("index %d returned %p", index, got)
		}
	}
}

func TestObjectTypeByIDUsesNativeDuplicateOrder(t *testing.T) {
	var definitions serverObjTypes
	definitions.init(slog.Default())
	definitions.Free()
	t.Cleanup(definitions.Free)
	add := func(name string) {
		t.Helper()
		record := append(objectTypeRecordText(name), 0)
		if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Alpha", "9Elm", "alpha", "Aardvark", "!X", "9eLM", "Abee"} {
		add(name)
	}
	assertMatch := func(query string, index int) {
		t.Helper()
		if got := definitions.IndByID(query); got != index {
			t.Fatalf("lookup %q = %d, want %d", query, got, index)
		}
		if got := definitions.ByID(query); got != definitions.ByInd(index) {
			t.Fatalf("lookup %q = %v, want archive type at %d", query, got, index)
		}
	}
	// GAME.EXE 004E3830 selects a different Alpha after Argus is added
	// to the same bucket, even though its name is unique.
	assertMatch("aLpHa\x00suffix", 1)
	add("Argus")
	assertMatch("ALPHA", 3)
	assertMatch("9elm", 2)
	assertMatch("Argus", 8)
	assertMatch("MissingType", 0)
	definitions.Free()
	add("Alpha")
	assertMatch("alpha", 1)
}
