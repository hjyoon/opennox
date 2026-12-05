package opennox

import (
	"errors"
	"fmt"
	"image"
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
	Name     string
	Transfer mapSectionFunc
}

type mapSectionFunc func(cf *cryptfile.CryptFile, region unsafe.Pointer) error

var (
	// GAME.EXE dispatches map sections from the name/function table at 0x598218.
	mapSections = []mapSection{
		{Name: "MapInfo", Transfer: legacy.Nox_server_mapRWMapInfo_42A6E0},
		{Name: "WallMap", Transfer: legacy.ReadWriteMapWallGrid_429B20},
		{Name: "FloorMap", Transfer: legacy.Nox_server_mapRWFloorMap_422230},
		{Name: "SecretWalls", Transfer: legacy.Nox_server_mapRWSecretWalls_4297C0},
		{Name: "DestructableWalls", Transfer: legacy.Nox_server_mapRWDestructableWalls_429530},
		{Name: "WayPoints", Transfer: legacy.Nox_server_mapRWWaypoints_506260},
		{Name: "DebugData", Transfer: nox_server_mapRWDebugData_5060D0},
		{Name: "WindowWalls", Transfer: legacy.Nox_server_mapRWWindowWalls_4292C0},
		{Name: "GroupData", Transfer: legacy.ReadWriteMapGroups_505C30},
		{Name: "ScriptObject", Transfer: readWriteMapScriptObject_505A40},
		{Name: "AmbientData", Transfer: legacy.Nox_server_mapRWAmbientData_429200},
		{Name: "Polygons", Transfer: legacy.Nox_server_mapRWPolygons_428CD0},
		{Name: "MapIntro", Transfer: legacy.Nox_server_mapRWMapIntro_505080},
		{Name: "ScriptData", Transfer: func(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
			return noxServer.Nox_server_mapRWScriptData_504F90(cf, region)
		}},
		{Name: "ObjectTOC", Transfer: legacy.Nox_server_mapRWObjectTOC_428B30},
		{Name: "ObjectData", Transfer: readWriteMapObjectSection_504CF0},
	}
	mapSectionsByName = make(map[string]*mapSection)
)

const currentMapCRCOffset_5D53A8 = 0x5D53A8 - 0x5D4594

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

func readWriteMapScriptObject_505A40(cf *cryptfile.CryptFile, _ unsafe.Pointer) (resultErr error) {
	defer func() {
		if resultErr != nil {
			log.Printf("nox_server_mapRWScriptObject_505A40: %v (%s)", resultErr, caller(1))
		}
	}()
	s := noxServer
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
		cf.WriteU16(1)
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
		_, err = io.CopyN(cf, f, scriptSize)
		if err != nil {
			mapLog.Println(err)
			return err
		}
		return nil
	}
	sectionVersion, _ := cf.ReadU16()
	if int16(sectionVersion) < 1 {
		return fmt.Errorf("unsupported version: %d", sectionVersion)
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
		_, err = io.CopyN(f, cf, int64(scriptSize))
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
	if err := s.noxScript.ReadScript(f); err != nil {
		return fmt.Errorf("cannot read scripts: %w", err)
	}
	return nil
}

func init() {
	for i := range mapSections {
		sect := &mapSections[i]
		mapSectionsByName[sect.Name] = sect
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

func nox_common_checkMapFile(name string) error {
	path := datapath.Maps(name, name+".map")
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	mapFile := cryptfile.Global()
	if _, err := readMapHeaderCRC_4AC458(mapFile); err != nil {
		return err
	}
	var prefixBeforeMapInfo [32]byte
	mapFile.ReadWrite(prefixBeforeMapInfo[:])
	if err := legacy.Nox_server_mapRWMapInfo_42A6E0(mapFile, nil); err != nil {
		return fmt.Errorf("cannot read map info: %q: %w", name, err)
	}
	return nil
}

func (s *Server) readServerMap_4CFCE0(cf *cryptfile.CryptFile) error {
	mapLog.Printf("server reading map sections")
	wallOffsetX, _ := cf.ReadU32()
	wallOffsetY, _ := cf.ReadU32()
	legacy.SetMapWallOffset(wallOffsetX, wallOffsetY)
	for {
		sect, err := cf.ReadString8()
		if err != nil {
			return fmt.Errorf("cannot read next section: %w", err)
		}
		mapLog.Printf("section: %q", sect)
		if sect == "" {
			break
		}
		_, _ = cf.ReadAlignedU32() // skip size
		if ok, err := readMapSection_426EA0(cf, nil, sect); !ok {
			if err != nil {
				return err
			}
			obj := s.NewObjectByTypeID(sect)
			if obj == nil {
				return fmt.Errorf("cannot decode map object: invalid type: %q", sect)
			}
			if err := obj.CallXfer(nil); err != nil {
				return fmt.Errorf("cannot decode map object: %q: %w", sect, err)
			}
			legacy.Nox_xxx_servMapLoadPlaceObj_4F3F50(obj, nil, nil)
		}
	}
	if s.WPs.ResolvePendingWaypointLinks_579CA0() == 0 {
		return errors.New("sub_579CA0 failed")
	}
	s.AttachPending()
	if noxflags.HasGame(noxflags.GameHost) {
		s.PublishPendingWaypoints_5799C0()
		s.ObjectsAddPending()
	}
	return nil
}

func readMapSection_426EA0(cf *cryptfile.CryptFile, region unsafe.Pointer, name string) (bool, error) {
	sect, ok := mapSectionsByName[name]
	if !ok {
		mapLog.Printf("unsupported map section: %q", name)
		return false, nil
	}
	if err := sect.Transfer(cf, region); err != nil {
		return false, fmt.Errorf("cannot parse map section: %q: %w", name, err)
	}
	return true, nil
}

func writeMapSections_426E20(region unsafe.Pointer) int {
	cf := cryptfile.Global()
	for _, sect := range mapSections {
		sectionNameRecord := make([]byte, 1+len(sect.Name)+1)
		sectionNameRecord[0] = byte(len(sect.Name)) + 1
		copy(sectionNameRecord[1:], sect.Name)
		// The original writer checksums the length and name as separate I/O
		// items; combining them changes its per-call CRC inversion.
		cf.Write(sectionNameRecord[:1])
		cf.Write(sectionNameRecord[1:])
		cf.SectionStart()
		if err := sect.Transfer(cf, region); err != nil {
			gameLog.Printf("failed to write section: %q: %v", sect.Name, err)
			return 0
		}
		cf.SectionEnd()
	}
	return 1
}

func readMapSectionWithOverride_426F40(name string, readOverride func() int32) error {
	if readOverride == nil {
		return errors.New("empty map section function")
	}
	_, ok := mapSectionsByName[name]
	if !ok {
		mapLog.Printf("unsupported map section: %q", name)
		return nil // GAME.EXE leaves the error flag clear when the name is absent.
	}
	if readOverride() == 0 {
		return fmt.Errorf("cannot parse map section: %q", name)
	}
	return nil
}

// readClientMapSections_4AC432 opens the decrypted map stream and dispatches
// its sections. GAME.EXE PE32 file offset 0xAC432.
func readClientMapSections_4AC432(mapPath string) error {
	mapLog.Printf("client reading map: %q", mapPath)
	if err := cryptfile.OpenGlobal(mapPath, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	mapFile := cryptfile.Global()
	if _, err := readMapHeaderCRC_4AC458(mapFile); err != nil {
		return err
	}
	// GAME.EXE 004AC4A0 and 004AC4AC read the wall grid origin.
	wallOriginX, _ := mapFile.ReadU32()
	wallOriginY, _ := mapFile.ReadU32()
	legacy.SetMapWallOffset(wallOriginX, wallOriginY)
	for {
		sectionName, err := mapFile.ReadString8()
		if err != nil {
			return fmt.Errorf("cannot read next section: %w", err)
		}
		mapLog.Printf("section: %q", sectionName)
		if sectionName == "" {
			break
		}
		sectionPayloadSize, _ := mapFile.ReadAlignedU32() // GAME.EXE 004AC4F2.
		var sectionErr error
		switch {
		case sectionName == "ObjectData":
			// GAME.EXE 004AC52C binds the client ObjectData reader for both roles.
			sectionErr = readMapSectionWithOverride_426F40(sectionName, legacy.Nox_client_mapSpecialRWObjectData_4AC610)
		case noxflags.HasGame(noxflags.GameHost):
			// The local server already loaded this section. GAME.EXE 004AC561 skips its payload.
			mapFile.Seek(int64(sectionPayloadSize), io.SeekCurrent)
		default:
			_, sectionErr = readMapSection_426EA0(mapFile, nil, sectionName)
		}
		if sectionErr != nil {
			return sectionErr
		}
	}
	return nil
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

// loadClientMap_4AC2B0 unpacks a sibling archive when needed, reads the map,
// and refreshes the client display state. GAME.EXE PE32 file offset 0xAC2B0.
func loadClientMap_4AC2B0(mapFilename string) error {
	if mapFilename == "" {
		return errors.New("empty map name")
	}
	mapPath := ifs.Normalize(clientMapPath_4AC2D6(mapFilename))
	_, mapStatErr := ifs.Stat(mapPath)
	if os.IsNotExist(mapStatErr) {
		// GAME.EXE 004AC3EC keeps the directory and stem when it adds .nxz.
		archivePath := mapArchivePath(mapPath)
		if _, err := ifs.Stat(archivePath); os.IsNotExist(err) {
			return mapStatErr
		} else if err != nil {
			return err
		}
		if err := cnxz.DecompressFile(archivePath, mapPath); err != nil {
			return fmt.Errorf("cannot decompress map %q: %w", archivePath, err)
		}
	} else if mapStatErr != nil {
		return mapStatErr
	}
	if err := readClientMapSections_4AC432(mapPath); err != nil {
		return err
	}
	// GAME.EXE 004AC584 starts the display refresh after the stream closes.
	legacy.InitLightningEffects_4BAB30()
	legacy.InitEffectPalette_4B64C0()
	legacy.InitBookTextColors_45AC40()
	legacy.InitSentryPalette_4C4FD0()
	guiCon.ReloadColors()
	legacy.RefreshQuitMenuColors_445FF0()
	legacy.ClearRankObjectiveCarriers_470680()
	legacy.RefreshPlayerSpriteColors_461520()
	legacy.InvalidateFloorBuffer_486060()
	localPlayerNetCode := legacy.ClientPlayerNetCode() // GAME.EXE 004AC5B6 reads 0085319C.
	localPlayer := noxServer.Players.ByID(int(localPlayerNetCode))
	localPlayer.ResetPolygonTracking_422140()
	if noxflags.HasGame(noxflags.GameHost) {
		noxClient.preloadLocalPlayerSprites(localPlayer)
	}
	setUseSoloSaveMap_4DB230(0)
	// GAME.EXE 004AC5D7 tests the high bit of the map metadata flags for chat.
	if mapModeFlags := memmap.Int32(0x973F18, legacy.MapMetadataModeFlagsOffset_974DF0); mapModeFlags < 0 {
		if legacy.QuickbarRestorePending_461450() == 1 {
			legacy.RestoreQuickbarBackup_461400()
			legacy.SetQuickbarRestorePending_461440(0)
		}
		legacy.SetFloatingPlayerTubesVisible_470AA0(0)
	}
	return nil
}

func readMapObjectSection_504CF0(cf *cryptfile.CryptFile, region unsafe.Pointer, regionBounds unsafe.Pointer) error {
	s := noxServer
	typeCode, _ := cf.ReadU16()
	if typeCode == 0 {
		return nil
	}
	for {
		_, _ = cf.ReadAlignedU32()
		typeIndex := mapObjectTypeIndexForCode_42C2B0(typeCode)
		typ := s.Types.ByInd(typeIndex)
		if typ == nil {
			cf.Close()
			return fmt.Errorf("cannot find object with type: %d", typeIndex)
		}
		obj := s.Objs.NewObject(typ)
		var transferBounds unsafe.Pointer
		if region != nil {
			transferBounds = regionBounds
		}
		if err := obj.CallXfer(transferBounds); err != nil {
			cf.Close()
			return fmt.Errorf("xfer decode failed for %s: %w", typ.String(), err)
		}
		var (
			restoreDecay bool
			decayFrames  int
		)
		if obj.Flags().Has(object.FlagTransient) {
			decayFrames = int(obj.LifetimeStartFrame)
			restoreDecay = true
		}
		var placementOffset *ntype.Point32
		if region != nil {
			placementOffset = (*ntype.Point32)(regionBounds)
		}
		if legacy.Nox_xxx_servMapLoadPlaceObj_4F3F50(obj, nil, placementOffset) == 1 && restoreDecay {
			legacy.Nox_xxx_unitSetDecayTime_511660(obj, decayFrames)
		}
		typeCode, _ = cf.ReadU16()
		if typeCode == 0 {
			return nil
		}
	}
}

func writeMapObjectSection_504CF0(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	s := noxServer
	for it := s.Objs.First(); it != nil; it = it.Next() {
		pos := it.Pos()
		if region == nil || mapRegionContainsPoint_4280E0(image.Point{X: int(pos.X), Y: int(pos.Y)}, region) {
			if objectTypeHasIcon_4E3B80(int(it.TypeInd)) && saveMapObjectAndInventory_51DF90(cf, it) == 0 {
				return fmt.Errorf("cannot write object %s", it.String())
			}
		}
	}
	for obj := s.Objs.MissileList; obj != nil; obj = obj.Next() {
		if region != nil {
			pos := obj.Pos()
			if !mapRegionContainsPoint_4280E0(image.Point{X: int(pos.X), Y: int(pos.Y)}, region) {
				continue
			}
		}
		if obj.Class().Has(object.ClassWeapon) && obj.SubClass()&0x40 != 0 {
			pos := obj.Pos()
			item := obj.FirstItem()
			item.WorldPosition = pos
			saveMapObjectAndInventory_51DF90(cf, item)
		} else if objectTypeHasIcon_4E3B80(int(obj.TypeInd)) && saveMapObjectAndInventory_51DF90(cf, obj) == 0 {
			return fmt.Errorf("cannot write upd object %s", obj.String())
		}
	}
	if !noxflags.HasGame(noxflags.GameMapEditor) && noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameMapGeneration) {
		if err := s.saveClientObjects51DED0(cf); err != nil {
			return fmt.Errorf("write client-only objects: %w", err)
		}
	}
	if err := cf.WriteU16(0); err != nil {
		return fmt.Errorf("write object terminator: %w", err)
	}
	return nil
}

func mapRegionContainsPoint_4280E0(pt image.Point, region unsafe.Pointer) bool {
	corners := unsafe.Slice((*int32)(region), 8)
	if pt.X < int(corners[2]) || pt.X > int(corners[4]) {
		return false
	}
	if pt.Y < int(corners[1]) || pt.Y > int(corners[7]) {
		return false
	}
	if pt.Y > int(corners[3]) {
		if pt.X < int(corners[2])+pt.Y-int(corners[3]) {
			return false
		}
	} else if pt.X < int(corners[0])+int(corners[1])-pt.Y {
		return false
	}
	if pt.Y > int(corners[5]) {
		if pt.X > int(corners[4])+int(corners[5])-pt.Y {
			return false
		}
	} else if pt.X > int(corners[0])+pt.Y-int(corners[1]) {
		return false
	}
	return true
}

func readWriteMapObjectSection_504CF0(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	if vers, _ := cf.ReadWriteU16(1); vers > 1 {
		return fmt.Errorf("wrong section version: %d", int(vers))
	}
	regionBounds, free := alloc.Malloc(16)
	defer free()
	if region != nil {
		legacy.MapRegionBounds_428170(region, regionBounds)
	}
	if cf.ReadOnly() {
		return readMapObjectSection_504CF0(cf, region, regionBounds)
	}
	return writeMapObjectSection_504CF0(cf, region)
}

func (s *Server) ResetMapStaging_5028E0() {
	legacy.SetLoadedMapgenArchiveIndex_75AD8C(math.MaxUint32)
	*memmap.PtrUint32(0x5D4594, 1599572) = math.MaxUint32
	legacy.SetMapStagingPlacementFlag_75AD88(0)
	legacy.SetStagedMapObjectHead_75ADC8(nil)
	*memmap.PtrUint32(0x5D4594, 1599544) = 0
	legacy.SetStagedMapWallHead_75ADC0(nil)
	*memmap.PtrUint32(0x5D4594, 1599536) = 0
	legacy.SetStagedMapFloorTileHead_75ADD8(nil)
	*memmap.PtrUint32(0x5D4594, 1599560) = 0
	legacy.SetStagedMapWaypointHead_75ADD0(nil)
	*memmap.PtrUint32(0x5D4594, 1599552) = 0
	s.MapGroups.StagedGroups = nil
	*memmap.PtrUint32(0x5D4594, 1599568) = 0
	*memmap.PtrUint32(0x5D4594, 1599484) = 0
	*memmap.PtrUint32(0x5D4594, 1599488) = 0
	*memmap.PtrUint32(0x5D4594, 1599492) = 0
	*memmap.PtrUint32(0x5D4594, 1599496) = 0
	alloc.Memset(memmap.PtrOff(0x5D4594, 1599500), 0, 32)
	if legacy.GetMapgenArchivePathBuffer_75ADF8() == nil {
		p, _ := alloc.Malloc(2048)
		legacy.SetMapgenArchivePathBuffer_75ADF8(p)
	}
	if legacy.GetMapgenStagingPathBuffer_75ADFC() == nil {
		p, _ := alloc.Malloc(2048)
		legacy.SetMapgenStagingPathBuffer_75ADFC(p)
	}
}

func (s *Server) FreeMapStaging_503F40() {
	{
		var next unsafe.Pointer
		for node := legacy.GetStagedMapObjectHead_75ADC8(); node != nil; node = next {
			next = legacy.MapObjectListNodeNext5048A0(node)
			if legacy.GetMapStagingPlacementFlag_75AD88() == 0 {
				s.Objs.FreeObject(legacy.MapObjectListNodeObject5048A0(node))
			}
			legacy.FreeMapObjectListNode5048A0(node)
		}
		legacy.SetStagedMapObjectHead_75ADC8(nil)
	}

	freePayloads := legacy.GetMapStagingPlacementFlag_75AD88() == 0
	legacy.FreeMapgenWaypointList503F40(freePayloads)
	legacy.FreeMapgenTileList503F40()
	legacy.FreeMapgenWallList503F40(freePayloads)

	{
		var next *server.MapGroupRef
		for it := s.MapGroups.StagedGroups; it != nil; it = next {
			next = it.Next
			if legacy.GetMapStagingPlacementFlag_75AD88() == 0 {
				var next2 *server.MapGroupItem
				for it2 := it.Group.Items; it2 != nil; it2 = next2 {
					next2 = it2.NextItem
					s.MapGroups.AllocItem.FreeObjectFirst(it2)
				}
				s.MapGroups.AllocGroup.FreeObjectFirst(it.Group)
			}
			alloc.Free(it)
		}
	}
	*memmap.PtrUint32(0x5D4594, 1599568) = 0
	s.MapGroups.StagedGroups = nil
	s.ResetMapStaging_5028E0()
}

func nox_xxx_mapSetDataDefault_416500() {
	// Clear the packed records at 0062F048 using their PE32 stride.
	var emptySettings [server.SettingsRecordSizePE32]byte
	*(*[server.SettingsRecordSizePE32]byte)(unsafe.Pointer(gameSettingsRecord_416590(server.GameSettingsLiveRecordIndex))) = emptySettings
	*(*[server.SettingsRecordSizePE32]byte)(unsafe.Pointer(gameSettingsRecord_416590(server.GameSettingsOptionsRecordIndex))) = emptySettings

	sinfo := getServerSettings()
	*sinfo = server.Settings{}

	*memmap.PtrUint8(0x5D4594, 371684) = 0
	setActiveGameSettingsIndex_62F17C(server.GameSettingsLiveRecordIndex)

	*(*uint16)(unsafe.Pointer(&sinfo.RestrictedPingMin)) = math.MaxUint16
	*(*uint16)(unsafe.Pointer(&sinfo.RestrictedPingMax)) = math.MaxUint16
	sinfo.ExperienceLimits = math.MaxUint8
	sinfo.PrivateTeamLimit = 32
	sinfo.PrivateObserverLimit = 32
	*(*uint32)(unsafe.Pointer(&sinfo.BroadcastGestures)) = 1
	*(*uint32)(unsafe.Pointer(&sinfo.PlayerSkeletons)) = 0
	*(*uint32)(unsafe.Pointer(&sinfo.LatencyCompensationMode)) = 0
	*(*uint32)(unsafe.Pointer(&sinfo.LatencyCompensationDelay)) = 0
	*(*uint32)(unsafe.Pointer(&sinfo.AudioThreshold)) = 20
	*memmap.PtrUint32(0x5D4594, 371696) = 0
}
