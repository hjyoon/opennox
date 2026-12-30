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
	"github.com/opennox/opennox/v1/legacy/common/alloc"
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
func Nox_client_countPlayerFiles02_4DC630() int {
	root := datapath.Data()
	dir := filepath.Join(root, "Save")
	_ = ifs.Mkdir(dir)
	_ = ifs.Chdir(dir)
	defer ifs.Chdir(root)

	var entry WIN32_FIND_DATAA
	search := FindFirstFileA(alloc.InternCString("*.plr"), &entry)
	if search == invalidFindFileHandle {
		return 0
	}
	defer FindClose(search)

	var info server.SaveGameInfo
	var count int
	for {
		if entry.FileAttributes&0x10 == 0 {
			name := alloc.GoStringS(entry.cFileName[:])
			ReadPlayerSavePreview_41A000(root+"\\Save\\"+name, &info)
			if info.Flags&2 != 0 {
				count++
			}
		}
		if FindNextFileA(search, &entry) == 0 {
			return count
		}
	}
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
