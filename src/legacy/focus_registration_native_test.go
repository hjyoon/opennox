package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestFocusRegistrationKeepsReentrantCallbacks(t *testing.T) {
	old := *worldOwnerStorage
	oldFocused := windowFocused
	worldOwnerStorage.focus_primary, worldOwnerStorage.focus_secondary = nil, nil
	worldOwnerStorage.focus_primary_count, worldOwnerStorage.focus_secondary_count = 0, 0
	windowFocused = true
	t.Cleanup(func() {
		sub_42EDC0()
		*worldOwnerStorage = old
		windowFocused = oldFocused
	})

	cfixture.RegisterFocusFixture()
	original := worldOwnerStorage.focus_primary
	SetWindowFocused(false)
	SetWindowFocused(true)
	if got := cfixture.FocusFixtureValues(); got != [4]int{4, 1, 2, 3} {
		t.Fatalf("callback values = %v", got)
	}
	current := worldOwnerStorage.focus_primary
	if (!cgoSafe && original == current) || worldOwnerStorage.focus_primary_count != 3 {
		t.Fatal("callback registration did not replace and extend its array")
	}
	if original != current && alloc.TryFreePtr(original) {
		t.Fatal("the replaced focus array retained its allocation")
	}

	sub_42EDC0()
	if worldOwnerStorage.focus_primary != nil || worldOwnerStorage.focus_secondary != nil || alloc.TryFreePtr(current) {
		t.Fatal("focus shutdown retained its record storage")
	}
}
