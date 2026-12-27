package server

import (
	"math"
	"testing"

	"github.com/opennox/libs/player"
)

func TestQuestPlayerIdentityStore509C30PreservesOriginalPredicates(t *testing.T) {
	var store QuestPlayerIdentityStore
	store.Clear()
	if store.initialized {
		t.Fatal("cleanup initialized an untouched store")
	}

	if !store.Allows("Alice", player.Wizard, 7) {
		t.Fatal("empty store rejected an identity")
	}
	if store.Contains("Alice") {
		t.Fatal("empty store reported a name")
	}

	store.Remember("Alice", player.Wizard, 7)
	store.Remember("Bob", player.Conjurer, math.MaxUint32)

	for _, tc := range []struct {
		name  string
		class player.Class
		id    uint32
		want  bool
	}{
		{name: "Alice", class: player.Wizard, id: 7, want: true},
		{name: "Alice", class: player.Conjurer, id: 7, want: false},
		{name: "Alice", class: player.Wizard, id: 8, want: false},
		{name: "Alice", class: player.Conjurer, id: 8, want: false},
		{name: "Bob", class: player.Conjurer, id: math.MaxUint32, want: true},
		{name: "Carol", class: player.Warrior, id: 0, want: true},
	} {
		if got := store.Allows(tc.name, tc.class, tc.id); got != tc.want {
			t.Fatalf("allows(%q, %v, %d) = %t, want %t", tc.name, tc.class, tc.id, got, tc.want)
		}
	}

	if !store.Contains("Alice") || !store.Contains("Bob") || store.Contains("Carol") {
		t.Fatal("name membership does not match the remembered records")
	}
	store.Clear()
	if !store.initialized {
		t.Fatal("cleanup reset the original one-time initialization state")
	}
	if len(store.entries) != 0 || store.Contains("Alice") || !store.Allows("Alice", player.Conjurer, 8) {
		t.Fatal("cleanup did not leave an initialized empty store")
	}
}

func TestQuestPlayerIdentityStore509C30PreservesPrependOrderAndDuplicates(t *testing.T) {
	var store QuestPlayerIdentityStore
	store.Remember("first", player.Warrior, 1)
	store.Remember("second", player.Wizard, 2)
	store.Remember("first", player.Conjurer, 3)

	store.mu.Lock()
	got := append([]questPlayerIdentity(nil), store.entries...)
	store.mu.Unlock()
	want := []questPlayerIdentity{
		{name: "first", class: player.Conjurer, id: 3},
		{name: "second", class: player.Wizard, id: 2},
		{name: "first", class: player.Warrior, id: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("entry count = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if store.Allows("first", player.Warrior, 1) {
		t.Fatal("a duplicate name with a different identity was not rejected")
	}
}
