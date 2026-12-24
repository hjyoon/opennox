package legacy

import (
	"io"
	"os"
	"runtime"
	"strconv"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func qualifyScriptFileFunctions(source, destination *binfile.File, count int32, ordinal, x, y int32) bool {
	// The original qualifier reads these names into a 2 KiB array.
	var name [2048]byte
	for i := int32(0); i < count; i++ {
		if !copyScriptBytes(source, destination, 4) {
			return false
		}
		size, ok := readScriptInt32(source)
		if !ok || size < 0 || size >= int32(len(name)) {
			return false
		}
		if n, _ := source.Read(name[:size]); n != int(size) {
			return false
		}
		name[size] = 0
		payload := name[:size]
		if i > 1 {
			qualified := scriptNameWithQualifiers(alloc.GoStringS(payload), ordinal, x, y)
			payload = []byte(alloc.GoString(writeQualifiedScriptName(qualified, scriptCallbackNameLimit)))
		}
		writeScriptInt(int32(len(payload)), destination)
		if len(payload) > 0 {
			if n, _ := destination.Write(payload); n != len(payload) {
				return false
			}
		}
		if !copyScriptBytes(source, destination, 8) {
			return false
		}
		transferScriptLocals_541D80(source, destination)
		if !copyScriptBytes(source, destination, 4) {
			return false
		}
		lengthPos := scriptQualifyFilePosition(destination)
		if lengthPos < 0 || !copyScriptBytes(source, destination, 4) {
			return false
		}
		if relocateScriptBytecode_542380(source, destination, 0, scriptMergeCounts{}) != 1 {
			return false
		}
		length := scriptQualifyFilePosition(destination) - lengthPos - 4
		destination.Seek(lengthPos, io.SeekStart)
		writeScriptInt(int32(length), destination)
		destination.Seek(length, io.SeekCurrent)
	}
	return true
}

func qualifyScriptFileContents(source, destination *binfile.File, ordinal, x, y int32) bool {
	if !copyScriptBytes(source, destination, 12) {
		return false
	}
	stringCount, ok := readScriptInt32(source)
	if !ok || stringCount < 0 {
		return false
	}
	writeScriptInt(stringCount, destination)
	for range stringCount {
		if !copyLengthPrefixedScriptBytes(source, destination) {
			return false
		}
	}
	if !copyScriptBytes(source, destination, 4) {
		return false
	}
	count, ok := readScriptInt32(source)
	if !ok || count < 0 {
		return false
	}
	writeScriptInt(count, destination)
	return qualifyScriptFileFunctions(source, destination, count, ordinal, x, y) &&
		copyScriptBytes(source, destination, 4)
}

func scriptQualifyFilePosition(file *binfile.File) int64 {
	position, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return -1
	}
	if runtime.GOOS == "windows" || strconv.IntSize == 32 {
		return int64(int32(position))
	}
	return position
}

func qualifyMapgenScriptFile(sourceName string, offset [2]int32) bool {
	ordinal := int32(MapgenPlacementOrdinal_97CB44())
	x, y := offset[0], offset[1]
	scriptCallbackQualifyCall542BF0(ordinal, x, y)

	prefix := alloc.GoStringS(memmap.Slice(0x973F18, mapgenWorkspaceDirectoryOffset_97E3C0))
	suffix := alloc.GoStringS(memmap.Slice(0x587000, 282608)[:12])
	return rewriteMapgenScriptFile_543110(sourceName, prefix+suffix, ordinal, x, y)
}

func rewriteMapgenScriptFile_543110(sourceName, temporary string, ordinal, x, y int32) bool {
	if err := ifs.Copy(sourceName, temporary); err != nil {
		return false
	}
	moved := false
	defer func() {
		if !moved {
			_ = ifs.Remove(temporary)
		}
	}()
	input, err := ifs.Open(sourceName)
	if err != nil {
		return false
	}
	output, err := ifs.OpenFile(temporary, os.O_RDWR)
	if err != nil {
		_ = input.Close()
		return false
	}
	source, destination := binfile.NewFile(input), binfile.NewFile(output)
	ok := qualifyScriptFileContents(source, destination, ordinal, x, y)
	_ = source.Close()
	_ = destination.Close()
	if !ok {
		return false
	}
	moved = ifs.Rename(temporary, sourceName) == nil
	return moved
}
