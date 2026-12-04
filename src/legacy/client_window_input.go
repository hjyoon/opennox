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

// FindDeepestWindowAt_46B630 follows the last child at PE32 +0x190 and the
// previous sibling at +0x184. It returns root when no visible child is hit.
func FindDeepestWindowAt_46B630(root *gui.Window, x, y int) *gui.Window {
	point := image.Pt(int(int32(x)), int(int32(y)))
	window := root
	for window != nil {
		var next *gui.Window
		for child := window.LastChildPtr; child != nil; child = child.Prev() {
			origin, size := child.GlobalPos(), child.Size()
			if point.X >= origin.X && point.X <= origin.X+size.X &&
				point.Y >= origin.Y && point.Y <= origin.Y+size.Y && !child.Flags.IsHidden() {
				next = child
				break
			}
		}
		if next == nil {
			break
		}
		window = next
	}
	return window
}
