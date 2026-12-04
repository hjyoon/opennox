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
	Name string
	Fnc  mapSectionFunc
}

type mapSectionFunc func(cf *cryptfile.CryptFile, a1 unsafe.Pointer) error

var (
	noxMapSections = []mapSection{
		{Name: "MapInfo", Fnc: legacy.Nox_server_mapRWMapInfo_42A6E0},
		{Name: "WallMap", Fnc: legacy.ReadWriteMapWallGrid_429B20},
		{Name: "FloorMap", Fnc: legacy.Nox_server_mapRWFloorMap_422230},
		{Name: "SecretWalls", Fnc: legacy.Nox_server_mapRWSecretWalls_4297C0},
		{Name: "DestructableWalls", Fnc: legacy.Nox_server_mapRWDestructableWalls_429530},
		{Name: "WayPoints", Fnc: legacy.Nox_server_mapRWWaypoints_506260},
		{Name: "DebugData", Fnc: nox_server_mapRWDebugData_5060D0},
		{Name: "WindowWalls", Fnc: legacy.Nox_server_mapRWWindowWalls_4292C0},
		{Name: "GroupData", Fnc: legacy.ReadWriteMapGroups_505C30},
		{Name: "ScriptObject", Fnc: nox_server_mapRWScriptObject_505A40},
		{Name: "AmbientData", Fnc: legacy.Nox_server_mapRWAmbientData_429200},
		{Name: "Polygons", Fnc: legacy.Nox_server_mapRWPolygons_428CD0},
		{Name: "MapIntro", Fnc: legacy.Nox_server_mapRWMapIntro_505080},
		{Name: "ScriptData", Fnc: func(cf *cryptfile.CryptFile, a1 unsafe.Pointer) error {
			return noxServer.Nox_server_mapRWScriptData_504F90(cf, a1)
		}},
		{Name: "ObjectTOC", Fnc: legacy.Nox_server_mapRWObjectTOC_428B30},
		{Name: "ObjectData", Fnc: readWriteMapObjectSection_504CF0},
	}
	noxMapSectByName = make(map[string]*mapSection)
)

const mapCRCOffset_5D53A8 = 0x5D53A8 - 0x5D4594

func currentMapCRC_409B00() uint32 {
	return memmap.Uint32(0x5D4594, mapCRCOffset_5D53A8)
}

func setCurrentMapCRC_409B10(crc uint32) {
	if memmap.Uint32(0x5D4594, mapCRCOffset_5D53A8) != crc {
		*memmap.PtrUint32(0x5D4594, mapCRCOffset_5D53A8) = crc
	}
}

func nox_server_mapRWScriptObject_505A40(cf *cryptfile.CryptFile, a1 unsafe.Pointer) (gout error) {
	defer func() {
		if gout != nil {
			log.Printf("nox_server_mapRWScriptObject_505A40: %v (%s)", gout, caller(1))
		}
	}()
	s := noxServer
	fname := datapath.Data(asm.NCobjName)
	// 00505A40 also publishes this path for native prefab qualification and
	// merging. The Go file operations alone leave that native buffer empty.
	nativePath := unsafe.Slice((*byte)(memmap.PtrOff(0x973F18, 30760)), 1024)
	if len(fname) >= len(nativePath) {
		return fmt.Errorf("compiled script path too long: %d", len(fname))
	}
	alloc.StrCopy(nativePath, fname)
	legacy.Set_dword_5d4594_1599644(0)
	if cf.File.Mode() != binfile.ReadOnly {
		cf.WriteU16(1)
		f, err := ifs.Open(fname)
		if os.IsNotExist(err) {
			cf.WriteU32(0)
			return nil
		} else if err != nil {
			mapLog.Println(err)
			return err
		}
		defer f.Close()
		fi, _ := f.Stat()
		sz := fi.Size()
		cf.WriteU32(uint32(sz))
		if sz == 0 {
			return nil
		}
		_, err = io.CopyN(cf, f, sz)
		if err != nil {
			mapLog.Println(err)
			return err
		}
		return nil
	}
	v10, _ := cf.ReadU16()
	if int16(v10) < 1 {
		return fmt.Errorf("unsupported version: %d", v10)
	}
	if !cf.ReadOnly() {
		return fmt.Errorf("unexpected crypt file state")
	}
	f, err := ifs.Create(fname)
	if err != nil {
		mapLog.Println(err)
		return err
	}
	defer f.Close()
	sz, err := cf.ReadU32()
	if err != nil {
		mapLog.Println(err)
		return err
	}
	legacy.Set_dword_5d4594_1599644(int(sz))
	if sz > 0 {
		_, err = io.CopyN(f, cf, int64(sz))
		if err != nil {
			mapLog.Println(err)
			return err
		}
	}
	if sz <= 0 || noxflags.HasGame(noxflags.GameFlag22|noxflags.GameFlag23) {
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
	for i := range noxMapSections {
		sect := &noxMapSections[i]
		noxMapSectByName[sect.Name] = sect
	}
}

func mapReadCryptHeader(cf *cryptfile.CryptFile) (uint32, error) {
	magic, err := cf.ReadU32()
	if err != nil {
		return 0, err
	}
	if magic == 0xFADEBEEF {
		return 0, nil
	}
	if magic != 0xFADEFACE {
		return 0, fmt.Errorf("unexpected magic: 0x%X", magic)
	}
	return cf.ReadAlignedU32()
}

func nox_common_checkMapFile(name string) error {
	path := datapath.Maps(name, name+".map")
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	cf := cryptfile.Global()
	if _, err := mapReadCryptHeader(cf); err != nil {
		return err
	}
	var pbuf [32]byte
	cf.ReadWrite(pbuf[:32])
	if err := legacy.Nox_server_mapRWMapInfo_42A6E0(cf, nil); err != nil {
		return fmt.Errorf("cannot read map info: %q: %w", name, err)
	}
	return nil
}

func (s *Server) nox_xxx_serverParseEntireMap_4CFCE0(cf *cryptfile.CryptFile) error {
	mapLog.Printf("server reading map sections")
	v5a, _ := cf.ReadU32()
	v5b, _ := cf.ReadU32()
	legacy.SetMapWallOffset(v5a, v5b)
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
		if ok, err := nox_xxx_mapReadSection(cf, nil, sect); !ok {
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

func nox_xxx_mapReadSection(cf *cryptfile.CryptFile, a1 unsafe.Pointer, name string) (bool, error) {
	sect, ok := noxMapSectByName[name]
	if !ok {
		mapLog.Printf("unsupported map section: %q", name)
		return false, nil
	}
	if err := sect.Fnc(cf, a1); err != nil {
		return false, fmt.Errorf("cannot parse map section: %q: %w", name, err)
	}
	return true, nil
}

func nox_xxx_mapWriteSectionsMB_426E20(a1 unsafe.Pointer) int {
	cf := cryptfile.Global()
	for _, sect := range noxMapSections {
		buf := make([]byte, 1+len(sect.Name)+1)
		buf[0] = byte(len(sect.Name)) + 1
		copy(buf[1:], sect.Name)
		// The original writer checksums the length and name as separate I/O
		// items; combining them changes its per-call CRC inversion.
		cf.Write(buf[:1])
		cf.Write(buf[1:])
		cf.SectionStart()
		if err := sect.Fnc(cf, a1); err != nil {
			gameLog.Printf("failed to write section: %q: %v", sect.Name, err)
			return 0
		}
		cf.SectionEnd()
	}
	return 1
}

func nox_xxx_mapReadSectionSpecial_426F40(name string, fnc func() int32) error {
	if fnc == nil {
		return errors.New("empty map section function")
	}
	_, ok := noxMapSectByName[name]
	if !ok {
		mapLog.Printf("unsupported map section: %q", name)
		return nil // TODO: why is returns true here?
	}
	if fnc() == 0 {
		return fmt.Errorf("cannot parse map section: %q", name)
	}
	return nil
}

func nox_xxx_mapCliReadAllA(path string) error {
	mapLog.Printf("client reading map: %q", path)
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	cf := cryptfile.Global()
	if _, err := mapReadCryptHeader(cf); err != nil {
		return err
	}
	v9a, _ := cf.ReadU32()
	v9b, _ := cf.ReadU32()
	legacy.SetMapWallOffset(v9a, v9b)
	for {
		sect, err := cf.ReadString8()
		if err != nil {
			return fmt.Errorf("cannot read next section: %w", err)
		}
		mapLog.Printf("section: %q", sect)
		if sect == "" {
			break
		}
		sz, _ := cf.ReadAlignedU32()
		var berr error
		if sect == "ObjectData" {
			berr = nox_xxx_mapReadSectionSpecial_426F40(sect, legacy.Nox_client_mapSpecialRWObjectData_4AC610)
		} else if noxflags.HasGame(noxflags.GameHost) {
			cf.Seek(int64(sz), io.SeekCurrent) // skip section
		} else {
			_, berr = nox_xxx_mapReadSection(cf, nil, sect)
		}
		if berr != nil {
			return berr
		}
	}
	return nil
}

func nox_xxx_mapCliReadAll_4AC2B0(path string) error {
	if path == "" {
		return errors.New("empty map name")
	}
	path = ifs.Normalize(path)
	dir := filepath.Dir(path)
	fname := filepath.Base(path)
	name := strings.TrimSuffix(fname, filepath.Ext(fname))
	if !strings.HasSuffix(strings.TrimRight(dir, "/\\"), name) {
		dir = filepath.Join(common.MapsDir, name)
	}
	fpath := filepath.Join(dir, fname)
	_, err := ifs.Stat(fpath)
	if os.IsNotExist(err) {
		err1 := err
		zname := filepath.Join(dir, name+".nxz")
		if _, err := ifs.Stat(zname); os.IsNotExist(err) {
			return err1
		} else if err != nil {
			return err
		}
		if err := cnxz.DecompressFile(zname, fpath); err != nil {
			return fmt.Errorf("cannot decompress map %q: %w", zname, err)
		}
	} else if err != nil {
		return err
	}
	if err := nox_xxx_mapCliReadAllA(fpath); err != nil {
		return err
	}
	legacy.InitLightningEffects_4BAB30()
	legacy.InitEffectPalette_4B64C0()
	legacy.Nox_xxx_bookSetColor_45AC40()
	legacy.Nox_xxx_colorInit_4C4FD0()
	guiCon.ReloadColors()
	legacy.Sub_445FF0()
	legacy.Sub_470680()
	legacy.Sub_461520()
	legacy.Nox_xxx_tile_486060()
	v2 := noxServer.Players.ByID(int(legacy.ClientPlayerNetCode()))
	v2.ResetPolygonTracking_422140()
	if noxflags.HasGame(noxflags.GameHost) {
		noxClient.preloadLocalPlayerSprites(v2)
	}
	setUseSoloSaveMap_4DB230(0)
	if *memmap.PtrInt32(0x973F18, 3800) < 0 {
		if legacy.Sub_461450() == 1 {
			legacy.Sub_461400()
			legacy.Sub_461440(0)
		}
		legacy.Nox_xxx_cliShowHideTubes_470AA0(0)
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
			item.PosVec = pos
			saveMapObjectAndInventory_51DF90(cf, item)
		} else if objectTypeHasIcon_4E3B80(int(obj.TypeInd)) && saveMapObjectAndInventory_51DF90(cf, obj) == 0 {
			return fmt.Errorf("cannot write upd object %s", obj.String())
		}
	}
	if !noxflags.HasGame(noxflags.GameFlag22) && noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameFlag23) {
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
	// TODO: cannot replace because of struct size mismatch
	//*getSettings2ByInd(0) = server.Settings2{}
	//*getSettings2ByInd(1) = server.Settings2{}
	*(*[58]byte)(unsafe.Pointer(getSettings2ByInd(0))) = [58]byte{}
	*(*[58]byte)(unsafe.Pointer(getSettings2ByInd(1))) = [58]byte{}

	sinfo := getServerSettings()
	*sinfo = server.Settings{}

	*memmap.PtrUint8(0x5D4594, 371684) = 0
	setCurrentSettings2Ind(0)

	*(*uint16)(unsafe.Pointer(&sinfo.RestrictedPingMin)) = math.MaxUint16
	*(*uint16)(unsafe.Pointer(&sinfo.RestrictedPingMax)) = math.MaxUint16
	sinfo.ExperienceLimits = math.MaxUint8
	sinfo.PrivateTeamLimit = 32
	sinfo.PrivateObserverLimit = 32
	*(*uint32)(unsafe.Pointer(&sinfo.BroadcastGestures62)) = 1
	*(*uint32)(unsafe.Pointer(&sinfo.PlayerSkeletons58)) = 0
	*(*uint32)(unsafe.Pointer(&sinfo.LatencyCompensationA66)) = 0
	*(*uint32)(unsafe.Pointer(&sinfo.LatencyCompensationB70)) = 0
	*(*uint32)(unsafe.Pointer(&sinfo.AudioThreshold)) = 20
	*memmap.PtrUint32(0x5D4594, 371696) = 0
}
