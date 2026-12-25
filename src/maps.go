package opennox

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/object"
	"github.com/opennox/noxcrypt"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/cnxz"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	mapLog = log.New("map")
)

type mapSection struct {
	Name            string
	Transfer        mapSectionFunc
	TransferInWorld func(*cryptfile.CryptFile, *ntype.MapRegionCorners, *server.Server) error
}

type mapSectionFunc func(mapFile *cryptfile.CryptFile, region *ntype.MapRegionCorners) error

func (section mapSection) transfer(mapFile *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	if section.TransferInWorld != nil {
		return section.TransferInWorld(mapFile, region, world)
	}
	return section.Transfer(mapFile, region)
}

func mapSectionWorld(world *server.Server) *server.Server {
	if world == nil && noxServer != nil {
		return noxServer.Server
	}
	return world
}

var (
	// GAME.EXE 00598218 (PE32 file offset 0x198218) contains 16 ordered
	// name and transfer-function pointer pairs followed by a null entry.
	mapSectionTransfers_598218 = []mapSection{
		{Name: "MapInfo", TransferInWorld: legacy.ReadWriteMapInfoInWorld_42A6E0},
		{Name: "WallMap", TransferInWorld: legacy.ReadWriteMapWallGrid_429B20},
		{Name: "FloorMap", TransferInWorld: legacy.ReadWriteMapFloorInWorld_422230},
		{Name: "SecretWalls", TransferInWorld: legacy.ReadWriteMapSecretWalls_4297C0},
		{Name: "DestructableWalls", TransferInWorld: legacy.ReadWriteMapBreakableWalls_429530},
		{Name: "WayPoints", TransferInWorld: legacy.ReadWriteMapWaypointsInWorld_506260},
		{Name: "DebugData", TransferInWorld: transferMapDebugData_5060D0},
		{Name: "WindowWalls", TransferInWorld: legacy.ReadWriteMapWindowWalls_4292C0},
		{Name: "GroupData", TransferInWorld: legacy.ReadWriteMapGroupsInWorld_505C30},
		{Name: "ScriptObject", TransferInWorld: readWriteMapScriptObjectInWorld_505A40},
		{Name: "AmbientData", TransferInWorld: legacy.ReadWriteMapAmbientSectionInWorld_429200},
		{Name: "Polygons", TransferInWorld: legacy.ReadWriteMapPolygonsInWorld_428CD0},
		{Name: "MapIntro", TransferInWorld: legacy.ReadWriteMapIntroInWorld_505080},
		{Name: "ScriptData", TransferInWorld: func(mapFile *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
			return mapSectionWorld(world).ReadWriteMapScriptData_504F90(mapFile)
		}},
		{Name: "ObjectTOC", TransferInWorld: func(mapFile *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) error {
			return legacy.ReadWriteMapObjectTypeTOCInWorld_428B30(mapFile, nil, world)
		}},
		{Name: "ObjectData", TransferInWorld: transferServerMapObjectDataInWorld_504CF0},
	}
	mapSectionByName = make(map[string]*mapSection)
)

const (
	currentMapCRCOffset_5D53A8     = 0x5D53A8 - 0x5D4594
	clientMapArchiveSuffix_5B1590  = ".nxz"
	clientObjectSectionName_5B1598 = "ObjectData"
)

// currentMapCRC_409B00 reads the advertised map CRC. GAME.EXE PE32 file offset 0x9B00.
func currentMapCRC_409B00() uint32 {
	return memmap.Uint32(0x5D4594, currentMapCRCOffset_5D53A8)
}

// setCurrentMapCRC_409B10 stores the map CRC when it changes. GAME.EXE PE32 file offset 0x9B10.
func setCurrentMapCRC_409B10(mapCRC uint32) {
	if currentMapCRC_409B00() != mapCRC {
		*memmap.PtrUint32(0x5D4594, currentMapCRCOffset_5D53A8) = mapCRC
	}
}

func (s *Server) currentMapFilename_409B30() string {
	if s == noxServer {
		return legacy.CurrentMapFilename_409B30()
	}
	return s.Map.SourceFilename
}

func (s *Server) selectedMapFilename_409B30() string {
	if s == nil {
		return legacy.CurrentMapFilename_409B30()
	}
	return legacy.SelectedMapFilenameInWorld_409B30(s.Server)
}

func (s *Server) publishedMapCRC_409B00() uint32 {
	if s == nil || s == noxServer {
		return currentMapCRC_409B00()
	}
	return s.loadedMapCRC
}

func (s *Server) publishMapCRC_409B10(mapCRC uint32) {
	if s == noxServer {
		setCurrentMapCRC_409B10(mapCRC)
		return
	}
	s.loadedMapCRC = mapCRC
}

func readWriteMapScriptObject_505A40(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return readWriteMapScriptObjectInWorld_505A40(cf, region, nil)
}

func readWriteMapScriptObjectInWorld_505A40(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) (resultErr error) {
	defer func() {
		if resultErr != nil {
			log.Printf("nox_server_mapRWScriptObject_505A40: %v (%s)", resultErr, caller(1))
		}
	}()
	if world != nil && noxflags.HasGame(noxflags.GameMapGeneration) {
		if cf.ReadOnly() && region != nil {
			return readPrefabScriptObject_505A40(cf, &world.MapgenStaging)
		}
		if script := &world.MapgenWorkspace.Script; !cf.ReadOnly() && script.ReadyToSave {
			return writeMapScriptObjectFile_505A40(cf, script.ObjectPath)
		}
	}
	if world != nil && (noxServer == nil || world != noxServer.Server) {
		return transferWorldScriptObject_505A40(cf, world)
	}
	scriptPath := datapath.Data(asm.NCobjName)
	// 00505A40 also publishes this path for native prefab qualification and
	// merging. The Go file operations alone leave that native buffer empty.
	nativePath := unsafe.Slice((*byte)(memmap.PtrOff(0x973F18, 0x97B740-0x973F18)), 1024)
	if len(scriptPath) >= len(nativePath) {
		return fmt.Errorf("compiled script path too long: %d", len(scriptPath))
	}
	alloc.StrCopy(nativePath, scriptPath)
	legacy.SetMapCompiledScriptSize_75AE30(0)
	if cf.File.Mode() != binfile.ReadOnly {
		return writeMapScriptObjectFile_505A40(cf, scriptPath)
	}
	if err := readScriptObjectVersion_505A40(cf); err != nil {
		return err
	}
	if !cf.ReadOnly() {
		return fmt.Errorf("unexpected crypt file state")
	}
	f, err := ifs.Create(scriptPath)
	if err != nil {
		mapLog.Println(err)
		return err
	}
	defer f.Close()
	scriptSize, err := cf.ReadU32()
	if err != nil {
		mapLog.Println(err)
		return err
	}
	legacy.SetMapCompiledScriptSize_75AE30(int(scriptSize))
	if scriptSize > 0 {
		_, err = io.CopyN(f, cf.ByteItems_426AC0(), int64(scriptSize))
		if err != nil {
			mapLog.Println(err)
			return err
		}
	}
	if scriptSize <= 0 || noxflags.HasGame(noxflags.GameMapEditor|noxflags.GameMapGeneration) {
		return nil
	}
	_, err = f.Seek(0, io.SeekStart)
	if err != nil {
		mapLog.Println(err)
		return err
	}
	s := noxServer
	if world != nil && world.ExtServer != nil {
		s = (*Server)(world.ExtServer)
	}
	if err := s.noxScript.ReadScript(f); err != nil {
		return fmt.Errorf("cannot read scripts: %w", err)
	}
	return nil
}

func transferWorldScriptObject_505A40(cf *cryptfile.CryptFile, world *server.Server) error {
	if cf.File.Mode() != binfile.ReadOnly {
		if err := cf.WriteU16(1); err != nil {
			return err
		}
		payload := world.Map.CompiledScript
		if err := cf.WriteU32(uint32(len(payload))); err != nil {
			return err
		}
		_, err := io.CopyN(cf.ByteItems_426AC0(), bytes.NewReader(payload), int64(len(payload)))
		return err
	}
	if err := readScriptObjectVersion_505A40(cf); err != nil {
		return err
	}
	world.Map.CompiledScript = nil
	scriptSize, err := cf.ReadU32()
	if err != nil {
		return err
	}
	var payload bytes.Buffer
	_, err = io.CopyN(&payload, cf.ByteItems_426AC0(), int64(scriptSize))
	world.Map.CompiledScript = payload.Bytes()
	if err != nil || scriptSize == 0 || noxflags.HasGame(noxflags.GameMapEditor|noxflags.GameMapGeneration) {
		return err
	}
	if err := world.NoxScriptVM.ReadScript(bytes.NewReader(world.Map.CompiledScript)); err != nil {
		return fmt.Errorf("cannot read scripts: %w", err)
	}
	return nil
}

func readScriptObjectVersion_505A40(cf *cryptfile.CryptFile) error {
	version, _ := cf.ReadU16()
	if int16(version) < 1 {
		return fmt.Errorf("unsupported version: %d", version)
	}
	return nil
}

func readPrefabScriptObject_505A40(cf *cryptfile.CryptFile, stage *server.MapgenStaging) error {
	stage.ScriptSize, stage.ScriptPayload = 0, nil
	if err := readScriptObjectVersion_505A40(cf); err != nil {
		return err
	}
	scriptSize, err := cf.ReadU32()
	if err != nil {
		return err
	}
	stage.ScriptSize = scriptSize
	var payload bytes.Buffer
	if _, err := io.CopyN(&payload, cf.ByteItems_426AC0(), int64(scriptSize)); err != nil {
		return err
	}
	stage.ScriptPayload = payload.Bytes()
	return nil
}

func writeMapScriptObjectFile_505A40(cf *cryptfile.CryptFile, scriptPath string) error {
	cf.WriteU16(1)
	if scriptPath == "" {
		return cf.WriteU32(0)
	}
	f, err := ifs.Open(scriptPath)
	if os.IsNotExist(err) {
		cf.WriteU32(0)
		return nil
	} else if err != nil {
		mapLog.Println(err)
		return err
	}
	defer f.Close()
	fi, _ := f.Stat()
	scriptSize := fi.Size()
	cf.WriteU32(uint32(scriptSize))
	if scriptSize == 0 {
		return nil
	}
	_, err = io.CopyN(cf.ByteItems_426AC0(), f, scriptSize)
	if err != nil {
		mapLog.Println(err)
	}
	return err
}

func init() {
	for i := range mapSectionTransfers_598218 {
		section := &mapSectionTransfers_598218[i]
		mapSectionByName[section.Name] = section
	}
}

// readMapHeaderCRC_4AC458 reads the map format marker and the optional aligned
// CRC. GAME.EXE PE32 file offset 0xAC458.
func readMapHeaderCRC_4AC458(mapFile *cryptfile.CryptFile) (uint32, error) {
	formatMarker, err := mapFile.ReadU32()
	if err != nil {
		return 0, err
	}
	switch formatMarker {
	case maps.MagicOld:
		return 0, nil
	case maps.Magic:
		return mapFile.ReadAlignedU32()
	default:
		return 0, fmt.Errorf("unexpected magic: 0x%X", formatMarker)
	}
}

// readNamedMapMetadata_4CFE10 opens maps/<name>/<name>.map and reads its MapInfo
// section into the metadata record at 00974880. GAME.EXE PE32 offset 0xCFE10.
func readNamedMapMetadata_4CFE10(mapName string) error {
	return readNamedMapMetadataInto_4CFE10(mapName, legacy.CurrentMapMetadata_974880(), false)
}

func readNamedMapMetadataInto_4CFE10(mapName string, metadata *legacy.MapMetadataRecord, legacyStream bool) error {
	mapPath := datapath.Maps(mapName, mapName+".map")
	var (
		mapFile   *cryptfile.CryptFile
		closeFile func() error
		err       error
	)
	if legacyStream {
		err = cryptfile.OpenGlobal_426910(mapPath, cryptfile.ReadOnly, crypt.MapKey)
		mapFile, closeFile = cryptfile.Global(), cryptfile.CloseGlobal_4269F0
	} else {
		mapFile, err = cryptfile.OpenFile(mapPath, cryptfile.ReadOnly, crypt.MapKey)
		closeFile = mapFile.Close
	}
	if err != nil {
		return err
	}
	defer closeFile()
	if _, err := readMapHeaderCRC_4AC458(mapFile); err != nil {
		return err
	}
	if err := readMapInfoAfterHeader_4CFF17(mapFile, metadata); err != nil {
		return fmt.Errorf("cannot read map info: %q: %w", mapName, err)
	}
	return nil
}

// readMapInfoAfterHeader_4CFF17 skips the wall origin and first section framing
// as one item before reading MapInfo. GAME.EXE PE32 file offset 0xCFF17.
func readMapInfoAfterHeader_4CFF17(mapFile *cryptfile.CryptFile, metadata *legacy.MapMetadataRecord) error {
	var mapInfoPrefix [32]byte
	read, err := mapFile.Read(mapInfoPrefix[:])
	if err != nil {
		return err
	}
	if read != len(mapInfoPrefix) {
		return io.ErrUnexpectedEOF
	}
	return legacy.ReadWriteMapMetadata_42A6E0(mapFile, metadata)
}

// readMapWallGridOrigin_4CFCEE reads the two origin words in separate transfers
// (PE32 file offsets 0xCFCEE and 0xCFCFA, client offsets 0xAC4A0 and 0xAC4AC).
func readMapWallGridOrigin_4CFCEE(mapFile *cryptfile.CryptFile) (ntype.MapWallGridOrigin, error) {
	var origin ntype.MapWallGridOrigin
	var originWord [4]byte
	for _, coordinate := range [...]*uint32{&origin.Column, &origin.Row} {
		read, err := mapFile.Read(originWord[:])
		if err != nil {
			return ntype.MapWallGridOrigin{}, err
		}
		if read != len(originWord) {
			return ntype.MapWallGridOrigin{}, io.ErrUnexpectedEOF
		}
		*coordinate = binary.LittleEndian.Uint32(originWord[:])
	}
	return origin, nil
}

// readMapSectionName_4CFD18 distinguishes the zero length byte from an empty
// C string. GAME.EXE reads the length and name separately at PE32 file
// offsets 0xCFD18 and 0xCFD38, and 0xAC4C4 and 0xAC4E6 on the client.
func readMapSectionName_4CFD18(mapFile *cryptfile.CryptFile) (name string, endOfSections bool, err error) {
	nameLength, err := mapFile.ReadU8()
	if err != nil {
		return "", false, err
	}
	if nameLength == 0 {
		return "", true, nil
	}
	var nameBuffer [255]byte
	nameRecord := nameBuffer[:nameLength]
	read, err := mapFile.Read(nameRecord)
	if errors.Is(err, io.EOF) {
		return "", false, io.ErrUnexpectedEOF
	}
	if err != nil {
		return "", false, err
	}
	if read != len(nameRecord) {
		return "", false, io.ErrUnexpectedEOF
	}
	return alloc.GoStringS(nameRecord), false, nil
}

type mapSectionHeader struct {
	name          string
	payloadSize   uint32
	endOfSections bool
}

// readMapSectionHeader_4CFD0C reads the name before the separate aligned length
// word at GAME.EXE 004CFD44. Client offsets are 0xAC4BE and 0xAC4F2.
// GAME.EXE PE32 file offset 0xCFD0C.
func readMapSectionHeader_4CFD0C(mapFile *cryptfile.CryptFile) (mapSectionHeader, error) {
	sectionName, endOfSections, err := readMapSectionName_4CFD18(mapFile)
	header := mapSectionHeader{name: sectionName, endOfSections: endOfSections}
	if err != nil || endOfSections {
		return header, err
	}
	header.payloadSize, err = mapFile.ReadAlignedU32()
	if err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return header, fmt.Errorf("section %q length: %w", sectionName, err)
	}
	return header, nil
}

// readServerMapSections_4CFCE0 decodes registered sections and the older named
// object records before resolving pending links. GAME.EXE PE32 offset 0xCFCE0.
func (s *Server) readServerMapSections_4CFCE0(mapFile *cryptfile.CryptFile) (loadErr error) {
	mapFile.MapObjectTypeCodes = s.Map.ObjectTypeCodes
	previousSource := s.Map.SourceFilename
	s.Map.SourceFilename = filepath.Base(mapFile.File.File.Name())
	defer func() {
		s.Map.ObjectTypeCodes = mapFile.MapObjectTypeCodes
		if loadErr != nil {
			s.Map.SourceFilename = previousSource
			closeMapReadStream_4269F0(mapFile)
		}
	}()
	mapLog.Printf("server reading map sections")
	origin, err := readMapWallGridOrigin_4CFCEE(mapFile)
	if err != nil {
		return fmt.Errorf("cannot read map wall origin: %w", err)
	}
	legacy.SetMapWallOriginInWorld_426A80(s.Server, origin)
	for {
		section, err := readMapSectionHeader_4CFD0C(mapFile)
		// 004CFD13 clears the length before reading it. EOF at the next
		// section boundary is therefore equivalent to a zero length.
		if section.endOfSections || errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("cannot read next section: %w", err)
		}
		sectionName := section.name
		mapLog.Printf("section: %q", sectionName)
		handled, err := dispatchMapSection_426EA0(mapFile, nil, sectionName, section.payloadSize, s.Server, nil)
		if err != nil {
			return err
		}
		if handled {
			continue
		}
		loadedObject := s.NewObjectByTypeID(sectionName) // GAME.EXE 004CFD6D.
		if loadedObject == nil {
			return fmt.Errorf("cannot allocate map object of type %q", sectionName)
		}
		if err := loadedObject.CallXferOnFile(mapFile, nil); err != nil {
			return fmt.Errorf("cannot decode map object: %q: %w", sectionName, err)
		}
		// GAME.EXE 004CFD90 discards the placement result and continues the stream.
		legacy.PlaceLoadedMapObjectInWorld_4F3F50(loadedObject, nil, nil, s.Server)
	}
	if s.WPs.ResolvePendingWaypointLinks_579CA0() == 0 {
		return errors.New("cannot resolve pending map waypoint links")
	}
	s.ResolvePendingMapObjectLinks_4DAF10()
	if noxflags.HasGame(noxflags.GameHost) {
		s.PublishPendingWaypoints_5799C0()
		s.ObjectsAddPending()
	}
	// The final call at 004CFDD2 only reads the next script ID and discards it.
	return nil
}

// closeMapReadStream_4269F0 releases the stream and clears the active file
// slot when this is the global stream. GAME.EXE PE32 file offset 0x269F0.
func closeMapReadStream_4269F0(mapFile *cryptfile.CryptFile) {
	if mapFile == cryptfile.Global() {
		_ = cryptfile.CloseGlobal_4269F0()
		return
	}
	_ = mapFile.Close()
}

// dispatchMapSection_426EA0 calls the transfer function for a case-sensitive
// section name. GAME.EXE PE32 offset 0x26EA0 closes the file on a handler error.
func dispatchMapSection_426EA0(mapFile *cryptfile.CryptFile, region *ntype.MapRegionCorners, sectionName string, sectionPayloadSize uint32, world *server.Server, receiving *Client) (bool, error) {
	section, ok := mapSectionByName[sectionName]
	if !ok {
		mapLog.Printf("unsupported map section: %q", sectionName)
		return false, nil
	}
	if section.TransferInWorld != nil && receiving != nil && receiving.srv != nil {
		world = receiving.srv.Server
	}
	var transferErr error
	// The whole-map floor writer can return after the two-byte version.
	// Respect that payload length so the next section stays intact.
	switch {
	case sectionName == "FloorMap" && region == nil && sectionPayloadSize == 2:
		transferErr = legacy.ReadEmptyFloorMap_422230(mapFile, world)
	case sectionName == "AmbientData" && receiving != nil:
		transferErr = legacy.ReadWriteMapAmbientDataInWorld_429200(mapFile, receiving.setRenderAmbientColor_4349C0, world)
	case sectionName == "ObjectTOC" && receiving != nil:
		transferErr = legacy.ReadWriteMapObjectTypeTOC_428B30(mapFile, receiving.Client)
	default:
		transferErr = section.transfer(mapFile, region, world)
	}
	if transferErr != nil {
		closeMapReadStream_4269F0(mapFile)
		return false, fmt.Errorf("cannot parse map section: %q: %w", sectionName, transferErr)
	}
	return true, nil
}

// writeMapSections_426E20 writes sections in table order (PE32 file offset 0x26E20).
func writeMapSections_426E20(mapFile *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) int {
	if world != nil {
		mapFile.MapObjectTypeCodes = make(ntype.MapObjectTypeCodes, world.Types.Count())
		mapFile.MapObjectTypeCodeCount = 0
	}
	world = mapSectionWorld(world)
	for _, section := range mapSectionTransfers_598218 {
		if err := writeMapSection_426E38(mapFile, region, section, world); err != nil {
			gameLog.Printf("failed to write section: %q: %v", section.Name, err)
			return 0
		}
	}
	return 1
}

// writeMapSection_426E38 preserves the separate CRC items for the length byte
// and NUL-terminated name. GAME.EXE PE32 file offset 0x26E38.
func writeMapSection_426E38(mapFile *cryptfile.CryptFile, region *ntype.MapRegionCorners, section mapSection, world *server.Server) error {
	sectionName := append([]byte(section.Name), 0)
	if err := mapFile.WriteU8(byte(len(sectionName))); err != nil {
		return err
	}
	if _, err := mapFile.Write(sectionName); err != nil {
		return err
	}
	if err := mapFile.BeginSection_426C90(); err != nil {
		return err
	}
	if err := section.transfer(mapFile, region, world); err != nil {
		return err
	}
	return mapFile.EndSection_426D40()
}

// readMapSectionWithOverride_426F40 dispatches a registered section to the
// caller's handler. GAME.EXE PE32 file offset 0x26F40.
func readMapSectionWithOverride_426F40(mapFile *cryptfile.CryptFile, sectionName string, readOverride func() int32) error {
	if readOverride == nil {
		closeMapReadStream_4269F0(mapFile)
		return errors.New("empty map section function")
	}
	_, ok := mapSectionByName[sectionName]
	if !ok {
		mapLog.Printf("unsupported map section: %q", sectionName)
		return nil // GAME.EXE leaves the error flag clear when the name is absent.
	}
	if readOverride() == 0 {
		closeMapReadStream_4269F0(mapFile)
		return fmt.Errorf("cannot parse map section: %q", sectionName)
	}
	return nil
}

// readClientMapSections_4AC432 opens the decrypted map stream and dispatches
// its sections. GAME.EXE PE32 file offset 0xAC432.
func (c *Client) readClientMapSections_4AC432(mapPath string) (loadErr error) {
	mapLog.Printf("client reading map: %q", mapPath)
	mapFile, err := cryptfile.OpenFile(mapPath, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		return err
	}
	defer mapFile.Close()
	if noxflags.HasGame(noxflags.GameHost) {
		// The local host's client skips ObjectTOC and uses the server's indices.
		if c.srv != nil {
			mapFile.MapObjectTypeCodes = c.srv.Map.ObjectTypeCodes
		}
	} else {
		mapFile.MapObjectTypeCodes = c.mapObjectTypeCodes
		defer func() { c.mapObjectTypeCodes = mapFile.MapObjectTypeCodes }()
		if c.srv != nil {
			previousSource := c.srv.Map.SourceFilename
			c.srv.Map.SourceFilename = filepath.Base(mapFile.File.File.Name())
			defer func() {
				if loadErr != nil {
					c.srv.Map.SourceFilename = previousSource
				}
			}()
		}
	}
	if _, err := readMapHeaderCRC_4AC458(mapFile); err != nil {
		return err
	}
	origin, err := readMapWallGridOrigin_4CFCEE(mapFile)
	if err != nil {
		return fmt.Errorf("cannot read map wall origin: %w", err)
	}
	var world *server.Server
	if c.srv != nil {
		world = c.srv.Server
	}
	legacy.SetMapWallOriginInWorld_426A80(world, origin)
	for {
		section, err := readMapSectionHeader_4CFD0C(mapFile)
		if err != nil {
			return fmt.Errorf("cannot read next section: %w", err)
		}
		if section.endOfSections {
			return nil
		}
		mapLog.Printf("section: %q", section.name)
		if err := c.readClientMapSection_4AC4FA(mapFile, section); err != nil {
			return err
		}
	}
}

// readClientMapSection_4AC4FA uses the client ObjectData reader for both roles.
// A local host can skip sections it already loaded. GAME.EXE PE32 offset 0xAC4FA.
func (c *Client) readClientMapSection_4AC4FA(mapFile *cryptfile.CryptFile, section mapSectionHeader) error {
	switch {
	case section.name == clientObjectSectionName_5B1598:
		return readMapSectionWithOverride_426F40(mapFile, section.name, func() int32 {
			return legacy.ReadClientMapObjectData_4AC610(mapFile, c)
		})
	case noxflags.HasGame(noxflags.GameHost):
		if section.payloadSize > math.MaxInt32 {
			return fmt.Errorf("invalid map section %q length: %d", section.name, section.payloadSize)
		}
		if err := mapFile.SkipRelative_426AA0(int32(section.payloadSize)); err != nil {
			return fmt.Errorf("cannot skip map section %q: %w", section.name, err)
		}
		return nil
	default:
		_, err := dispatchMapSection_426EA0(mapFile, nil, section.name, section.payloadSize, nil, c)
		return err
	}
}

// clientMapPath_4AC2D6 retains the supplied directory or uses maps/<name>
// for a bare filename. GAME.EXE PE32 file offset 0xAC2D6.
func clientMapPath_4AC2D6(mapFilename string) string {
	mapPath := filepath.FromSlash(strings.ReplaceAll(mapFilename, "\\", "/"))
	directory, filename := filepath.Split(mapPath)
	drive := filepath.VolumeName(directory)
	if directory == drive {
		mapName := strings.TrimSuffix(filename, filepath.Ext(filename))
		mapPath = drive + filepath.Join(common.MapsDir, mapName, filename)
	}
	return mapPath
}

// mapArchivePath_4AC3EC keeps the directory and replaces the filename extension
// with the suffix at GAME.EXE 005B1590. PE32 file offsets 0xAC3EC and 0x1B1590.
func mapArchivePath_4AC3EC(mapPath string) string {
	return strings.TrimSuffix(mapPath, filepath.Ext(mapPath)) + clientMapArchiveSuffix_5B1590
}

// ensureClientMapFile_4AC3B6 opens the sibling NXZ only when the map file is
// absent. GAME.EXE PE32 file offset 0xAC3B6.
func ensureClientMapFile_4AC3B6(mapPath string) error {
	_, mapStatErr := ifs.Stat(mapPath)
	if !os.IsNotExist(mapStatErr) {
		return mapStatErr
	}
	archivePath := mapArchivePath_4AC3EC(mapPath)
	if _, err := ifs.Stat(archivePath); os.IsNotExist(err) {
		return mapStatErr
	} else if err != nil {
		return err
	}
	if err := cnxz.DecompressFile(archivePath, mapPath); err != nil {
		return fmt.Errorf("cannot decompress map %q: %w", archivePath, err)
	}
	return nil
}

// loadClientMap_4AC2B0 unpacks a sibling archive when needed, reads the map,
// and refreshes the client display state. GAME.EXE PE32 file offset 0xAC2B0.
func (c *Client) loadClientMap_4AC2B0(mapFilename string) error {
	if mapFilename == "" {
		return errors.New("empty map name")
	}
	mapPath := ifs.Normalize(clientMapPath_4AC2D6(mapFilename))
	if err := ensureClientMapFile_4AC3B6(mapPath); err != nil {
		return err
	}
	if err := c.readClientMapSections_4AC432(mapPath); err != nil {
		return err
	}
	c.refreshClientMapDisplay_4AC584()
	return nil
}

// refreshClientMapDisplay_4AC584 runs after releasing the map stream.
// GAME.EXE PE32 file offset 0xAC584.
func (c *Client) refreshClientMapDisplay_4AC584() {
	legacy.InitLightningEffects_4BAB30(c.Things.IndByID)
	// GAME.EXE 004AC589 calls the single RET at 004BB9C0.
	legacy.InitEffectPalette_4B64C0()
	legacy.InitBookTextColors_45AC40()
	legacy.InitSentryPalette_4C4FD0()
	guiCon.ReloadColors()
	legacy.RefreshQuitMenuColors_445FF0()
	legacy.ClearRankObjectiveCarriers_470680()
	c.srv.Players.RefreshSpriteColors_461520()
	legacy.InvalidateFloorBuffer_486060()
	localPlayerNetCode := legacy.ClientPlayerNetCode() // GAME.EXE 004AC5B6 reads 0085319C.
	localPlayer := c.srv.Players.ByID(localPlayerNetCode)
	localPlayer.ResetPolygonTracking_422140()
	if noxflags.HasGame(noxflags.GameHost) {
		c.preloadLocalPlayerSprites(localPlayer)
	}
	legacy.SoloMapRestoreInWorld(c.srv.Server).UseSavedMap_751F48 = 0
	loadedMapModes := mapModeFlags(legacy.MapMetadataInWorld_974880(c.srv.Server).ModeFlags())
	if loadedMapModes&mapModeChat != 0 {
		if legacy.QuickbarRestorePending_461450() == 1 {
			legacy.RestoreQuickbarBackup_461400()
			legacy.SetQuickbarRestorePending_461440(0)
		}
		legacy.SetFloatingPlayerTubesVisible_470AA0(0)
	}
}

// GAME.EXE 00504EBB reads the type code, aligned payload length and object
// record. If supplied, regionBounds is the PE32 rectangle from 00428170.
// PE32 file offset 0x104EBB.
func readServerMapObjectData_504EBB(mapFile *cryptfile.CryptFile, regionBounds *ntype.MapRegionBounds, world *server.Server) error {
	objectWorld := mapSectionWorld(world)
	var placementOrigin *ntype.Point32
	if regionBounds != nil {
		placementOrigin = &regionBounds.Min
	}
	for typeCode, _ := mapFile.ReadU16(); typeCode != 0; typeCode, _ = mapFile.ReadU16() {
		_, _ = mapFile.ReadAlignedU32()
		typeIndex := legacy.MapObjectTypeIndexOnFile_42C2B0(mapFile, typeCode)
		objectType := objectWorld.Types.ByInd(typeIndex)
		if objectType == nil {
			closeMapReadStream_4269F0(mapFile)
			return fmt.Errorf("cannot find object with type: %d", typeIndex)
		}
		loadedObject := objectWorld.Objs.NewObject(objectType)
		if loadedObject == nil {
			closeMapReadStream_4269F0(mapFile)
			return fmt.Errorf("cannot allocate map object %s", objectType.String())
		}
		if err := loadedObject.CallXferOnFile(mapFile, unsafe.Pointer(regionBounds)); err != nil {
			closeMapReadStream_4269F0(mapFile)
			return fmt.Errorf("xfer decode failed for %s: %w", objectType.String(), err)
		}
		// GAME.EXE 00504F28 captures the decay duration in Object +0x80 before placement.
		restoreDecay := loadedObject.Flags().Has(object.FlagTransient)
		var savedDecayFrames uint32
		if restoreDecay {
			savedDecayFrames = loadedObject.LifetimeStartFrame
		}
		if legacy.PlaceLoadedMapObjectInWorld_4F3F50(loadedObject, nil, placementOrigin, world) == 1 && restoreDecay {
			objectWorld.DecaySetTime511660(loadedObject, savedDecayFrames)
		}
	}
	return nil
}

// GAME.EXE 00504D43 writes world objects, missiles, then eligible client
// drawables, followed by the zero type code at 00504EA6. PE32 file offset
// 0x104D43.
func writeServerMapObjectData_504D43(mapFile *cryptfile.CryptFile, saveRegion *ntype.MapRegionCorners, world *server.Server) error {
	for worldObject := world.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		if !mapSaveRegionContainsObject_504D52(saveRegion, worldObject) {
			continue
		}
		if world.Types.HasMapIcon_4E3B80(int(worldObject.TypeInd)) && writeMapObjectAndInventory_51DF90(mapFile, worldObject) == 0 {
			return fmt.Errorf("cannot write object %s", worldObject.String())
		}
	}
	for missile := world.Objs.MissileList; missile != nil; missile = missile.Next() {
		if !mapSaveRegionContainsObject_504D52(saveRegion, missile) {
			continue
		}
		if missile.Class().Has(object.ClassWeapon) && missile.SubClass().AsWeapon().Has(object.WeaponChakram) {
			// GAME.EXE 00504E01 saves the carried chakram at its flight position.
			chakram := missile.FirstItem()
			chakram.WorldPosition = missile.WorldPosition
			writeMapObjectAndInventory_51DF90(mapFile, chakram)
		} else if world.Types.HasMapIcon_4E3B80(int(missile.TypeInd)) && writeMapObjectAndInventory_51DF90(mapFile, missile) == 0 {
			return fmt.Errorf("cannot write missile %s", missile.String())
		}
	}
	if !noxflags.HasGame(noxflags.GameMapEditor) && noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameMapGeneration) {
		if local := mapSaveClient(world); local != nil {
			if err := local.saveClientOnlyMapObjects_51DED0(mapFile); err != nil {
				return fmt.Errorf("write client-only objects: %w", err)
			}
		}
	}
	if err := mapFile.WriteU16(0); err != nil {
		return fmt.Errorf("write object terminator: %w", err)
	}
	return nil
}

func mapSaveRegionContainsObject_504D52(region *ntype.MapRegionCorners, object *server.Object) bool {
	if region == nil {
		return true
	}
	position := ntype.Point32{
		X: server.X87TruncateSignedDWORD419A70(object.WorldPosition.X),
		Y: server.X87TruncateSignedDWORD419A70(object.WorldPosition.Y),
	}
	return mapRegionContainsPoint_4280E0(position, region)
}

// GAME.EXE PE32 file offset 0x280E0. The sloped bounds use signed DWORD
// arithmetic, including wrapping at the edge of the PE32 coordinate range.
func mapRegionContainsPoint_4280E0(position ntype.Point32, region *ntype.MapRegionCorners) bool {
	if position.X < region.West.X || position.X > region.East.X ||
		position.Y < region.North.Y || position.Y > region.South.Y {
		return false
	}
	westBound := region.North.X + region.North.Y - position.Y
	if position.Y > region.West.Y {
		westBound = region.West.X + position.Y - region.West.Y
	}
	if position.X < westBound {
		return false
	}
	eastBound := region.North.X + position.Y - region.North.Y
	if position.Y > region.East.Y {
		eastBound = region.East.X + region.East.Y - position.Y
	}
	return position.X <= eastBound
}

// transferServerMapObjectData_504CF0 transfers the versioned ObjectData
// section. GAME.EXE PE32 file offset 0x104CF0.
func transferServerMapObjectData_504CF0(mapFile *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return transferServerMapObjectDataInWorld_504CF0(mapFile, region, nil)
}

func transferServerMapObjectDataInWorld_504CF0(mapFile *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	versionWord, _ := mapFile.ReadWriteU16(1)
	if version := int16(versionWord); version > 1 {
		return fmt.Errorf("wrong ObjectData version: %d", version)
	}
	var bounds ntype.MapRegionBounds
	var regionBounds *ntype.MapRegionBounds
	if region != nil {
		bounds = legacy.MapRegionBoundsForCorners_428170(region)
		regionBounds = &bounds
	}
	if mapFile.ReadOnly() {
		return readServerMapObjectData_504EBB(mapFile, regionBounds, world)
	}
	return writeServerMapObjectData_504D43(mapFile, region, mapSectionWorld(world))
}

func (s *Server) ResetMapStaging_5028E0() {
	legacy.ResetMapStaging_5028E0(&s.MapGroups)
}

func (s *Server) FreeMapStaging_503F40() {
	legacy.FreeMapStaging_503F40(s.Server)
}

// GAME.EXE VA 0x416500, PE32 file offset 0x016500.
func resetServerSettingsDefaults_416500() {
	// Clear the packed records at 0062F048 using their PE32 stride.
	var emptySettings [server.SettingsRecordSizePE32]byte
	*(*[server.SettingsRecordSizePE32]byte)(unsafe.Pointer(gameSettingsRecord_416590(server.GameSettingsLiveRecordIndex))) = emptySettings
	*(*[server.SettingsRecordSizePE32]byte)(unsafe.Pointer(gameSettingsRecord_416590(server.GameSettingsOptionsRecordIndex))) = emptySettings

	sinfo := getServerSettings()
	*sinfo = server.Settings{}

	*memmap.PtrUint8(0x5D4594, 371684) = 0
	legacy.SetActiveGameSettingsIndex_62F17C(server.GameSettingsLiveRecordIndex)

	binary.LittleEndian.PutUint16(sinfo.RestrictedPingMin[:], server.NoPingLimit)
	binary.LittleEndian.PutUint16(sinfo.RestrictedPingMax[:], server.NoPingLimit)
	sinfo.ExperienceLimits = math.MaxUint8
	sinfo.PrivateTeamLimit = 32
	sinfo.PrivateObserverLimit = 32
	binary.LittleEndian.PutUint32(sinfo.BroadcastGestures[:], 1)
	sinfo.PlayerSkeletons = [4]byte{}
	sinfo.SetLatencyMode(server.LatencyCompensationOff)
	sinfo.SetLatencyDelay(0)
	binary.LittleEndian.PutUint32(sinfo.AudioThreshold[:], 20)
	*memmap.PtrUint32(0x5D4594, 371696) = 0
}
