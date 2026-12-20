package legacy

import (
	"encoding/binary"
	"io"
	"math"
	"os"
	"runtime"
	"strconv"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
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

	mapgenPlacedScriptCountOffset_97CB40  = 0x97CB40 - 0x973F18 // 00503E11 increments it before script qualification.
	mapgenScriptMergeStartedOffset_75ADF0 = 0x75ADF0 - 0x5D4594 // 00503E41 selects the merge path after the first script.

	mapgenPreviousScriptSuffix_5B73B4 = "\\oldObj.obj"
	mapgenMergedScriptSuffix_5B73C0   = "\\blend.obj"
	mapgenAreaArchiveSuffix_5B73CC    = "\\AreaMap.lib"
)

// mapgenArchiveRecord is the 502B10 index entry, with a byte-aligned PE32 layout.
type mapgenArchiveRecord struct {
	name       [mapgenArchiveNameBytes]byte // +0x00
	widthBits  [4]byte                      // +0x40
	heightBits [4]byte                      // +0x44
	fileOffset [4]byte                      // +0x48
}

var _ [mapgenArchiveRecordBytes]byte = [unsafe.Sizeof(mapgenArchiveRecord{})]byte{}
var _ [0x40]byte = [unsafe.Offsetof(mapgenArchiveRecord{}.widthBits)]byte{}
var _ [0x44]byte = [unsafe.Offsetof(mapgenArchiveRecord{}.heightBits)]byte{}
var _ [0x48]byte = [unsafe.Offsetof(mapgenArchiveRecord{}.fileOffset)]byte{}

func (r *mapgenArchiveRecord) width() float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(r.widthBits[:]))
}

func (r *mapgenArchiveRecord) height() float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(r.heightBits[:]))
}

func mapgenArchiveRecordAddress(records unsafe.Pointer, index uint32) unsafe.Pointer {
	return unsafe.Add(records, uintptr(index)*mapgenArchiveRecordBytes)
}

func mapgenArchiveRecordAt(index uint32) *mapgenArchiveRecord {
	return (*mapgenArchiveRecord)(mapgenArchiveRecordAddress(mapArchive.archiveRecords, index))
}

func CloseMapgenArchive_502DF0() { closeMapgenArchive_502DF0() }

// InitializeMapgenAreaArchive_4D39F0 opens the area index for map generation.
// GAME.EXE PE32 file offset 0xD39F0.
func InitializeMapgenAreaArchive_4D39F0(directory string) {
	initializeMapgenAreaArchive_4D39F0(directory)
}

func copyMapgenPath_406780(destination unsafe.Pointer, source *byte) {
	// The calls at 00502A7A and 00502AD5 reserve the final byte of the path slot.
	path := unsafe.Slice((*byte)(destination), mapgenPathBufferSize503140-1)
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
	*(*byte)(mapStaging.archivePath) = memmap.Uint8(0x5D4594, mapgenArchivePathDefaultOffset_75AE0C)
	return 0
}

// setMapgenStagingPath_502AB0 updates the second path slot.
// GAME.EXE PE32 file offset 0x102AB0.
func setMapgenStagingPath_502AB0(path *byte) int32 {
	if path != nil {
		copyMapgenPath_406780(mapStaging.stagingPath, path)
		return 1
	}
	*(*byte)(mapStaging.stagingPath) = memmap.Uint8(0x5D4594, mapgenStagingPathDefaultOffset_75AE10)
	return 0
}

func readAreaArchiveExact(file unsafe.Pointer, dst []byte) bool {
	for len(dst) != 0 {
		n, _ := nativeFileByHandle(file).Read(dst)
		if n <= 0 || n > len(dst) {
			return false
		}
		dst = dst[n:]
	}
	return true
}

func readAreaArchiveWord(file unsafe.Pointer) (uint32, bool) {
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
		mapStaging.archivePath = mapgenArchiveAllocate(1, mapgenPathBufferSize503140)
	}
	if mapStaging.stagingPath == nil {
		mapStaging.stagingPath = mapgenArchiveAllocate(1, mapgenPathBufferSize503140)
	}
	if mapArchive.archiveRecords == nil {
		mapArchive.archiveRecords = mapgenArchiveAllocate(1, mapgenArchiveRecordCapacity*mapgenArchiveRecordBytes)
	}
	if mapStaging.archivePath == nil || mapStaging.stagingPath == nil || mapArchive.archiveRecords == nil {
		return 0
	}
	archivePath := (*byte)(mapStaging.archivePath)
	path := unsafe.Slice(archivePath, mapgenPathBufferSize503140)
	if n := StrLenBytes(path); n == 0 || n == len(path) {
		return 0
	}
	if openMapgenArchive_502DA0(archivePath) == 0 {
		return 0
	}
	defer closeMapgenArchive_502DF0()
	if magic, ok := readAreaArchiveWord(mapStaging.archiveHandle); !ok || magic != mapgenMagic502ED0 {
		return 0
	}
	for {
		word, ok := readAreaArchiveWord(mapStaging.archiveHandle)
		if !ok {
			return 0
		}
		length := int32(word)
		if length == 0 {
			return 1
		}
		if mapArchive.archiveRecordCount >= mapgenArchiveRecordCapacity || length < 11 {
			return 0
		}
		afterLength, err := nativeFileByHandle(mapStaging.archiveHandle).Seek(0, io.SeekCurrent)
		if err != nil {
			return 0
		}
		afterLength = mapgenArchiveNativeLong(afterLength)
		if afterLength < 4 || uint64(afterLength-4) > math.MaxUint32 {
			return 0
		}
		var one [1]byte
		if !readAreaArchiveExact(mapStaging.archiveHandle, one[:]) || one[0] >= mapgenArchiveNameBytes || length < 11+int32(one[0]) {
			return 0
		}
		nameLength := int(one[0])
		var name [mapgenArchiveNameBytes]byte
		if !readAreaArchiveExact(mapStaging.archiveHandle, name[:nameLength]) {
			return 0
		}
		var flags [2]byte
		if !readAreaArchiveExact(mapStaging.archiveHandle, flags[:]) {
			return 0
		}
		x, ok := readAreaArchiveWord(mapStaging.archiveHandle)
		if !ok {
			return 0
		}
		y, ok := readAreaArchiveWord(mapStaging.archiveHandle)
		if !ok {
			return 0
		}
		record := mapgenArchiveRecordAt(mapArchive.archiveRecordCount)
		// Consume the declared bytes, but emulate strcpy's embedded-NUL stop
		// and leave the remainder of the existing 64-byte name slot intact.
		n := StrLenBytes(name[:])
		copy(record.name[:], name[:n+1])
		binary.LittleEndian.PutUint32(record.widthBits[:], mapgenArchiveCoordinateBits(x))
		binary.LittleEndian.PutUint32(record.heightBits[:], mapgenArchiveCoordinateBits(y))
		binary.LittleEndian.PutUint32(record.fileOffset[:], uint32(afterLength-4))
		mapArchive.archiveRecordCount++
		if _, err := nativeFileByHandle(mapStaging.archiveHandle).Seek(int64(length-11-int32(nameLength)), io.SeekCurrent); err != nil {
			return 0
		}
	}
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
		// Release the borrowed handle after closing its backing stream.
		files.Lock()
		delete(files.byHandle, handle)
		files.Unlock()
		mapStaging.archiveHandle = nil
	}
	return handle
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
	*memmap.PtrUint64(0x5D4594, mapgenWorkspaceStartTicksOffset_74EB60) = PlatformTicks()
	// This PE32 block includes the wall brush at 0097CB84.
	clear(mapgenTileInitState()[:])
	legacyWords.mapgenSelectedVariant_97CB68 = 0
	floorEditorState.brushMode = 0
	floorEditorState.edgeTile = 255
	floorEditorState.edgeVariation = 0
	legacyWords.mapgenWallRebuildMode_97CB78 = 1
	mapArchive.mergeWalls = 1
	mapArchive.repeatWalls = 1
	legacyAddressableWords.mapgenSelectedObjectTypeIndex_97CB90 = 0
	legacyAddressableWords.mapgenNextObjectExtent_97CB94 = 1
	mapArchive.selectedArchiveIndex = ^uint32(0)
	*memmap.PtrUint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C) = 2
	ClearLastGeneratedWaypoint_51D0E0()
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
	if len(directory) >= mapgenPathBufferSize503140-len(mapgenAreaArchiveSuffix_5B73CC) {
		return 0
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

func mapgenArchiveNativeLong(n int64) int64 {
	if runtime.GOOS == "windows" || strconv.IntSize == 32 {
		return int64(int32(n))
	}
	return n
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

// selectMapgenArchiveRecord_502D70 prepares the selected area.
// GAME.EXE PE32 file offset 0x102D70.
func selectMapgenArchiveRecord_502D70(index int32) int32 {
	return selectMapgenArchiveRecordWithLoader_502D70(index, loadMapgenAreaRecord)
}

func selectMapgenArchiveRecordWithLoader_502D70(index int32, load func(int32) int32) int32 {
	if !mapgenArchiveIndexValid(index) {
		return 0
	}
	mapArchive.selectedArchiveIndex = uint32(index)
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
	offset := binary.LittleEndian.Uint32(record.fileOffset[:])
	_, _ = nativeFileByHandle(mapStaging.archiveHandle).Seek(mapgenArchiveNativeLong(int64(offset)), io.SeekStart)
	return mapStaging.archiveHandle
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

type mapgenAreaLoadOps503830 struct {
	freeStaging func()
	open        func() bool
	seek        func(int32) bool
	read        func() bool
	close       func()
}

func loadMapgenAreaRecord(index int32) int32 {
	return loadMapgenAreaRecordWithOps_503830(index, mapgenAreaLoadOps503830{
		freeStaging: func() { GetServer().FreeMapStaging_503F40() },
		open:        func() bool { return openMapgenArchive_502DA0((*byte)(mapStaging.archivePath)) != 0 },
		seek:        func(index int32) bool { return seekMapgenArchiveRecord_502E10(index) != nil },
		read:        mapgenLoadCurrent503830,
		close:       func() { closeMapgenArchive_502DF0() },
	})
}

func loadMapgenAreaRecordWithOps_503830(index int32, ops mapgenAreaLoadOps503830) int32 {
	if !mapgenArchiveIndexValid(index) {
		return 0
	}
	ops.freeStaging()
	resetStagedMapLoadSentinel_75ADE8()
	mapArchive.compiledScriptSize_75AE30 = 0
	var loaded int32
	if ops.open() && ops.seek(index) && ops.read() {
		mapStaging.loadedArchiveIndex = uint32(index)
		mapStaging.placementFlag = 0
		mapArchive.selectedArchiveIndex = uint32(index)
		loaded = 1
	}
	ops.close()
	return loaded
}
