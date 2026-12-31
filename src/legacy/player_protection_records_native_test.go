package legacy

import (
	"math"
	"reflect"
	"testing"

	"github.com/opennox/libs/strman"
)

func TestPlayerProtectionNativeRecordLayout56F280(t *testing.T) {
	typ := reflect.TypeFor[playerProtectionRecord]()
	link := reflect.TypeFor[*playerProtectionRecord]()
	if typ.NumField() != 4 || typ.Size() != 8+2*link.Size() {
		t.Fatalf("record has %d fields and size %d", typ.NumField(), typ.Size())
	}
	for i, offset := range []uintptr{0, 4, 8, 8 + link.Size()} {
		field := typ.Field(i)
		want := reflect.TypeFor[uint32]()
		if i >= 2 {
			want = link
		}
		if field.Offset != offset || field.Type != want {
			t.Fatalf("%s at %d (%v), want %d (%v)", field.Name, field.Offset, field.Type, offset, want)
		}
	}
}

func TestPlayerProtectionNativeLifetime56F510(t *testing.T) {
	useLocalizedVariantTestCatalog(t, strman.New())
	count := playerProtectionCount()
	state, saved := playerProtectionState, *count
	playerProtectionState.head, playerProtectionState.tail, *count = nil, nil, 0
	t.Cleanup(func() {
		ClearPlayerProtectionRecords_56F3B0()
		playerProtectionState, *count = state, saved
	})

	const first, second = minimumPlayerProtectionToken, minimumPlayerProtectionToken + 1
	if Nox_xxx_protectionCreateStructForInt_56F280(first, 27) != 1 ||
		Nox_xxx_protectionCreateStructForFloat_56F480(second, -2.25) != 1 {
		t.Fatal("failed to insert both records")
	}
	a, b := findPlayerProtectionRecord_56F590(first), findPlayerProtectionRecord_56F590(second)
	if *count != 2 || a == nil || b == nil || a == b ||
		a.value^playerProtectionState.key != 27 || b.value^playerProtectionState.key != math.Float32bits(-2.25) {
		t.Fatal("integer or float record missing")
	}
	if playerProtectionState.head != b || playerProtectionState.tail != a ||
		b.prev != nil || b.next != a || a.prev != b || a.next != nil {
		t.Fatal("invalid links after insertion")
	}
	token := uint32(first)
	if releasePlayerProtectionToken_56F4F0(&token) != 1 || token != 0 || *count != 1 ||
		findPlayerProtectionRecord_56F590(first) != nil || findPlayerProtectionRecord_56F590(second) != b ||
		playerProtectionState.head != b || playerProtectionState.tail != b || b.prev != nil || b.next != nil {
		t.Fatal("invalid links after removing the tail")
	}
	token = first
	if releasePlayerProtectionToken_56F4F0(&token) != 0 || token != first || *count != 1 {
		t.Fatal("missing record changed the token or list")
	}
	ClearPlayerProtectionRecords_56F3B0()
	if *count != 0 || playerProtectionState.head != nil || playerProtectionState.tail != nil ||
		findPlayerProtectionRecord_56F590(second) != nil {
		t.Fatal("record retained after clear")
	}
}
