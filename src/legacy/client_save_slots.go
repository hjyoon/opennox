package legacy

import (
	"fmt"
	"path/filepath"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func CountCampaignSaveFiles_4DC550() int {
	dir := datapath.Save()
	_ = ifs.Mkdir(dir)
	hasPlayerFile := func(slot string) bool {
		_, err := ifs.Stat(filepath.Join(dir, slot, common.PlayerFile))
		return err == nil
	}
	count := 0
	if hasPlayerFile(common.SaveAuto) {
		count++
	}
	// The original omits the numbered slot argument to sprintf. Use the
	// portable scan's consecutive slot index for each of the 13 probes.
	for attempt := 0; attempt < 13; attempt++ {
		if hasPlayerFile(fmt.Sprintf(common.SaveFormat, count)) {
			count++
		}
	}
	return count
}
func CountMultiplayerCharacterFiles_4DC630() int {
	return countCharacterSaveFiles(0x02)
}

func countQuestCharacterFiles_4DC7D0() int {
	return countCharacterSaveFiles(0x04)
}

func countCharacterSaveFiles(mode uint32) int {
	count := 0
	for _, path := range SavedCharacterPaths() {
		var preview server.SaveGameInfo
		if ReadPlayerSavePreview_41A000(path, &preview) != 0 && preview.Flags&mode != 0 {
			count++
		}
	}
	return count
}

// SavedCharacterPaths enumerates the player files used by the saved
// character picker and the mode-specific counts.
func SavedCharacterPaths() []string {
	dir := datapath.Save()
	_ = ifs.Mkdir(dir)
	defer ifs.Chdir(datapath.Data())
	return savedCharacterPaths(dir)
}

// CanStartCoopSaveLoad_4DCCB0 guards campaign saving, loading, and Escape.
func CanStartCoopSaveLoad_4DCCB0() int {
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		return 1
	}
	host := GetServer().S().Players.ByInd(server.HostPlayerIndex)
	if host == nil || host.PlayerUnit == nil {
		return 0
	}
	unit := host.PlayerUnit
	if CoopSaveBusy_4DCC90() != 0 || isTimedCoopPauseActive_4139B0() != 0 ||
		gameFrameHook()-*memmap.PtrUint32(0x5D4594, LastCoopLoadFrameOffset_751F50) < 30 ||
		memmap.Uint32(0x5D4594, InGameHUDHiddenOffset_6E0174) != 0 || unit.ObjFlags.Has(object.FlagAirborne) {
		return 0
	}
	return bool2int(int32(CanSaveOrUseCoopExit_4DCC10(unit)) != 0)
}
func Nox_xxx_destroyEveryChatMB_528D60() {
	GetServer().S().DestroyEveryChat528D60()
}
