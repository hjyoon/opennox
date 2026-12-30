package legacy

/*
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include "GAME4.h"
#include "common/fs/nox_fs.h"


*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func init() {
	// Native callers can release the lazily allocated archive slots with free.
	mapgenArchiveAllocate = func(count, size uintptr) unsafe.Pointer {
		return C.calloc(C.size_t(count), C.size_t(size))
	}
}

//export sub_5029A0
func sub_5029A0(name *C.char) C.int {
	return C.int(lookupMapgenArchiveRecord_5029A0((*byte)(unsafe.Pointer(name))))
}

//export sub_5029F0
func sub_5029F0(index C.int) *C.char {
	return (*C.char)(unsafe.Pointer(mapgenArchiveNameAddress_5029F0(int32(index))))
}

//export sub_502A20
func sub_502A20() C.int { return C.int(int32(mapArchive.archiveRecordCount)) }

//export sub_502A30
func sub_502A30(name *C.char) C.int {
	return C.int(selectMapgenArchiveRecordByName_502A30((*byte)(unsafe.Pointer(name))))
}

//export sub_502A50
func sub_502A50(name *C.char) C.int {
	return C.int(setMapgenArchivePath_502A50((*byte)(unsafe.Pointer(name))))
}

//export sub_502A90
func sub_502A90() *C.char {
	return (*C.char)(unsafe.Pointer(currentMapgenArchivePath_502A90()))
}

//export sub_502AB0
func sub_502AB0(name *C.char) C.int {
	return C.int(setMapgenStagingPath_502AB0((*byte)(unsafe.Pointer(name))))
}

//export sub_502AF0
func sub_502AF0() *C.char {
	return (*C.char)(unsafe.Pointer(currentMapgenStagingPath_502AF0()))
}

// A FILE* is the existing filesystem registry's native-width handle. Never
// reinterpret it as a Go object or dereference it as a libc FILE structure.
func game4MapReadExact(file *C.FILE, dst []byte) bool {
	return readAreaArchiveExact(nativeFileByHandle(unsafe.Pointer(file)), dst)
}

func game4MapReadU32(file *C.FILE) (uint32, bool) {
	return readAreaArchiveWord(nativeFileByHandle(unsafe.Pointer(file)))
}

//export sub_502B10
func sub_502B10() C.int {
	return C.int(readMapgenArchiveIndex_502B10())
}

//export sub_502D70
func sub_502D70(index C.int) C.int {
	return C.int(selectMapgenArchiveRecord_502D70(int32(index)))
}

//export sub_502DA0
func sub_502DA0(name *C.char) C.int {
	return C.int(openMapgenArchive_502DA0((*byte)(unsafe.Pointer(name))))
}

//export sub_502DF0
func sub_502DF0() *C.FILE {
	return (*C.FILE)(closeMapgenArchive_502DF0())
}

//export sub_502E10
func sub_502E10(index C.int) *C.FILE {
	return (*C.FILE)(seekMapgenArchiveRecord_502E10(int32(index)))
}

//export sub_502E50
func sub_502E50(name *C.char) *C.FILE {
	return (*C.FILE)(seekMapgenArchiveRecordByName_502E50((*byte)(unsafe.Pointer(name))))
}

//export sub_502E70
func sub_502E70(index C.int) C.double { return C.double(mapgenArchiveWidth_502E70(int32(index))) }

//export sub_502EA0
func sub_502EA0(index C.int) C.double { return C.double(mapgenArchiveHeight_502EA0(int32(index))) }

//export sub_502ED0
func sub_502ED0(name *C.char) C.int {
	if name == nil || sub_503140() == 0 {
		return 0
	}
	result := nox_mapgenRewriteAreaMap_502ED0(name, (*C.char)(unsafe.Pointer(mapStaging.archivePath)), (*C.char)(memmap.PtrOff(0x973F18, mapgenWorkspaceDirectoryOffset_97E3C0)))
	if result < 0 {
		return 0
	}
	sub_502B10()
	return result
}

//export sub_503140
func sub_503140() C.int {
	sub_502DF0()
	return nox_mapgenPrepareAreaMap_503140((*C.char)(unsafe.Pointer(mapStaging.archivePath)), (*C.char)(memmap.PtrOff(0x973F18, mapgenWorkspaceDirectoryOffset_97E3C0)))
}

//export sub_503230
func sub_503230(oldName, newName *C.char) C.int {
	if oldName == nil || newName == nil || sub_503140() == 0 {
		return 0
	}
	if nox_mapgenRenameAreaMap_503230(oldName, newName, (*C.char)(unsafe.Pointer(mapStaging.archivePath)), (*C.char)(memmap.PtrOff(0x973F18, mapgenWorkspaceDirectoryOffset_97E3C0))) == 0 {
		return 0
	}
	sub_502B10()
	return 1
}

// Read only the common prefix, leaving the file at the attachment/map data.
func game4MapReadExtractPrefix(file *C.FILE) (remaining int32, version byte, ok bool) {
	word, ok := game4MapReadU32(file)
	if !ok {
		return 0, 0, false
	}
	length := int32(word)
	var one [1]byte
	if !game4MapReadExact(file, one[:]) || one[0] >= 64 || length < 11+int32(one[0]) {
		return 0, 0, false
	}
	var name [64]byte
	if !game4MapReadExact(file, name[:one[0]]) {
		return 0, 0, false
	}
	var flags [2]byte
	var coordinates [8]byte
	if !game4MapReadExact(file, flags[:]) || !game4MapReadExact(file, coordinates[:]) {
		return 0, 0, false
	}
	return length - 11 - int32(one[0]), flags[1], true
}

func game4MapCopyExact(input, output *C.FILE, count int32) bool {
	var buffer [4096]byte
	for count > 0 {
		n := count
		if n > int32(len(buffer)) {
			n = int32(len(buffer))
		}
		if !game4MapReadExact(input, buffer[:n]) || nox_fs_fwrite(output, unsafe.Pointer(&buffer[0]), n) != n {
			return false
		}
		count -= n
	}
	return true
}

//export sub_5034B0
func sub_5034B0(name *C.char) C.int {
	source := sub_502A90()
	if name == nil || source == nil {
		return 0
	}
	directory := unsafe.Slice((*byte)(memmap.PtrOff(0x973F18, mapgenWorkspaceDirectoryOffset_97E3C0)), mapgenPathBufferSize503140)
	dirLength := StrLenBytes(directory)
	const suffix = "\\copy.tmp\x00"
	if dirLength == 0 || dirLength+len(suffix) > len(directory) {
		return 0
	}
	var path [mapgenPathBufferSize503140]byte
	copy(path[:], directory[:dirLength])
	copy(path[dirLength:], suffix)
	outputPath := (*C.char)(unsafe.Pointer(&path[0]))
	sub_502DA0(source)
	input := sub_502E50(name)
	if input == nil {
		sub_502DF0()
		return 0
	}
	remaining, version, ok := game4MapReadExtractPrefix(input)
	if !ok {
		sub_502DF0()
		return 0
	}
	if version > 1 {
		if remaining < 4 {
			sub_502DF0()
			return 0
		}
		extra, read := game4MapReadU32(input)
		remaining -= 4
		if !read || int32(extra) < 0 || int32(extra) > remaining || nox_fs_fseek(input, C.long(extra), int32(C.SEEK_CUR)) != 0 {
			sub_502DF0()
			return 0
		}
		remaining -= int32(extra)
	}
	if remaining < 4 {
		sub_502DF0()
		return 0
	}
	magic, ok := game4MapReadU32(input)
	if !ok || magic != 0xCAFEDEAD {
		sub_502DF0()
		return 0
	}
	remaining -= 4
	output := nox_fs_create(outputPath)
	if output == nil {
		sub_502DF0()
		return 0
	}
	header := [4]byte{0xCE, 0xFA, 0xED, 0xAB}
	ok = nox_fs_fwrite(output, unsafe.Pointer(&header[0]), 4) == 4 && game4MapCopyExact(input, output, remaining)
	sub_502DF0()
	nox_fs_close(output)
	if !ok {
		nox_fs_remove(outputPath)
	}
	return C.int(bool2int(ok))
}

//export sub_5036D0
func sub_5036D0(name, outputPath *C.char) C.int {
	return C.int(extractMapgenArchiveAttachment_5036D0(name, outputPath))
}

func extractMapgenArchiveAttachment_5036D0(name, outputPath *C.char) int {
	if name == nil || outputPath == nil {
		return 0
	}
	// This removal precedes source lookup, even on failure.
	nox_fs_remove(outputPath)
	source := sub_502A90()
	if source == nil {
		return 0
	}
	sub_502DA0(source)
	input := sub_502E50(name)
	if input == nil {
		sub_502DF0()
		return 0
	}
	remaining, version, ok := game4MapReadExtractPrefix(input)
	if !ok || version <= 1 || remaining < 4 {
		sub_502DF0()
		return 0
	}
	extra, ok := game4MapReadU32(input)
	if !ok || int32(extra) <= 0 || int32(extra) > remaining-4 {
		sub_502DF0()
		return 0
	}
	output := nox_fs_create(outputPath)
	if output == nil {
		sub_502DF0()
		return 0
	}
	ok = game4MapCopyExact(input, output, int32(extra))
	sub_502DF0()
	nox_fs_close(output)
	if !ok {
		nox_fs_remove(outputPath)
	}
	return bool2int(ok)
}

//export nox_xxx_mapgenSaveMap_503830
func nox_xxx_mapgenSaveMap_503830(index C.int) C.int {
	return C.int(loadMapgenAreaRecord(int32(index)))
}
