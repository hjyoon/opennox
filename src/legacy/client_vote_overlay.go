package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

var voteOverlayRoot *gui.Window
var voteOverlayDrawC unsafe.Pointer

func Sub_4C3390() int {
	icon := Nox_xxx_gLoadImg("VoteInProgress").C()
	*memmap.PtrPtr(0x5D4594, 1321220) = unsafe.Pointer(icon)
	display := clientDisplayStorageNative
	root := GetClient().Cli().GUI.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusImage,
		int(display.width-50), int(display.height/2-100), 50, 50, nil)
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	storeGUIWindowReference(&voteOverlayRoot, root)
	windowFieldImage(root, unsafe.Pointer(icon), 1)
	if root != nil {
		root.SetFunc93(nil)
		if voteOverlayDrawC != nil {
			root.SetDrawC(voteOverlayDrawC)
		} else {
			root.SetDraw(drawClientVoteOverlay)
		}
		root.SetTooltipFunc(nil)
		root.SetHidden(true)
	}
	return 1
}

func drawClientVoteOverlay(win *gui.Window, _ *gui.WindowData) int {
	pos := win.GlobalPos()
	data := win.DrawData()
	off := data.ImagePoint()
	x, y := int32(pos.X)+int32(off.X), int32(pos.Y)+int32(off.Y)
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(data.BgImageHnd), image.Pt(int(x), int(y)))
	return 1
}

func Sub_4C34A0() { destroyClientVoteOverlay() }

func destroyClientVoteOverlay() int32 {
	result := destroyClientWindow(voteOverlayRoot)
	voteOverlayRoot = nil
	return result
}

func Sub_48D4B0(mode int) { setClientVoteOverlayMode(int32(mode)) }

func setClientVoteOverlayMode(mode int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1197304) = uint32(mode)
	return setClientVoteOverlayHidden(mode != 1)
}

func setClientVoteOverlayHidden(hidden bool) int32 {
	if voteOverlayRoot == nil {
		return -2
	}
	voteOverlayRoot.SetHidden(hidden)
	return 0
}

func clearClientVoteOverlay() {
	legacyWords.dword_5d4594_1197332, legacyWords.dword_5d4594_1197336 = 0, 0
}
