package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func spellbookVisible_45CFC0() bool {
	return windowFlags46ADA0(bookWindowStorage.list)&int32(gui.StatusHidden) == 0
}

func spellAllowedInMode_4D7100(id int32) bool {
	return noxflags.HasGame(noxflags.GameModeQuest) || id < 111 || id > 114
}

func SetBookListVisible_45D500(show int) { updateBookVisibility_45D500(int32(show) != 0) }

func updateBookVisibility_45D500(show bool) int32 {
	state := clientBookStateStorage
	if state.openRequested == 0 {
		return 0
	}
	if !show {
		if result := NPCDialogActive_47A260(); result != 0 {
			return int32(result)
		}
	}
	window := bookWindowStorage.list
	if window == nil {
		return -2
	}
	window.SetHidden(!show)
	return 0
}

func DismissBookReward_45D810() {
	state := clientBookStateStorage
	if state.rewardActive == 0 {
		return
	}
	state.rewardActive = 0
	bookDetailStorage.reward.Hide()
	state.rewardStartTick_6D3E0C = 0
	setQuickbarRow(memmap.Int32(0x5D4594, bookRewardSavedQuickbarRowOffset_6D3DE8))
	if noxflags.HasGame(noxflags.GameModeCoop) {
		pauseFXFinishCall57B0A0()
		SetCoopPaused_413A00(0)
	}
}
