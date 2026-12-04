package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// voteIndicatorWindow_716E94 is stored at 004C33CE.
var voteIndicatorWindow_716E94 *gui.Window
var voteOverlayDrawC unsafe.Pointer

func InitVoteIndicator_4C3390() int {
	icon := Nox_xxx_gLoadImg("VoteInProgress").C()
	*memmap.PtrPtr(0x5D4594, 1321220) = unsafe.Pointer(icon)
	display := clientDisplayStorageNative
	root := GetClient().Cli().GUI.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusImage,
		int(display.width-50), int(display.height/2-100), 50, 50, nil)
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	storeGUIWindowReference(&voteIndicatorWindow_716E94, root)
	windowFieldImage(root, unsafe.Pointer(icon), 1)
	if root != nil {
		root.SetInputProc(nil)
		if voteOverlayDrawC != nil {
			root.SetDrawC(voteOverlayDrawC)
		} else {
			root.SetDraw(drawVoteIndicator_4C3410)
		}
		root.SetTooltipFunc(nil)
		root.SetHidden(true)
	}
	return 1
}

func drawVoteIndicator_4C3410(win *gui.Window, _ *gui.WindowData) int {
	pos := win.GlobalPos()
	data := win.DrawData()
	off := data.ImagePoint()
	x, y := int32(pos.X)+int32(off.X), int32(pos.Y)+int32(off.Y)
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(data.BgImageHnd), image.Pt(int(x), int(y)))
	return 1
}

func DestroyVoteIndicator_4C34A0() { destroyClientVoteOverlay() }

func destroyClientVoteOverlay() int32 {
	result := destroyClientWindow(voteIndicatorWindow_716E94)
	voteIndicatorWindow_716E94 = nil
	return result
}

func SetVoteIndicatorMode_48D4B0(mode int) { setClientVoteOverlayMode(int32(mode)) }

func setClientVoteOverlayMode(mode int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1197304) = uint32(mode) // 006F8A8C, written at 0048D4B7.
	return setClientVoteOverlayHidden(mode != 1)
}

func setClientVoteOverlayHidden(hidden bool) int32 {
	if voteIndicatorWindow_716E94 == nil {
		return -2
	}
	voteIndicatorWindow_716E94.SetHidden(hidden)
	return 0
}

func resetClientQuestVoteChoice_48D4A0() {
	legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC = 0, 0
}
