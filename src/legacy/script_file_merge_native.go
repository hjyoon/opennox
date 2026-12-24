package legacy

/*
#include <stdio.h>
#include "server__script__file.h"

*/
import "C"

//export nox_script_readWriteJjj_5418C0
func nox_script_readWriteJjj_5418C0(first, second, destination *C.FILE) C.int {
	return C.int(mergeScriptStrings_5418C0(fileByHandle(first), fileByHandle(second), fileByHandle(destination), legacyScriptMergeCounts()))
}

//export nox_script_readWriteVvv_541E40
func nox_script_readWriteVvv_541E40(first, second, destination *C.FILE) C.int {
	return C.int(mergeScriptGlobals_541E40(fileByHandle(first), fileByHandle(second), fileByHandle(destination), legacyScriptMergeCounts()))
}

//export nox_script_readWriteIii_541D80
func nox_script_readWriteIii_541D80(source, destination *C.FILE) C.int {
	return C.int(transferScriptLocals_541D80(fileByHandle(source), fileByHandle(destination)))
}

//export nox_script_readWriteXxx_541A50
func nox_script_readWriteXxx_541A50(first, second, destination *C.FILE) C.int {
	return C.int(mergeScriptFunctions_541A50(fileByHandle(first), fileByHandle(second), fileByHandle(destination), legacyScriptMergeCounts()))
}

//export nox_script_readWriteWww_5417C0
func nox_script_readWriteWww_5417C0(first, second, destination *C.FILE) C.size_t {
	return C.size_t(mergeScriptFiles_5417C0(fileByHandle(first), fileByHandle(second), fileByHandle(destination), legacyScriptMergeCounts()))
}
