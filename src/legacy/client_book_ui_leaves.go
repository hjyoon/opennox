package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_45D500(show int) { updateBookVisibility(int32(show) != 0) }

func updateBookVisibility(show bool) int32 {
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

func Sub_45D810() {
	state := clientBookStateStorage
	if state.rewardActive == 0 {
		return
	}
	state.rewardActive = 0
	bookDetailStorage.reward.Hide()
	state.rewardStartFrame = 0
	setQuickbarRow(memmap.Int32(0x5D4594, 1046612))
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		pauseFXFinishCall57B0A0()
		SetCoopPaused_413A00(0)
	}
}
