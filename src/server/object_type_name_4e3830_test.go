package server

import (
	"log/slog"
	"testing"
)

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
