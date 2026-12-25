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
	return SaveMapFileInWorld_51E010(nil, mapPath, compress)
}

// SaveMapFileInWorld_51E010 saves the supplied server's map.
func SaveMapFileInWorld_51E010(world *server.Server, mapPath string, compress int) bool {
	return saveMapFile_51E010(mapPath, compress, false, world)
}

func saveMapFile_51E010(mapPath string, compress int, legacyStream bool, world *server.Server) bool {
	const mapExtensionBytes = len(".map")
	mapPath, _, _ = strings.Cut(mapPath, "\x00")
	if len(mapPath) < mapExtensionBytes {
		return false
	}
	compressMap := int32(compress) != 0
	var archivePath string
	if compressMap {
		// The original prepares the archive name before opening the map.
		suffix := alloc.GoStringS(memmap.Slice(0x587000, mapArchiveSuffixOffset_5C4CB8)[:5])
		archivePath = mapPath[:len(mapPath)-mapExtensionBytes] + suffix
	}

	var mapFile *cryptfile.CryptFile
	var closeFile func() error
	var err error
	if legacyStream {
		err = cryptfile.OpenGlobal_426910(mapPath, cryptfile.WriteOnly, crypt.MapKey)
		mapFile = cryptfile.Global()
		closeFile = cryptfile.CloseGlobal_4269F0
	} else {
		mapFile, err = cryptfile.OpenFile(mapPath, cryptfile.WriteOnly, crypt.MapKey)
		closeFile = mapFile.Close
	}
	if err != nil {
		if !os.IsNotExist(err) {
			binfile.Log.Println(err)
		}
		return false
	}
	if !legacyStream && world == nil {
		world = mapgenServerInWorld(nil)
	}
	if err := writeAndCloseSavedMapFile(mapFile, closeFile, world); err != nil {
		binfile.Log.Printf("cannot save map %q: %v", mapPath, err)
		return false
	}
	return !compressMap || compressMapArchive_57BDD0(mapPath, archivePath)
}

// Deprecated: Use SaveMapFile_51E010.
func Nox_xxx_mapSaveMap_51E010(mapPath string, compress int) bool {
	return saveMapFile_51E010(mapPath, compress, true, nil)
}

func writeAndCloseSavedMapFile(mapFile *cryptfile.CryptFile, closeFile func() error, world *server.Server) (err error) {
	defer func() {
		if closeErr := closeFile(); err == nil {
			err = closeErr
		}
	}()
	return writeSavedMapFile_51E0B8(mapFile, world)
}

// writeSavedMapFile_51E0B8 writes the header and fills the CRC after the payload.
// GAME.EXE PE32 file offset 0x11D0B8.
func writeSavedMapFile_51E0B8(mapFile *cryptfile.CryptFile, world *server.Server) error {
	if err := mapFile.WriteU32(maps.Magic); err != nil {
		return err
	}
	checksumOffset, err := mapFile.ReserveChecksumBlock_4268E0()
	if err != nil {
		return err
	}
	if err := writeSavedMapPayload_51E140(mapFile, world); err != nil {
		return err
	}
	return mapFile.WriteChecksum_4268F0(checksumOffset)
}

// includeWallInSavedMapOrigin_51DEA0 reduces the wall minima independently.
// GAME.EXE PE32 file offset 0x11DEA0.
func includeWallInSavedMapOrigin_51DEA0(wallTile *server.Wall, minimum *mapWallGridOriginPE32) {
	if column := uint32(wallTile.GridX); int32(column) < int32(minimum.Column) {
		minimum.Column = column
	}
	if row := uint32(wallTile.GridY); int32(row) < int32(minimum.Row) {
		minimum.Row = row
	}
}

// writeSavedMapPayload_51E140 writes the wall origin, sections and terminator.
// GAME.EXE PE32 file offset 0x11D140.
func writeSavedMapPayload_51E140(mapFile *cryptfile.CryptFile, world *server.Server) error {
	minimum := new(mapWallGridOriginPE32)
	if world == nil {
		minimum = savedMapMinimumWallOrigin_833968()
	}
	minimum.Column, minimum.Row = server.WallGridSize, server.WallGridSize
	mapgenServerInWorld(world).Walls.EachMapWall_410640(func(wallTile *server.Wall) bool {
		includeWallInSavedMapOrigin_51DEA0(wallTile, minimum)
		return true
	})
	for _, coordinate := range [...]*uint32{&minimum.Column, &minimum.Row} {
		value, err := mapFile.ReadWriteU32(*coordinate)
		if err != nil {
			return err
		}
		*coordinate = value
	}
	origin := mapWallGridOriginInWorld_426A70(world)
	if world != nil {
		previous := *origin
		defer func() { *origin = previous }()
	}
	*origin = *minimum
	ApplySavedWallDirections_5004D0(world)
	sectionsWritten := int32(WriteMapSections_426E20(mapFile, nil, world)) != 0
	ApplyMagicWallDirections_5004F0(world)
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
