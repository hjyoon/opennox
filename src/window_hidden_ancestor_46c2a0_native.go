package opennox

import "github.com/opennox/opennox/v1/client/gui"

// GAME.EXE 0046C2A0 (PE32 file offset 0x6C2A0) tests whether the window is
// absent or hidden by its own flags or an ancestor's flags.
//
//go:noinline
func windowOrAncestorHidden_46C2A0(win *gui.Window) int32 {
	return windowHiddenAncestor46C2A0(win, windowHiddenAncestorHooks46C2A0[*gui.Window]{
		loadFlagsLowByte: func(win *gui.Window) uint8 {
			return uint8(win.Flags)
		},
		loadParent: func(win *gui.Window) *gui.Window {
			return win.Parent()
		},
	})
}
