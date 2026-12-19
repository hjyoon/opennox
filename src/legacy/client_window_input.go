package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/gui"
)

func NoxInputOnChar(c uint16) {
	lang := GetClient().Strings().Lang()
	if lang != 6 && lang != 8 {
		return
	}
	cli := GetClient().Cli()
	if cli != nil {
		gui.EntryFieldOnChar(cli.GUI.Focused(), c)
	}
}

// FindDeepestWindowAt_46B630 returns the deepest visible tooltip window.
func FindDeepestWindowAt_46B630(root *gui.Window, x, y int) *gui.Window {
	return root.VisibleChildByPos(image.Pt(x, y))
}
