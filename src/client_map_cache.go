package opennox

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/maps"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/cnxz"
)

func remoteMapFilename(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimSuffix(strings.ToLower(name), maps.Ext)
	switch name {
	case "", ".", "..", "/":
		return ""
	}
	return name + maps.Ext
}

func remoteMapPath(filename string) string {
	return datapath.Maps(strings.TrimSuffix(filename, maps.Ext), filename)
}

func checkMapFileCRC(mapPath string, expectedCRC uint32) error {
	mapFile, err := cryptfile.OpenFile(mapPath, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		return err
	}
	defer mapFile.Close()
	mapCRC, err := readMapHeaderCRC_4AC458(mapFile)
	if err != nil {
		return err
	}
	if expectedCRC != 0 && mapCRC != expectedCRC {
		return fmt.Errorf("map CRC mismatch: got %#08x, expected %#08x", mapCRC, expectedCRC)
	}
	return nil
}

func restoreMapFromNXZ(mapPath string, expectedCRC uint32) error {
	mapPath = ifs.Normalize(mapPath)
	archivePath := mapArchivePath_4AC3EC(mapPath)
	if _, err := ifs.Stat(archivePath); err != nil {
		return err
	}
	tempMap, err := os.CreateTemp(filepath.Dir(mapPath), ".map-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tempMap.Name())
	if err := tempMap.Close(); err != nil {
		return err
	}
	if err := cnxz.DecompressFile(archivePath, tempMap.Name()); err != nil {
		return fmt.Errorf("cannot decompress map %q: %w", archivePath, err)
	}
	if err := checkMapFileCRC(tempMap.Name(), expectedCRC); err != nil {
		return fmt.Errorf("cannot use map %q: %w", archivePath, err)
	}
	return ifs.Rename(tempMap.Name(), mapPath)
}

const validLocalMapStatus_43DF00 = legacy.MapFileOpened | legacy.MapFileCRCMatches

// remoteClientMapStatus_43DEF6 checks the local map as at GAME.EXE file offset
// 0x3DEF6, with OpenNox's additional recovery from a verified cached archive.
func remoteClientMapStatus_43DEF6(mapPath string, expectedCRC uint32) int {
	status := legacy.ValidateMapCRC_4CF470(mapPath, expectedCRC)
	if expectedCRC == 0 && checkMapFileCRC(mapPath, expectedCRC) != nil {
		// A zero CRC leaves the version unspecified, so require a readable header.
		status = 0
		if mapInfo, err := ifs.Stat(mapPath); err == nil && mapInfo.Mode().Perm()&0o222 == 0 {
			status = legacy.MapFileReadOnly
		}
	}
	if status&validLocalMapStatus_43DF00 == validLocalMapStatus_43DF00 || status&legacy.MapFileReadOnly != 0 {
		return status
	}
	if err := restoreMapFromNXZ(mapPath, expectedCRC); err == nil {
		gameLog.Printf("restored cached map: %q", filepath.Base(mapPath))
		return status | validLocalMapStatus_43DF00
	} else if !errors.Is(err, os.ErrNotExist) {
		gameLog.Println("restore cached map:", err)
	}
	return status
}

// makeMapFilesWritable_43E230 grants write access to the map and its archive
// after the player confirms the overwrite. GAME.EXE PE32 file offset 0x3E230.
func makeMapFilesWritable_43E230(currentMapFilename func() string) error {
	// GAME.EXE 0043E23F and 0043E25C resolve each path immediately before chmod.
	for _, extension := range [...]string{maps.Ext, clientMapArchiveSuffix_5B1590} {
		filename := remoteMapFilename(currentMapFilename())
		if filename == "" {
			return errors.New("empty remote map name")
		}
		stem := strings.TrimSuffix(filename, maps.Ext)
		mapPath := ifs.Normalize(datapath.Maps(stem, stem+extension))
		info, err := os.Stat(mapPath)
		if err != nil {
			return err
		}
		if err := os.Chmod(mapPath, info.Mode()|0o600); err != nil {
			return err
		}
	}
	return nil
}

// validateDownloadedMap prepares the local file for the load at original
// 0043E0FE (PE32 0x03E0FE). Only the UDP path receives an NXZ archive.
func (c *clientMapDownload) validateDownloadedMap() (string, error) {
	filename := remoteMapFilename(c.owner.selectedMapFilename_409B30())
	mapPath := remoteMapPath(filename)
	expectedCRC := c.owner.publishedMapCRC_409B00()
	if filename == "" {
		return "", errors.New("empty remote map name")
	}
	if c.useUDPTransfer {
		return mapPath, restoreMapFromNXZ(mapPath, expectedCRC)
	}
	return mapPath, checkMapFileCRC(mapPath, expectedCRC)
}
