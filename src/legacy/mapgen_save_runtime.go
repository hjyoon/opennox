package legacy

import (
	"errors"
	"os"
	"strings"

	"github.com/opennox/libs/maps"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/cnxz"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const mapArchiveSuffixOffset_5C4CB8 = 0x5C4CB8 - 0x587000

// SaveMapFile_51E010 saves the active world and optionally creates its NXZ.
// GAME.EXE PE32 file offset 0x11D010.
func SaveMapFile_51E010(mapPath string, compress int) bool {
	const mapExtensionBytes = len(".map")
	mapPath, _, _ = strings.Cut(mapPath, "\x00")
	if len(mapPath) < mapExtensionBytes {
		return false
	}
	if err := cryptfile.OpenGlobal_426910(mapPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		if !os.IsNotExist(err) {
			binfile.Log.Println(err)
		}
		return false
	}
	saveErr := writeSavedMapFile_51E0B8(cryptfile.Global())
	if closeErr := cryptfile.CloseGlobal_4269F0(); saveErr == nil {
		saveErr = closeErr
	}
	if saveErr != nil {
		binfile.Log.Printf("cannot save map %q: %v", mapPath, saveErr)
		return false
	}
	if int32(compress) == 0 {
		return true
	}
	suffix := alloc.GoStringS(memmap.Slice(0x587000, mapArchiveSuffixOffset_5C4CB8)[:5])
	return compressMapArchive_57BDD0(mapPath, mapPath[:len(mapPath)-mapExtensionBytes]+suffix)
}

// Deprecated: Use SaveMapFile_51E010.
func Nox_xxx_mapSaveMap_51E010(mapPath string, compress int) bool {
	return SaveMapFile_51E010(mapPath, compress)
}

// writeSavedMapFile_51E0B8 writes the header and fills the CRC after the payload.
// GAME.EXE PE32 file offset 0x11D0B8.
func writeSavedMapFile_51E0B8(mapFile *cryptfile.CryptFile) error {
	if err := mapFile.WriteU32(maps.Magic); err != nil {
		return err
	}
	checksumOffset, err := mapFile.ReserveChecksumBlock_4268E0()
	if err != nil {
		return err
	}
	if err := writeSavedMapPayload_51E140(mapFile); err != nil {
		return err
	}
	return mapFile.WriteChecksum_4268F0(checksumOffset)
}

// includeWallInSavedMapOrigin_51DEA0 reduces the wall minima independently.
// GAME.EXE PE32 file offset 0x11DEA0.
func includeWallInSavedMapOrigin_51DEA0(wallTile *server.Wall, minimumColumn, minimumRow *uint32) {
	*minimumColumn = min(*minimumColumn, uint32(wallTile.GridX))
	*minimumRow = min(*minimumRow, uint32(wallTile.GridY))
}

// writeSavedMapPayload_51E140 writes the wall origin, sections and terminator.
// GAME.EXE PE32 file offset 0x11D140.
func writeSavedMapPayload_51E140(mapFile *cryptfile.CryptFile) error {
	minimumColumn := memmap.PtrUint32(0x5D4594, savedMapMinimumWallXOffset_833968)
	minimumRow := memmap.PtrUint32(0x5D4594, savedMapMinimumWallYOffset_83396C)
	*minimumColumn, *minimumRow = server.WallGridSize, server.WallGridSize
	GetServer().S().Walls.EachMapWall_410640(func(wallTile *server.Wall) bool {
		includeWallInSavedMapOrigin_51DEA0(wallTile, minimumColumn, minimumRow)
		return true
	})
	for _, coordinate := range [...]*uint32{minimumColumn, minimumRow} {
		value, err := mapFile.ReadWriteU32(*coordinate)
		if err != nil {
			return err
		}
		*coordinate = value
	}
	SetMapWallOrigin_426A80(*minimumColumn, *minimumRow)
	ApplySavedWallDirections_5004D0()
	sectionsWritten := int32(WriteMapSections_426E20(nil)) != 0
	ApplyMagicWallDirections_5004F0()
	if !sectionsWritten {
		return errors.New("could not write map sections")
	}
	_, err := mapFile.ReadWriteU8(0)
	return err
}

// compressMapArchive_57BDD0 builds the NXZ from the closed map file.
// GAME.EXE PE32 file offset 0x17BDD0.
func compressMapArchive_57BDD0(mapPath, archivePath string) bool {
	if err := cnxz.CompressFile(mapPath, archivePath); err != nil {
		mapLog.Println(err)
		return false
	}
	return true
}
