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

const CampaignSaveSlotCount = 14

// CampaignSlotName maps the same row to the same path for startup, preview and save.
func CampaignSlotName(row int) string {
	if row == 0 {
		return common.SaveAuto
	}
	return fmt.Sprintf(common.SaveFormat, row)
}

func CountCampaignSaveFiles_4DC550() int {
	dir := datapath.Save()
	_ = ifs.Mkdir(dir)
	count := 0
	// GAME.EXE omits the numbered argument to sprintf. Probe each visible
	// row once so an empty slot cannot hide a later save (Q517).
	for row := range CampaignSaveSlotCount {
		if _, err := ifs.Stat(filepath.Join(dir, CampaignSlotName(row), common.PlayerFile)); err == nil {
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
