package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestQuitMenuStateVisibility446360(t *testing.T) {
	old := escapeMenuWindow_69DF34
	t.Cleanup(func() { escapeMenuWindow_69DF34 = old })

	for _, cell := range []struct {
		window *gui.Window
		want   int
	}{
		{nil, 0},
		{&gui.Window{Flags: 0x10}, 0},
		{&gui.Window{Flags: 0x40000000}, 1},
		{&gui.Window{Flags: 0x40000010}, 0},
	} {
		SetEscapeMenuWindow_69DF34(cell.window)
		if got := EscapeMenuVisible_446360(); got != cell.want {
			t.Fatalf("quit menu state = %d, want %d", got, cell.want)
		}
	}
}
