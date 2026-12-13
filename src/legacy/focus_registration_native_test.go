//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestFocusRegistrationKeepsReentrantCallbacks(t *testing.T) {
	old := *worldOwnerStorage
	oldFocused := windowFocused
	worldOwnerStorage.focusGainCallbacks_68C73C, worldOwnerStorage.focusLossCallbacks_68C740 = nil, nil
	worldOwnerStorage.focusGainCallbackCount_68C744, worldOwnerStorage.focusLossCallbackCount_68C748 = 0, 0
	windowFocused = true
	t.Cleanup(func() {
		sub_42EDC0()
		*worldOwnerStorage = old
		windowFocused = oldFocused
	})

	cfixture.RegisterFocusFixture()
	original := worldOwnerStorage.focusGainCallbacks_68C73C
	SetWindowFocused(false)
	SetWindowFocused(true)
	if got := cfixture.FocusFixtureValues(); got != [4]int{4, 1, 2, 3} {
		t.Fatalf("callback values = %v", got)
	}
	current := worldOwnerStorage.focusGainCallbacks_68C73C
	if (!cgoSafe && original == current) || worldOwnerStorage.focusGainCallbackCount_68C744 != 3 {
		t.Fatal("callback registration did not replace and extend its array")
	}
	if original != current && alloc.TryFreePtr(original) {
		t.Fatal("the replaced focus array retained its allocation")
	}

	sub_42EDC0()
	if worldOwnerStorage.focusGainCallbacks_68C73C != nil || worldOwnerStorage.focusLossCallbacks_68C740 != nil || alloc.TryFreePtr(current) {
		t.Fatal("focus shutdown retained its record storage")
	}
}
