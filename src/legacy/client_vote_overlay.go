package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const voteIndicatorModeOffset_6F8A8C = 0x6F8A8C - 0x5D4594 // 0048D4B7 stores the reported mode.

// voteIndicatorWindow_716E94 is stored at 004C33CE.
var voteIndicatorWindow_716E94 *gui.Window

// InitVoteIndicator_4C3390 builds the original HUD indicator at PE32 file offset 0xC3390.
func InitVoteIndicator_4C3390() int {
	// GAME.EXE 004C339A stores the image handle at 00716E98.
	root := clientStatusIcon(&voteIndicatorWindow_716E94, "VoteInProgress", -100, drawVoteIndicator_4C3410)
	root.Hide()
	return 1
}

func drawVoteIndicator_4C3410(win *gui.Window, _ *gui.WindowData) int {
	drawStatusImage(win, statusIconImagePosition(win))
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

func readVoteIndicatorMode_48D4E0() int32 {
	return int32(memmap.Uint32(0x5D4594, voteIndicatorModeOffset_6F8A8C))
}

func setVoteIndicatorHidden_4C3460(hidden bool) int32 {
	return setStatusHidden(voteIndicatorWindow_716E94, hidden)
}

func resetClientQuestVoteChoice_48D4A0() {
	legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC = 0, 0
}
