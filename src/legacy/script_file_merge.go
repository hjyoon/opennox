package legacy

import (
	"io"
	"os"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/internal/binfile"
)

// These are the first script's table lengths. The native entry points bind
// them to the original DWORD slots, and each Go prefab merge has its own copy.
type scriptMergeCounts struct {
	globals, strings, functions *legacyUint32
}

func legacyScriptMergeCounts() scriptMergeCounts {
	return scriptMergeCounts{
		globals:   &legacyWords.scriptMergeFirstGlobalCount_8341E0,
		strings:   &legacyWords.scriptMergeFirstStringCount_8341E4,
		functions: &legacyWords.scriptMergeFirstFunctionCount_8341E8,
	}
}

// MergeMapScriptPaths_541670 merges the two compiled script files in placement order.
func MergeMapScriptPaths_541670(previous, current, destination string) int {
	return mergeScriptPaths_541670(previous, current, destination, legacyScriptMergeCounts())
}

func mergePrefabScriptPaths_541670(previous, current, destination string) int {
	var globals, strings, functions legacyUint32
	return mergeScriptPaths_541670(previous, current, destination, scriptMergeCounts{&globals, &strings, &functions})
}

func mergeScriptPaths_541670(previous, current, destination string, counts scriptMergeCounts) int {
	previousFile, err := ifs.Open(previous)
	if err != nil {
		return 0
	}
	defer previousFile.Close()

	currentFile, err := ifs.Open(current)
	if err != nil {
		return 0
	}
	defer currentFile.Close()

	previousSize, _ := binfile.FileSize(previousFile)
	if previousSize == 0 {
		_ = ifs.Remove(destination)
		_ = ifs.Rename(current, destination)
		return 1
	}
	currentSize, _ := binfile.FileSize(currentFile)
	if currentSize == 0 {
		_ = ifs.Remove(destination)
		_ = ifs.Rename(previous, destination)
		return 1
	}

	// GAME.EXE 00541762 passes "w+b" after moving the previous blend.
	destinationFile, err := ifs.OpenFile(destination, os.O_RDWR|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return 0
	}
	defer destinationFile.Close()
	mergeScriptFiles_5417C0(binfile.NewFile(previousFile), binfile.NewFile(currentFile), binfile.NewFile(destinationFile), counts)
	return 1
}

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

func mergeScriptStrings_5418C0(first, second, destination *binfile.File, counts scriptMergeCounts) int32 {
	if !transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	firstCount, firstOK := readScriptInt32(first)
	secondCount, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK || firstCount < 0 || secondCount < 0 {
		return 0
	}
	*counts.strings = legacyUint32(firstCount)
	writeScriptInt(firstCount+secondCount, destination)
	for _, input := range [...]struct {
		file  *binfile.File
		count int32
	}{{first, firstCount}, {second, secondCount}} {
		for range input.count {
			if !copyLengthPrefixedScriptBytes(input.file, destination) {
				return 0
			}
		}
	}
	return secondCount
}

func transferScriptGlobalsPrefix(first, second, destination *binfile.File) bool {
	return transferScriptPairHeader(first, second, destination, 4) &&
		copyLengthPrefixedScriptBytes(first, nil) &&
		copyLengthPrefixedScriptBytes(second, destination) &&
		transferScriptPairHeader(first, second, destination, 8) &&
		transferScriptPairHeader(first, second, destination, 4)
}

func mergeScriptGlobals_541E40(first, second, destination *binfile.File, counts scriptMergeCounts) int32 {
	if !transferScriptGlobalsPrefix(first, second, destination) {
		return 0
	}
	firstCount, firstOK := readScriptInt32(first)
	secondCount, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK || firstCount < 0 || secondCount < 0 {
		return 0
	}
	writeScriptInt(firstCount+secondCount, destination)
	if !transferScriptPairHeader(first, second, destination, 4) ||
		!transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	firstCodeBytes, firstOK := readScriptInt32(first)
	_, secondOK = readScriptInt32(second)
	if !firstOK || !secondOK {
		return 0
	}
	writeScriptInt(firstCodeBytes, destination)
	if !transferScriptPairHeader(first, second, destination, 4) ||
		!transferScriptGlobalsPrefix(first, second, destination) {
		return 0
	}
	firstCount, firstOK = readScriptInt32(first)
	secondCount, secondOK = readScriptInt32(second)
	if !firstOK || !secondOK || firstCount < 0 || secondCount < sharedScriptGlobalSlots_5423C4 {
		return 0
	}
	*counts.globals = legacyUint32(firstCount)
	writeScriptInt(firstCount+secondCount-sharedScriptGlobalSlots_5423C4, destination)
	if !transferScriptPairHeader(first, second, destination, 4) ||
		!copyScriptBytes(first, destination, compiledScriptWordBytes*int64(firstCount)) ||
		!copyScriptBytes(second, nil, compiledScriptWordBytes*sharedScriptGlobalSlots_5423C4) ||
		!copyScriptBytes(second, destination, compiledScriptWordBytes*int64(secondCount-sharedScriptGlobalSlots_5423C4)) ||
		!transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	firstCodeBytes, firstOK = readScriptInt32(first)
	secondCodeBytes, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK {
		return 0
	}
	writeScriptInt(firstCodeBytes+secondCodeBytes-compiledScriptWordBytes, destination)
	relocateScriptBytecode_542380(first, destination, 0, counts)
	destination.Seek(-compiledScriptWordBytes, io.SeekCurrent)
	return relocateScriptBytecode_542380(second, destination, 1, counts)
}

func transferScriptLocals_541D80(source, destination *binfile.File) int32 {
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

// transferScriptFunction groups the two inline copy paths that call GAME.EXE 00542380 at 00541C36 and 00541D5D.
func transferScriptFunction(source, destination *binfile.File, relocateIndices int32, counts scriptMergeCounts) {
	if !copyScriptBytes(source, destination, 4) ||
		!copyLengthPrefixedScriptBytes(source, destination) ||
		!copyScriptBytes(source, destination, 8) {
		return
	}
	transferScriptLocals_541D80(source, destination)
	if copyScriptBytes(source, destination, 8) {
		relocateScriptBytecode_542380(source, destination, relocateIndices, counts)
	}
}

func mergeScriptFunctions_541A50(first, second, destination *binfile.File, counts scriptMergeCounts) int32 {
	if !transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	firstCount, firstOK := readScriptInt32(first)
	secondCount, secondOK := readScriptInt32(second)
	if !firstOK || !secondOK || firstCount < sharedScriptFunctionSlots_542961 || secondCount < sharedScriptFunctionSlots_542961 {
		return 0
	}
	*counts.functions = legacyUint32(firstCount)
	writeScriptInt(firstCount+secondCount-sharedScriptFunctionSlots_542961, destination)
	result := mergeScriptGlobals_541E40(first, second, destination, counts)
	for mode, input := range [...]struct {
		file  *binfile.File
		count int32
	}{{first, firstCount - sharedScriptFunctionSlots_542961}, {second, secondCount - sharedScriptFunctionSlots_542961}} {
		for range input.count {
			transferScriptFunction(input.file, destination, int32(mode), counts)
			result = input.count
		}
	}
	return result
}

func mergeScriptFiles_5417C0(first, second, destination *binfile.File, counts scriptMergeCounts) uintptr {
	*counts.globals, *counts.strings, *counts.functions = 0, 0, 0
	if !transferScriptPairHeader(first, second, destination, 8) {
		return 0
	}
	mergeScriptStrings_5418C0(first, second, destination, counts)
	mergeScriptFunctions_541A50(first, second, destination, counts)
	if !transferScriptPairHeader(first, second, destination, 4) {
		return 0
	}
	return 4
}

func MergeMapScripts_5417C0(first, second, destination *binfile.File) {
	mergeScriptFiles_5417C0(first, second, destination, legacyScriptMergeCounts())
}
