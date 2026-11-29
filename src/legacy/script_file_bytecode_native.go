package legacy

/*
#include <stdio.h>

*/
import "C"

func readScriptInt(file *FILE) (C.int, bool) {
	value, ok := readScriptInt32(fileByHandle(file))
	return C.int(value), ok
}

//export nox_script_readInt_542B70
func nox_script_readInt_542B70(file *C.FILE) C.int {
	return C.int(scriptReadIntValue(fileByHandle(file)))
}

//export nox_script_readFloat_542B90
func nox_script_readFloat_542B90(file *C.FILE) C.double {
	return C.double(scriptReadFloatValue(fileByHandle(file)))
}

//export nox_script_writeInt_542BB0
func nox_script_writeInt_542BB0(value C.int, file *C.FILE) C.int {
	return C.int(writeScriptInt(int32(value), fileByHandle(file)))
}

//export nox_script_writeFloat_542BD0
func nox_script_writeFloat_542BD0(value C.float, file *C.FILE) C.int {
	return C.int(writeScriptFloat(float32(value), fileByHandle(file)))
}

//export nox_script_readWriteYyy_542380
func nox_script_readWriteYyy_542380(source, destination *C.FILE, relocate C.int) C.int {
	return C.int(relocateScriptBytecode(fileByHandle(source), fileByHandle(destination), int32(relocate)))
}
