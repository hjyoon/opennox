package opennox

import (
	"log/slog"
	"os"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/maps"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var soloAllowMP = os.Getenv("NOX_SOLO_MP") == "true"

func scanMaps(log *slog.Logger) (maps.MapList, error) {
	return maps.Scan(log, datapath.Data(maps.Dir), &maps.ScanOptions{
		Solo: soloAllowMP,
	})
}

func nox_common_scanAllMaps_4D07F0(log *slog.Logger) error {
	nox_common_list_clear_425760(legacy.Get_nox_common_maplist())
	list, err := scanMaps(log)
	if err != nil && len(list) == 0 {
		return err
	}
	for _, m := range list {
		nox_common_scanAddMap(m.Filename)
	}
	return nil
}

func nox_common_scanAddMap(filename string) {
	name := filename
	if len(name) > 9 {
		name = name[:8] // FIXME: can we split by path separator? extension?
	}
	if err := readNamedMapMetadata_4CFE10(name); err != nil {
		gameLog.Println("map list:", err)
		return
	}
	entry, _ := alloc.New(legacy.Nox_map_list_item{})
	legacy.InitMapListEntry_425770(entry)
	alloc.StrCopyZero(entry.Name[:], name)
	entry.Available = 1
	entry.MapModeFlags = memmap.Uint32(0x973F18, legacy.MapMetadataModeFlagsOffset_974DF0)
	entry.MinRecommendedPlayers = memmap.Uint8(0x973F18, legacy.MapMetadataMinPlayersOffset_974DF4)
	entry.MaxRecommendedPlayers = memmap.Uint8(0x973F18, legacy.MapMetadataMaxPlayersOffset_974DF5)
	legacy.Nox_common_maplist_add_4D0760(entry)
}

func nox_xxx_checkHasSoloMaps() bool {
	_, err := ifs.Stat(datapath.Maps("con01a", "con01a.map"))
	return err == nil
}
