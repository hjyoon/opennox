package legacy

import (
	"io"

	"github.com/opennox/opennox/v1/internal/binfile"
)

func copyScriptBytes(source, destination *binfile.File, size int64) bool {
	if size < 0 {
		return false
	}
	var writer io.Writer = io.Discard
	if destination != nil {
		writer = destination
	}
	_, err := io.CopyN(writer, source, size)
	return err == nil
}

func transferScriptPairHeader(first, second, destination *binfile.File, size int64) bool {
	return copyScriptBytes(first, nil, size) && copyScriptBytes(second, destination, size)
}

func copyLengthPrefixedScriptBytes(source, destination *binfile.File) bool {
	size, ok := readScriptInt32(source)
	if !ok || size < 0 {
		return false
	}
	if destination != nil && writeScriptInt(size, destination) != 1 {
		return false
	}
	return copyScriptBytes(source, destination, int64(size))
}

func mergeScriptStrings(first, second, destination *binfile.File) int32 {
	if !transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	countFirst, firstOK := readScriptInt32(first)
	countSecond, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK || countFirst < 0 || countSecond < 0 {
		return 0
	}
	legacyWords.scriptMergeFirstStringCount_8341E4 = legacyUint32(countFirst)
	writeScriptInt(countFirst+countSecond, destination)
	for _, input := range [...]struct {
		file  *binfile.File
		count int32
	}{{first, countFirst}, {second, countSecond}} {
		for range input.count {
			if !copyLengthPrefixedScriptBytes(input.file, destination) {
				return 0
			}
		}
	}
	return countSecond
}

func transferScriptGlobalsPrefix(first, second, destination *binfile.File) bool {
	return transferScriptPairHeader(first, second, destination, 4) &&
		copyLengthPrefixedScriptBytes(first, nil) &&
		copyLengthPrefixedScriptBytes(second, destination) &&
		transferScriptPairHeader(first, second, destination, 8) &&
		transferScriptPairHeader(first, second, destination, 4)
}

func mergeScriptGlobals(first, second, destination *binfile.File) int32 {
	if !transferScriptGlobalsPrefix(first, second, destination) {
		return 0
	}
	countFirst, firstOK := readScriptInt32(first)
	countSecond, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK || countFirst < 0 || countSecond < 0 {
		return 0
	}
	writeScriptInt(countFirst+countSecond, destination)
	if !transferScriptPairHeader(first, second, destination, 4) ||
		!transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	codeFirst, firstOK := readScriptInt32(first)
	_, secondOK = readScriptInt32(second)
	if !firstOK || !secondOK {
		return 0
	}
	writeScriptInt(codeFirst, destination)
	if !transferScriptPairHeader(first, second, destination, 4) ||
		!transferScriptGlobalsPrefix(first, second, destination) {
		return 0
	}
	countFirst, firstOK = readScriptInt32(first)
	countSecond, secondOK = readScriptInt32(second)
	if !firstOK || !secondOK || countFirst < 0 || countSecond < 4 {
		return 0
	}
	legacyWords.scriptMergeFirstGlobalCount_8341E0 = legacyUint32(countFirst)
	writeScriptInt(countFirst+countSecond-4, destination)
	if !transferScriptPairHeader(first, second, destination, 4) ||
		!copyScriptBytes(first, destination, 4*int64(countFirst)) ||
		!copyScriptBytes(second, nil, 16) ||
		!copyScriptBytes(second, destination, 4*int64(countSecond-4)) ||
		!transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	codeFirst, firstOK = readScriptInt32(first)
	codeSecond, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK {
		return 0
	}
	writeScriptInt(codeFirst+codeSecond-4, destination)
	relocateScriptBytecode(first, destination, 0)
	destination.Seek(-4, io.SeekCurrent)
	return relocateScriptBytecode(second, destination, 1)
}

func transferScriptLocals(source, destination *binfile.File) int32 {
	if !copyScriptBytes(source, destination, 4) {
		return 0
	}
	count, ok := readScriptInt32(source)
	if !ok {
		return 0
	}
	writeScriptInt(count, destination)
	if !copyScriptBytes(source, destination, 4+4*int64(max(0, count))) {
		return 0
	}
	return count
}

func transferScriptFunction(source, destination *binfile.File, relocate int32) {
	if !copyScriptBytes(source, destination, 4) ||
		!copyLengthPrefixedScriptBytes(source, destination) ||
		!copyScriptBytes(source, destination, 8) {
		return
	}
	transferScriptLocals(source, destination)
	if copyScriptBytes(source, destination, 8) {
		relocateScriptBytecode(source, destination, relocate)
	}
}

func mergeScriptFunctions(first, second, destination *binfile.File) int32 {
	if !transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	countFirst, firstOK := readScriptInt32(first)
	countSecond, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK || countFirst < 2 || countSecond < 2 {
		return 0
	}
	legacyWords.scriptMergeFirstFunctionCount_8341E8 = legacyUint32(countFirst)
	writeScriptInt(countFirst+countSecond-2, destination)
	result := mergeScriptGlobals(first, second, destination)
	for mode, input := range [...]struct {
		file  *binfile.File
		count int32
	}{{first, countFirst - 2}, {second, countSecond - 2}} {
		for range input.count {
			transferScriptFunction(input.file, destination, int32(mode))
			result = input.count
		}
	}
	return result
}

func mergeScriptFiles(first, second, destination *binfile.File) uintptr {
	legacyWords.scriptMergeFirstGlobalCount_8341E0, legacyWords.scriptMergeFirstStringCount_8341E4, legacyWords.scriptMergeFirstFunctionCount_8341E8 = 0, 0, 0
	if !transferScriptPairHeader(first, second, destination, 8) {
		return 0
	}
	mergeScriptStrings(first, second, destination)
	mergeScriptFunctions(first, second, destination)
	if !transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	return 4
}

func MergeMapScripts_5417C0(first, second, destination *binfile.File) {
	mergeScriptFiles(first, second, destination)
}
