package legacy

import (
	"encoding/binary"
	"io"
	"math"
	"os"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenMagic502ED0           = 0xCAFEDEAD
	mapgenArchiveNameBytes      = 64
	mapgenArchiveRecordBytes    = 76
	mapgenArchiveRecordCapacity = 2048
	mapgenPathBufferSize503140  = 0x800

	// GAME.EXE 00502A63 and 00502ABE load the default bytes for the two paths.
	mapgenArchivePathDefaultOffset_75AE0C = 0x75AE0C - 0x5D4594
	mapgenStagingPathDefaultOffset_75AE10 = 0x75AE10 - 0x5D4594

	// GAME.EXE 004D39FF and 004D3A19 store both words of the workspace clock.
	mapgenWorkspaceStartTicksOffset_74EB60 = 0x74EB60 - 0x5D4594

	mapgenWorkspaceDirectoryOffset_97E3C0 = 0x97E3C0 - 0x973F18
	mapgenCurrentScriptPathOffset_97B740  = 0x97B740 - 0x973F18
	mapgenPreviousScriptPathOffset_97CBC0 = 0x97CBC0 - 0x973F18
	mapgenMergedScriptPathOffset_97D3C0   = 0x97D3C0 - 0x973F18

	mapgenPlacedScriptCountOffset_97CB40  = 0x97CB40 - 0x973F18 // 00503E1E stores the incremented count before script qualification.
	mapgenScriptMergeStartedOffset_75ADF0 = 0x75ADF0 - 0x5D4594 // 00503E41 selects the merge path after the first script.

	mapgenPreviousScriptSuffix_5B73B4 = "\\oldObj.obj"
	mapgenMergedScriptSuffix_5B73C0   = "\\blend.obj"
	mapgenAreaArchiveSuffix_5B73CC    = "\\AreaMap.lib"
)

type mapgenPathBuffer [mapgenPathBufferSize503140]byte

// mapgenArchiveRecord is the 502B10 index entry, with a byte-aligned PE32 layout.
type mapgenArchiveRecord struct {
	name       [mapgenArchiveNameBytes]byte // +0x00
	widthBits  [4]byte                      // +0x40
	heightBits [4]byte                      // +0x44
	fileOffset [4]byte                      // +0x48
}

var _ [mapgenArchiveRecordBytes]byte = [unsafe.Sizeof(mapgenArchiveRecord{})]byte{}
var _ [1]byte = [unsafe.Alignof(mapgenArchiveRecord{})]byte{}
var _ [0x40]byte = [unsafe.Offsetof(mapgenArchiveRecord{}.widthBits)]byte{}
var _ [0x44]byte = [unsafe.Offsetof(mapgenArchiveRecord{}.heightBits)]byte{}
var _ [0x48]byte = [unsafe.Offsetof(mapgenArchiveRecord{}.fileOffset)]byte{}

func (r *mapgenArchiveRecord) width() float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(r.widthBits[:]))
}

func (r *mapgenArchiveRecord) height() float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(r.heightBits[:]))
}

func mapgenArchiveRecordAddress(index uint32) unsafe.Pointer {
	return unsafe.Add(unsafe.Pointer(mapArchive.archiveRecords), uintptr(index)*mapgenArchiveRecordBytes)
}

func mapgenArchiveRecordAt(index uint32) *mapgenArchiveRecord {
	return (*mapgenArchiveRecord)(mapgenArchiveRecordAddress(index))
}

func CloseMapgenArchive_502DF0() { closeMapgenArchive_502DF0() }

// InitializeMapgenAreaArchive_4D39F0 opens the area index for map generation.
// GAME.EXE PE32 file offset 0xD39F0.
func InitializeMapgenAreaArchive_4D39F0(directory string) {
	InitializeMapgenAreaArchiveInWorld_4D39F0(directory, GetServer().S())
}

func copyMapgenPath_406780(destination *mapgenPathBuffer, source *byte) {
	// The calls at 00502A7A and 00502AD5 reserve the final byte of the path slot.
	path := destination[:len(destination)-1]
	for i := range path {
		ch := *(*byte)(unsafe.Add(unsafe.Pointer(source), i))
		if ch == 0 {
			clear(path[i:])
			return
		}
		path[i] = ch
	}
}

// setMapgenArchivePath_502A50 closes the current archive before changing paths.
// GAME.EXE PE32 file offset 0x102A50.
func setMapgenArchivePath_502A50(path *byte) int32 {
	closeMapgenArchive_502DF0()
	if path != nil {
		copyMapgenPath_406780(mapStaging.archivePath, path)
		return 1
	}
	mapStaging.archivePath[0] = memmap.Uint8(0x5D4594, mapgenArchivePathDefaultOffset_75AE0C)
	return 0
}

// setMapgenStagingPath_502AB0 updates the second path slot.
// GAME.EXE PE32 file offset 0x102AB0.
func setMapgenStagingPath_502AB0(path *byte) int32 {
	if path != nil {
		copyMapgenPath_406780(mapStaging.stagingPath, path)
		return 1
	}
	mapStaging.stagingPath[0] = memmap.Uint8(0x5D4594, mapgenStagingPathDefaultOffset_75AE10)
	return 0
}

func readAreaArchiveExact(file io.Reader, dst []byte) bool {
	for len(dst) != 0 {
		n, _ := file.Read(dst)
		if n <= 0 || n > len(dst) {
			return false
		}
		dst = dst[n:]
	}
	return true
}

func readAreaArchiveWord(file io.Reader) (uint32, bool) {
	var data [4]byte
	if !readAreaArchiveExact(file, data[:]) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(data[:]), true
}

// mapgenArchiveCoordinateBits reproduces the x87 load and store at 00502D01
// and 00502D1F. Their binary32 result quiets a signaling NaN.
func mapgenArchiveCoordinateBits(bits uint32) uint32 {
	if bits&0x7FFFFFFF > 0x7F800000 {
		return bits | 0x00400000
	}
	return bits
}

var mapgenArchiveAllocate = alloc.CallocC

// readMapgenArchiveIndex_502B10 indexes the saved areas by name and file offset.
// GAME.EXE PE32 file offset 0x102B10.
func readMapgenArchiveIndex_502B10() int32 {
	mapArchive.archiveRecordCount = 0
	if mapStaging.archivePath == nil {
		mapStaging.archivePath = (*mapgenPathBuffer)(mapgenArchiveAllocate(1, mapgenPathBufferSize503140))
	}
	if mapStaging.stagingPath == nil {
		mapStaging.stagingPath = (*mapgenPathBuffer)(mapgenArchiveAllocate(1, mapgenPathBufferSize503140))
	}
	if mapArchive.archiveRecords == nil {
		mapArchive.archiveRecords = (*mapgenArchiveRecord)(mapgenArchiveAllocate(1, mapgenArchiveRecordCapacity*mapgenArchiveRecordBytes))
	}
	if mapStaging.archivePath == nil || mapStaging.stagingPath == nil || mapArchive.archiveRecords == nil {
		return 0
	}
	path := mapStaging.archivePath[:]
	if n := StrLenBytes(path); n == 0 || n == len(path) {
		return 0
	}
	if openMapgenArchive_502DA0(&path[0]) == 0 {
		return 0
	}
	defer closeMapgenArchive_502DF0()
	indexed := readMapgenArchiveEntries_502B10(nativeFileByHandle(mapStaging.archiveHandle), func(entry server.MapgenArchiveEntry) {
		record := mapgenArchiveRecordAt(mapArchive.archiveRecordCount)
		// strcpy overwrites the NUL, leaving the rest of an old slot intact.
		copy(record.name[:], entry.Name)
		record.name[len(entry.Name)] = 0
		binary.LittleEndian.PutUint32(record.widthBits[:], entry.WidthBits)
		binary.LittleEndian.PutUint32(record.heightBits[:], entry.HeightBits)
		binary.LittleEndian.PutUint32(record.fileOffset[:], uint32(entry.FileOffset))
		mapArchive.archiveRecordCount++
	})
	return int32(bool2int(indexed))
}

func readMapgenArchiveEntries_502B10(file io.ReadSeeker, publish func(server.MapgenArchiveEntry)) bool {
	if magic, ok := readAreaArchiveWord(file); !ok || magic != mapgenMagic502ED0 {
		return false
	}
	for count := 0; ; count++ {
		word, ok := readAreaArchiveWord(file)
		if !ok {
			return false
		}
		length := int32(word)
		if length == 0 {
			return true
		}
		if count >= mapgenArchiveRecordCapacity || length < 11 {
			return false
		}
		afterLength, err := file.Seek(0, io.SeekCurrent)
		// The PE32 index obtains this position through signed 32-bit ftell.
		if err != nil || afterLength < 4 || afterLength > math.MaxInt32 {
			return false
		}
		var one [1]byte
		if !readAreaArchiveExact(file, one[:]) || one[0] >= mapgenArchiveNameBytes || length < 11+int32(one[0]) {
			return false
		}
		nameLength := int(one[0])
		var name [mapgenArchiveNameBytes]byte
		if !readAreaArchiveExact(file, name[:nameLength]) {
			return false
		}
		var flags [2]byte
		if !readAreaArchiveExact(file, flags[:]) {
			return false
		}
		x, ok := readAreaArchiveWord(file)
		if !ok {
			return false
		}
		y, ok := readAreaArchiveWord(file)
		if !ok {
			return false
		}
		publish(server.MapgenArchiveEntry{
			Name: alloc.GoStringS(name[:]), WidthBits: mapgenArchiveCoordinateBits(x),
			HeightBits: mapgenArchiveCoordinateBits(y), FileOffset: int32(afterLength - 4),
		})
		if _, err := file.Seek(int64(length-11-int32(nameLength)), io.SeekCurrent); err != nil {
			return false
		}
	}
}

func openMapgenAreaStream(path string) *cryptfile.CryptFile {
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil && !os.IsNotExist(err) {
		binfile.Log.Println(err)
	}
	return file
}

func readMapgenArchiveIndexInWorld_502B10(workspace *server.MapgenWorkspace) bool {
	workspace.Archive = workspace.Archive[:0]
	file := openMapgenAreaStream(workspace.ArchivePath)
	if file == nil {
		return false
	}
	defer file.Close()
	return readMapgenArchiveEntries_502B10(file.File.File, func(entry server.MapgenArchiveEntry) {
		workspace.Archive = append(workspace.Archive, entry)
	})
}

// openMapgenArchive_502DA0 opens or rewinds the shared area file.
// GAME.EXE PE32 file offset 0x102DA0.
func openMapgenArchive_502DA0(path *byte) int32 {
	file := mapStaging.archiveHandle
	if file == nil {
		if err := cryptfile.OpenGlobal(alloc.GoString(path), cryptfile.ReadOnly, -1); err != nil {
			if !os.IsNotExist(err) {
				binfile.Log.Println(err)
			}
			return 0
		}
		file = scriptFile4F5540()
		mapStaging.archiveHandle = file
		if file == nil {
			return 0
		}
	}
	_, _ = nativeFileByHandle(file).Seek(0, io.SeekStart)
	return 1
}

// closeMapgenArchive_502DF0 releases the area file at PE32 offset 0x102DF0.
func closeMapgenArchive_502DF0() unsafe.Pointer {
	handle := mapStaging.archiveHandle
	if handle != nil {
		_ = cryptfile.Close()
		releaseMapgenArchiveFileHandle(handle)
		mapStaging.archiveHandle = nil
	}
	return handle
}

func releaseMapgenArchiveFileHandle(handle unsafe.Pointer) {
	if handle != nil {
		files.Lock()
		delete(files.byHandle, handle)
		files.Unlock()
	}
}

func setMapgenWorkspacePath(offset uintptr, directory, suffix string) string {
	path := memmap.Slice(0x973F18, offset)[:mapgenPathBufferSize503140]
	written := copy(path, directory)
	written += copy(path[written:], suffix)
	path[written] = 0
	return alloc.GoStringS(path[:written+1])
}

// resetMapgenWorkspaceSettings_4D39FA starts the workspace clock and restores
// the original edit defaults. GAME.EXE PE32 file offset 0xD39FA.
func resetMapgenWorkspaceSettings_4D39FA() {
	startMapgenWorkspaceClock_4D39FA()
	resetMapgenTileState_4D3A04()
	ClearLastGeneratedWaypoint_51D0E0()
}

func startMapgenWorkspaceClock_4D39FA() {
	*memmap.PtrUint64(0x5D4594, mapgenWorkspaceStartTicksOffset_74EB60) = PlatformTicks()
}

// resetMapgenWorkspaceWithoutDirectory_4D3AA0 restores the four path prefixes
// used by the nil-directory ABI entry. GAME.EXE PE32 file offset 0xD3AA0.
func resetMapgenWorkspaceWithoutDirectory_4D3AA0() {
	resetMapgenWorkspaceSettings_4D39FA()
	*memmap.PtrUint8(0x973F18, mapgenWorkspaceDirectoryOffset_97E3C0) = memmap.Uint8(0x5D4594, 0x74EB68-0x5D4594)
	*memmap.PtrUint8(0x973F18, 0x97DBC0-0x973F18) = memmap.Uint8(0x5D4594, 0x74EB6C-0x5D4594)
	*memmap.PtrUint8(0x973F18, mapgenPreviousScriptPathOffset_97CBC0) = memmap.Uint8(0x5D4594, 0x74EB70-0x5D4594)
	*memmap.PtrUint8(0x973F18, mapgenMergedScriptPathOffset_97D3C0) = memmap.Uint8(0x5D4594, 0x74EB74-0x5D4594)
	GetServer().ResetMapStaging_5028E0()
}

func initializeMapgenAreaArchive_4D39F0(directory string) int32 {
	return InitializeMapgenAreaArchiveInWorld_4D39F0(directory, nil)
}

// InitializeMapgenAreaArchiveInWorld_4D39F0 prepares the area index and editor state.
func InitializeMapgenAreaArchiveInWorld_4D39F0(directory string, world *server.Server) int32 {
	if len(directory) >= mapgenPathBufferSize503140-len(mapgenAreaArchiveSuffix_5B73CC) {
		return 0
	}
	if world != nil {
		startMapgenWorkspaceClock_4D39FA()
		world.MapgenWorkspace.FloorBrush = defaultMapgenFloorBrushState()
		world.MapgenWorkspace.WallBrush = defaultMapgenWallBrushState()
		resetMapgenPlacementInWorld(world)
		FreeMapStagingInWorld_503F40(world)
		world.MapgenStaging.Selected = false
		ReleaseMapgenScriptWorkspace_4D3C30(world)
		world.MapgenWorkspace.Directory = directory
		world.MapgenWorkspace.ArchivePath = directory + mapgenAreaArchiveSuffix_5B73CC
		world.MapgenWorkspace.DecorRecords = nil
		return int32(bool2int(readMapgenArchiveIndexInWorld_502B10(&world.MapgenWorkspace)))
	}
	resetMapgenWorkspaceSettings_4D39FA()
	setMapgenWorkspacePath(mapgenWorkspaceDirectoryOffset_97E3C0, directory, "")
	previousScript := setMapgenWorkspacePath(mapgenPreviousScriptPathOffset_97CBC0, directory, mapgenPreviousScriptSuffix_5B73B4)
	mergedScript := setMapgenWorkspacePath(mapgenMergedScriptPathOffset_97D3C0, directory, mapgenMergedScriptSuffix_5B73C0)
	_ = ifs.Remove(previousScript)
	_ = ifs.Remove(mergedScript)
	GetServer().ResetMapStaging_5028E0()
	archivePath, release := alloc.CString(directory + mapgenAreaArchiveSuffix_5B73CC)
	defer release()
	setMapgenArchivePath_502A50(archivePath)
	setMapgenStagingPath_502AB0(archivePath)
	result := readMapgenArchiveIndex_502B10()
	legacyWords.mapgenPlacementOrdinal_97CB44 = 0
	*memmap.PtrUint32(0x973F18, mapgenPlacedScriptCountOffset_97CB40) = 0
	*memmap.PtrUint32(0x5D4594, mapgenScriptMergeStartedOffset_75ADF0) = 0
	return result
}

// lookupMapgenArchiveRecord_5029A0 finds a name with the original case folding.
// GAME.EXE PE32 file offset 0x1029A0.
func lookupMapgenArchiveRecord_5029A0(name *byte) int32 {
	if int32(mapArchive.archiveRecordCount) <= 0 {
		return -1
	}
	for i := int32(0); ; {
		record := mapgenArchiveRecordAt(uint32(i))
		if compareLegacyStringBytes(unsafe.Pointer(name), unsafe.Pointer(&record.name[0]), -1) == 0 {
			return i
		}
		i++
		if i >= int32(mapArchive.archiveRecordCount) {
			return -1
		}
	}
}

func mapgenArchiveIndexValid(index int32) bool {
	return index >= 0 && index < int32(mapArchive.archiveRecordCount)
}

func mapgenArchiveIndexValidInWorld(index int32, world *server.Server) bool {
	if world == nil {
		return mapgenArchiveIndexValid(index)
	}
	return index >= 0 && int(index) < len(world.MapgenWorkspace.Archive)
}

func lookupMapgenArchiveRecordInWorld_5029A0(name *byte, world *server.Server) int32 {
	if world == nil {
		return lookupMapgenArchiveRecord_5029A0(name)
	}
	text := alloc.GoString(name)
	for i, entry := range world.MapgenWorkspace.Archive {
		if len(text) != len(entry.Name) {
			continue
		}
		j := 0
		for j < len(text) && foldLegacyStringByte(text[j]) == foldLegacyStringByte(entry.Name[j]) {
			j++
		}
		if j == len(text) {
			return int32(i)
		}
	}
	return -1
}

// mapgenArchiveNameAddress_5029F0 returns the name address, including one past
// the last indexed record. Only a valid index has a name that can be read.
func mapgenArchiveNameAddress_5029F0(index int32) *byte {
	if index < 0 || index > int32(mapArchive.archiveRecordCount) {
		return nil
	}
	return (*byte)(mapgenArchiveRecordAddress(uint32(index)))
}

func selectMapgenArchiveRecordByName_502A30(name *byte) int32 {
	return selectMapgenArchiveRecord_502D70(lookupMapgenArchiveRecord_5029A0(name))
}

func currentMapgenArchivePath_502A90() *byte {
	return mapgenPathIfSet(mapStaging.archivePath)
}

func currentMapgenStagingPath_502AF0() *byte {
	return mapgenPathIfSet(mapStaging.stagingPath)
}

func mapgenPathIfSet(path *mapgenPathBuffer) *byte {
	if path[0] == 0 {
		return nil
	}
	return &path[0]
}

// selectMapgenArchiveRecord_502D70 prepares the selected area.
// GAME.EXE PE32 file offset 0x102D70.
func selectMapgenArchiveRecord_502D70(index int32) int32 {
	return selectMapgenArchiveRecordWithLoader_502D70(index, loadMapgenAreaRecord)
}

func selectMapgenArchiveRecordInWorld_502D70(index int32, world *server.Server) int32 {
	if world == nil {
		return selectMapgenArchiveRecord_502D70(index)
	}
	if !mapgenArchiveIndexValidInWorld(index, world) {
		return 0
	}
	world.MapgenStaging.SelectedIndex, world.MapgenStaging.Selected = uint32(index), true
	return int32(bool2int(loadMapgenAreaRecordInWorld_503830(index, world) == 0))
}

func selectedMapgenArchiveIndex(world *server.Server) uint32 {
	if world == nil {
		return mapgenTileState_97CB60().selectedArchiveIndex
	}
	if !world.MapgenStaging.Selected {
		return math.MaxUint32
	}
	return world.MapgenStaging.SelectedIndex
}

func selectMapgenArchiveRecordWithLoader_502D70(index int32, load func(int32) int32) int32 {
	if !mapgenArchiveIndexValid(index) {
		return 0
	}
	mapgenTileState_97CB60().selectedArchiveIndex = uint32(index)
	// The original selection entry returns 1 when a valid selection fails to load.
	return int32(bool2int(load(index) == 0))
}

// seekMapgenArchiveRecord_502E10 seeks using the file offset at record +0x48.
// GAME.EXE PE32 file offset 0x102E10.
func seekMapgenArchiveRecord_502E10(index int32) unsafe.Pointer {
	if mapStaging.archiveHandle == nil || !mapgenArchiveIndexValid(index) {
		return nil
	}
	record := mapgenArchiveRecordAt(uint32(index))
	offset := int32(binary.LittleEndian.Uint32(record.fileOffset[:]))
	_, _ = nativeFileByHandle(mapStaging.archiveHandle).Seek(int64(offset), io.SeekStart)
	return mapStaging.archiveHandle
}

func seekMapgenArchiveRecordByName_502E50(name *byte) unsafe.Pointer {
	if name == nil {
		return nil
	}
	return seekMapgenArchiveRecord_502E10(lookupMapgenArchiveRecord_5029A0(name))
}

func mapgenArchiveWidth_502E70(index int32) float64 {
	if !mapgenArchiveIndexValid(index) {
		return -1
	}
	return float64(mapgenArchiveRecordAt(uint32(index)).width())
}

func mapgenArchiveHeight_502EA0(index int32) float64 {
	if !mapgenArchiveIndexValid(index) {
		return -1
	}
	return float64(mapgenArchiveRecordAt(uint32(index)).height())
}

func mapgenArchiveWidthInWorld_502E70(index int32, world *server.Server) float64 {
	if world == nil {
		return mapgenArchiveWidth_502E70(index)
	}
	if !mapgenArchiveIndexValidInWorld(index, world) {
		return -1
	}
	return float64(math.Float32frombits(world.MapgenWorkspace.Archive[index].WidthBits))
}

func mapgenArchiveHeightInWorld_502EA0(index int32, world *server.Server) float64 {
	if world == nil {
		return mapgenArchiveHeight_502EA0(index)
	}
	if !mapgenArchiveIndexValidInWorld(index, world) {
		return -1
	}
	return float64(math.Float32frombits(world.MapgenWorkspace.Archive[index].HeightBits))
}

type mapgenAreaLoadOps503830 struct {
	freeStaging func()
	open        func() bool
	seek        func(int32) bool
	read        func() bool
	close       func()
}

func loadMapgenAreaRecord(index int32) int32 {
	return loadMapgenAreaRecordInWorld_503830(index, nil)
}

func loadMapgenAreaRecordInWorld_503830(index int32, world *server.Server) int32 {
	if world == nil {
		return loadMapgenAreaRecordWithOps_503830(index, mapgenAreaLoadOps503830{
			freeStaging: func() { GetServer().FreeMapStaging_503F40() },
			open:        func() bool { return openMapgenArchive_502DA0((*byte)(unsafe.Pointer(mapStaging.archivePath))) != 0 },
			seek:        func(index int32) bool { return seekMapgenArchiveRecord_502E10(index) != nil },
			read:        mapgenLoadCurrent503830,
			close:       func() { closeMapgenArchive_502DF0() },
		})
	}
	var file *cryptfile.CryptFile
	var raw *binfile.File
	return loadMapgenAreaRecordWithOpsInWorld_503830(index, mapgenAreaLoadOps503830{
		freeStaging: func() { FreeMapStagingInWorld_503F40(world) },
		open: func() bool {
			file = openMapgenAreaStream(world.MapgenWorkspace.ArchivePath)
			if file == nil {
				return false
			}
			raw = file.File.File
			return true
		},
		seek: func(index int32) bool {
			_, _ = raw.Seek(int64(world.MapgenWorkspace.Archive[index].FileOffset), io.SeekStart)
			return true
		},
		read: func() bool {
			return mapgenLoadCurrentInWorld_503830(file, world)
		},
		close: func() {
			_ = file.Close()
			if raw != nil {
				releaseMapgenArchiveFileHandle(raw.Handle)
			}
		},
	}, world)
}

func loadMapgenAreaRecordWithOps_503830(index int32, ops mapgenAreaLoadOps503830) int32 {
	return loadMapgenAreaRecordWithOpsInWorld_503830(index, ops, nil)
}

func loadMapgenAreaRecordWithOpsInWorld_503830(index int32, ops mapgenAreaLoadOps503830, world *server.Server) int32 {
	if !mapgenArchiveIndexValidInWorld(index, world) {
		return 0
	}
	ops.freeStaging()
	if world == nil {
		resetStagedMapLoadSentinel_75ADE8()
		mapArchive.compiledScriptSize_75AE30 = 0
	} else {
		world.MapgenStaging.Loaded = false
		world.MapgenStaging.ScriptSize = 0
		world.MapgenStaging.ScriptPayload = nil
	}
	var loaded int32
	if ops.open() && ops.seek(index) && ops.read() {
		if world != nil {
			stage := &world.MapgenStaging
			stage.ArchiveIndex, stage.Loaded, stage.PlacementFlag = uint32(index), true, 0
			stage.SelectedIndex, stage.Selected = uint32(index), true
		} else {
			mapStaging.loadedArchiveIndex, mapStaging.placementFlag = uint32(index), 0
			mapgenTileState_97CB60().selectedArchiveIndex = uint32(index)
		}
		loaded = 1
	}
	ops.close()
	return loaded
}
