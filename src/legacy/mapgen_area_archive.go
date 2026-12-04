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
	mapgenMagic502ED0          = 0xCAFEDEAD
	game4MapRecordBytes        = 76
	mapgenPathBufferSize503140 = 0x800
)

func game4MapRecord(index int32) unsafe.Pointer {
	return unsafe.Add(mapArchive.archiveRecords, uintptr(index)*game4MapRecordBytes)
}

func CloseMapgenArchive_502DF0() { closeMapgenArchive() }

func InitializeMapgenAreaArchive_4D39F0(directory string) { mapgenInitializeAreaArchive(directory) }

func writeGame4MapPath(dst unsafe.Pointer, name *byte) {
	// The final byte of the path slot is reserved by the original setters.
	path := unsafe.Slice((*byte)(dst), mapgenPathBufferSize503140-1)
	for i := range path {
		ch := *(*byte)(unsafe.Add(unsafe.Pointer(name), i))
		if ch == 0 {
			clear(path[i:])
			return
		}
		path[i] = ch
	}
}

func setMapgenArchivePath(name *byte) int32 {
	closeMapgenArchive()
	if name != nil {
		writeGame4MapPath(mapStaging.archivePath, name)
		return 1
	}
	*(*byte)(mapStaging.archivePath) = *memmap.PtrUint8(0x5D4594, 1599608)
	return 0
}

func setMapgenStagingPath(name *byte) int32 {
	if name != nil {
		writeGame4MapPath(mapStaging.stagingPath, name)
		return 1
	}
	*(*byte)(mapStaging.stagingPath) = *memmap.PtrUint8(0x5D4594, 1599612)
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

var mapgenArchiveAllocate = alloc.CallocC

func readMapgenArchive() int32 {
	mapArchive.archiveRecordCount = 0
	if mapStaging.archivePath == nil {
		mapStaging.archivePath = mapgenArchiveAllocate(1, mapgenPathBufferSize503140)
	}
	if mapStaging.stagingPath == nil {
		mapStaging.stagingPath = mapgenArchiveAllocate(1, mapgenPathBufferSize503140)
	}
	if mapArchive.archiveRecords == nil {
		mapArchive.archiveRecords = mapgenArchiveAllocate(1, 0x26000)
	}
	if mapStaging.archivePath == nil || mapStaging.stagingPath == nil || mapArchive.archiveRecords == nil {
		return 0
	}
	first := (*byte)(mapStaging.archivePath)
	path := unsafe.Slice(first, mapgenPathBufferSize503140)
	if n := StrLenBytes(path); n == 0 || n == len(path) {
		return 0
	}
	if openMapgenArchive(first) == 0 {
		return 0
	}
	defer closeMapgenArchive()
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
		if mapArchive.archiveRecordCount >= 2048 || length < 11 {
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
		if !readAreaArchiveExact(mapStaging.archiveHandle, one[:]) || one[0] >= 64 || length < 11+int32(one[0]) {
			return 0
		}
		nameLength := int(one[0])
		var name [64]byte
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
		record := unsafe.Slice((*byte)(game4MapRecord(int32(mapArchive.archiveRecordCount))), game4MapRecordBytes)
		// Consume the declared bytes, but emulate strcpy's embedded-NUL stop
		// and leave the remainder of the existing 64-byte name slot intact.
		n := StrLenBytes(name[:])
		copy(record[:], name[:n+1])
		binary.LittleEndian.PutUint32(record[64:], x)
		binary.LittleEndian.PutUint32(record[68:], y)
		binary.LittleEndian.PutUint32(record[72:], uint32(afterLength-4))
		mapArchive.archiveRecordCount++
		if _, err := nativeFileByHandle(mapStaging.archiveHandle).Seek(int64(length-11-int32(nameLength)), io.SeekCurrent); err != nil {
			return 0
		}
	}
}

func openMapgenArchive(name *byte) int32 {
	file := mapStaging.archiveHandle
	if file == nil {
		if err := cryptfile.OpenGlobal(alloc.GoString(name), cryptfile.ReadOnly, -1); err != nil {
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

func closeMapgenArchive() unsafe.Pointer {
	file := mapStaging.archiveHandle
	if file != nil {
		_ = cryptfile.Close()
		mapStaging.archiveHandle = nil
	}
	return file
}

const mapgenWorkspacePathSize = 2048

func mapgenSetWorkspacePath(offset uintptr, directory, suffix string) *byte {
	raw := memmap.PtrOff(0x973F18, offset)
	path := unsafe.Slice((*byte)(raw), mapgenWorkspacePathSize)
	at := copy(path, directory)
	at += copy(path[at:], suffix)
	path[at] = 0
	return (*byte)(raw)
}

func mapgenResetWorkspaceSettings() {
	*memmap.PtrUint64(0x5D4594, 1549772) = uint64(uint32(PlatformTicks()))
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x973F18, 35912)), 0x48))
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
	*memmap.PtrUint8(0x973F18, 35972) = 2
	ClearLastGeneratedWaypoint_51D0E0()
}

func mapgenInitializeAreaArchive(directory string) int32 {
	const archive = "\\AreaMap.lib"
	if len(directory) >= mapgenWorkspacePathSize-len(archive) {
		return 0
	}
	mapgenResetWorkspaceSettings()
	mapgenSetWorkspacePath(42152, directory, "")
	oldObjects := mapgenSetWorkspacePath(36008, directory, "\\oldObj.obj")
	blendObjects := mapgenSetWorkspacePath(38056, directory, "\\blend.obj")
	ifs.Remove(alloc.GoString(oldObjects))
	ifs.Remove(alloc.GoString(blendObjects))

	GetServer().ResetMapStaging_5028E0()
	archivePath, release := alloc.CString(directory + archive)
	defer release()
	setMapgenArchivePath(archivePath)
	setMapgenStagingPath(archivePath)
	result := readMapgenArchive()
	legacyWords.mapgenPlacementOrdinal_97CB44 = 0
	*memmap.PtrUint32(0x973F18, 35880) = 0
	*memmap.PtrUint32(0x5D4594, 1599580) = 0
	return result
}

func mapgenArchiveNativeLong(n int64) int64 {
	if runtime.GOOS == "windows" || strconv.IntSize == 32 {
		return int64(int32(n))
	}
	return n
}

func lookupMapgenArchiveRecord(name *byte) int32 {
	if int32(mapArchive.archiveRecordCount) <= 0 {
		return -1
	}
	for i := int32(0); ; {
		if compareLegacyStringBytes(unsafe.Pointer(name), game4MapRecord(i), -1) == 0 {
			return i
		}
		i++
		if i >= int32(mapArchive.archiveRecordCount) {
			return -1
		}
	}
}

func selectMapgenArchiveRecord(index int32) int32 {
	if index < 0 || index >= int32(mapArchive.archiveRecordCount) {
		return 0
	}
	mapArchive.selectedArchiveIndex = uint32(index)
	return int32(bool2int(loadMapgenAreaRecord(index) == 0))
}

func seekMapgenArchiveRecord(index int32) unsafe.Pointer {
	if mapStaging.archiveHandle == nil || index < 0 || index >= int32(mapArchive.archiveRecordCount) {
		return nil
	}
	offset := binary.LittleEndian.Uint32(unsafe.Slice((*byte)(game4MapRecord(index)), game4MapRecordBytes)[72:])
	_, _ = nativeFileByHandle(mapStaging.archiveHandle).Seek(mapgenArchiveNativeLong(int64(offset)), io.SeekStart)
	return mapStaging.archiveHandle
}

func mapgenArchiveCoordinate(index int32, offset int) float64 {
	if index < 0 || index >= int32(mapArchive.archiveRecordCount) {
		return -1
	}
	bits := binary.LittleEndian.Uint32(unsafe.Slice((*byte)(game4MapRecord(index)), game4MapRecordBytes)[offset:])
	return float64(math.Float32frombits(bits))
}

func loadMapgenAreaRecord(index int32) int32 {
	if index < 0 || index >= int32(mapArchive.archiveRecordCount) {
		return 0
	}
	GetServer().FreeMapStaging_503F40()
	*memmap.PtrUint32(0x5D4594, 1599572) = math.MaxUint32
	mapArchive.compiledScriptSize_75AE30 = 0
	if openMapgenArchive((*byte)(mapStaging.archivePath)) == 0 || seekMapgenArchiveRecord(index) == nil || !mapgenLoadCurrent503830() {
		closeMapgenArchive()
		return 0
	}
	mapStaging.loadedArchiveIndex = uint32(index)
	mapStaging.placementFlag = 0
	mapArchive.selectedArchiveIndex = uint32(index)
	closeMapgenArchive()
	return 1
}
