package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestInGameOptionsOrBindingsVisible4AE3D0(t *testing.T) {
	windows := gui.NewHigh(nil)
	previousOptions := inGameOptionsWindows.root
	previousBindings := gameInputWindow_716EA0
	t.Cleanup(func() {
		inGameOptionsWindows.root = previousOptions
		gameInputWindow_716EA0 = previousBindings
		windows.DestroyAll()
	})
	visible := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	hidden := windows.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 10, 10, nil)
	for _, tc := range []struct {
		name     string
		options  *gui.Window
		bindings *gui.Window
		visible  bool
	}{
		{"both absent", nil, nil, false},
		{"hidden options with absent bindings", hidden, nil, false},
		{"absent options with hidden bindings", nil, hidden, false},
		{"both hidden", hidden, hidden, false},
		{"only options visible", visible, nil, true},
		{"only bindings visible", nil, visible, true},
		{"hidden options with visible bindings", hidden, visible, true},
		{"visible options with hidden bindings", visible, hidden, true},
		{"both visible", visible, visible, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inGameOptionsWindows.root = tc.options
			gameInputWindow_716EA0 = tc.bindings
			if got := inGameOptionsOrBindingsVisible_4AE3D0(); got != tc.visible {
				t.Fatalf("visibility = %t, want %t", got, tc.visible)
			}
		})
	}
}
