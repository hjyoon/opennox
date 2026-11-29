package legacy

/*
#include <stdio.h>
#include "server__script__file.h"

*/
import "C"

import "github.com/opennox/opennox/v1/internal/binfile"

func scriptOptionalFile(file *FILE) *binfile.File {
	if file == nil {
		return nil
	}
	return fileByHandle(file)
}

func transferScriptBytes(source, destination *FILE, size int64) bool {
	return copyScriptBytes(fileByHandle(source), scriptOptionalFile(destination), size)
}

func transferLengthPrefixedScriptBytes(source, destination *FILE) bool {
	return copyLengthPrefixedScriptBytes(fileByHandle(source), scriptOptionalFile(destination))
}

//export nox_script_readWriteJjj_5418C0
func nox_script_readWriteJjj_5418C0(first, second, destination *C.FILE) C.int {
	return C.int(mergeScriptStrings(fileByHandle(first), fileByHandle(second), fileByHandle(destination)))
}

//export nox_script_readWriteVvv_541E40
func nox_script_readWriteVvv_541E40(first, second, destination *C.FILE) C.int {
	return C.int(mergeScriptGlobals(fileByHandle(first), fileByHandle(second), fileByHandle(destination)))
}

//export nox_script_readWriteIii_541D80
func nox_script_readWriteIii_541D80(source, destination *C.FILE) C.int {
	return C.int(transferScriptLocals(fileByHandle(source), fileByHandle(destination)))
}

//export nox_script_readWriteXxx_541A50
func nox_script_readWriteXxx_541A50(first, second, destination *C.FILE) C.int {
	return C.int(mergeScriptFunctions(fileByHandle(first), fileByHandle(second), fileByHandle(destination)))
}

//export nox_script_readWriteWww_5417C0
func nox_script_readWriteWww_5417C0(first, second, destination *C.FILE) C.size_t {
	return C.size_t(mergeScriptFiles(fileByHandle(first), fileByHandle(second), fileByHandle(destination)))
}
