package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	voteIndicatorImageOffset_716E98 = 0x716E98 - 0x5D4594 // GAME.EXE 004C339A stores the VoteInProgress image.
	voteIndicatorModeOffset_6F8A8C  = 0x6F8A8C - 0x5D4594 // 0048D4B7 stores the reported mode.
)

// voteIndicatorWindow_716E94 is stored at 004C33CE.
var voteIndicatorWindow_716E94 *gui.Window
var voteIndicatorDrawProcC_4C3410 unsafe.Pointer

// InitVoteIndicator_4C3390 builds the original HUD indicator at PE32 file offset 0xC3390.
func InitVoteIndicator_4C3390() int {
	icon := Nox_xxx_gLoadImg("VoteInProgress").C()
	*memmap.PtrPtr(0x5D4594, voteIndicatorImageOffset_716E98) = unsafe.Pointer(icon)
	display := clientDisplayStorageNative
	root := GetClient().Cli().GUI.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusImage,
		int(display.width-50), int(display.height/2-100), 50, 50, nil)
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasCenter)
	storeGUIWindowReference(&voteIndicatorWindow_716E94, root)
	windowFieldImage(root, unsafe.Pointer(icon), 1)
	if root != nil {
		root.SetInputProc(nil)
		if voteIndicatorDrawProcC_4C3410 != nil {
			root.SetDrawC(voteIndicatorDrawProcC_4C3410)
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

func DestroyVoteIndicator_4C34A0() { destroyVoteIndicator_4C34A0() }

func destroyVoteIndicator_4C34A0() int32 {
	result := destroyClientWindow(voteIndicatorWindow_716E94)
	voteIndicatorWindow_716E94 = nil
	return result
}

func SetVoteIndicatorMode_48D4B0(mode int) { applyVoteIndicatorMode_48D4B0(int32(mode)) }

func applyVoteIndicatorMode_48D4B0(mode int32) int32 {
	*memmap.PtrUint32(0x5D4594, voteIndicatorModeOffset_6F8A8C) = uint32(mode)
	return setVoteIndicatorHidden_4C3460(mode != server.VoteIndicatorShown)
}

func setVoteIndicatorHidden_4C3460(hidden bool) int32 {
	if voteIndicatorWindow_716E94 == nil {
		return -2
	}
	voteIndicatorWindow_716E94.SetHidden(hidden)
	return 0
}

func resetClientQuestVoteChoice_48D4A0() {
	legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC = 0, 0
}
