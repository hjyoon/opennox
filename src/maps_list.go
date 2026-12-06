package opennox

import (
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/maps"

	"github.com/opennox/opennox/v1/legacy"
)

var allowSoloMapsInMultiplayer = os.Getenv("NOX_SOLO_MP") == "true"

func scanMaps(log *slog.Logger) (maps.MapList, error) {
	return maps.Scan(log, datapath.Data(maps.Dir), &maps.ScanOptions{
		Solo: allowSoloMapsInMultiplayer,
	})
}

// scanMapCatalog_4D07F0 builds the in-game list from the immediate map
// directories. GAME.EXE PE32 file offset 0xD07F0.
func scanMapCatalog_4D07F0(log *slog.Logger) error {
	legacy.FreeMapList_4D0970()
	mapDirectory, err := ifs.Open(datapath.Maps())
	if err != nil {
		return err
	}
	defer mapDirectory.Close()
	hasMapEntries := false
	for {
		entries, readErr := mapDirectory.ReadDir(100)
		for _, entry := range entries {
			if isMapCatalogDirectory_4D0825(entry, allowSoloMapsInMultiplayer) &&
				addMapDirectoryToCatalog_4D08B8(log, entry.Name()) {
				hasMapEntries = true
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			if hasMapEntries {
				return nil
			}
			return readErr
		}
	}
}

// isMapCatalogDirectory_4D0825 recognizes the three stock campaign prefixes
// followed by an ASCII digit. GAME.EXE PE32 file offset 0xD0825.
func isMapCatalogDirectory_4D0825(entry os.DirEntry, allowSoloMaps bool) bool {
	name := entry.Name()
	if !entry.IsDir() || name == "." || name == ".." {
		return false
	}
	if allowSoloMaps || len(name) < 4 || name[3] < '0' || name[3] > '9' {
		return true
	}
	prefix := name[:3]
	return !strings.EqualFold(prefix, maps.SoloPrefixWar) &&
		!strings.EqualFold(prefix, maps.SoloPrefixWiz) &&
		!strings.EqualFold(prefix, maps.SoloPrefixCon)
}

// addMapDirectoryToCatalog_4D08B8 reads MapInfo using the first eight bytes
// of the directory name. GAME.EXE PE32 file offset 0xD08B8.
func addMapDirectoryToCatalog_4D08B8(log *slog.Logger, directoryName string) bool {
	mapName := directoryName[:min(len(directoryName), 8)]
	if err := readNamedMapMetadata_4CFE10(mapName); err != nil {
		if !os.IsNotExist(err) {
			log.Warn("invalid map file", "name", mapName, "err", err)
		}
		return false
	}
	legacy.AddLoadedMapToCatalog_4D08DF(mapName)
	return true
}

// hasSoloCampaignMaps_40ABD0 probes the campaign file named at 00588428.
// GAME.EXE PE32 file offsets 0xABD0 and 0x188428.
func hasSoloCampaignMaps_40ABD0() bool {
	_, err := ifs.Stat(datapath.Maps("con01a", "con01a.map"))
	return err == nil
}
