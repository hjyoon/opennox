package legacy

/*
#include <stdio.h>
#include <stdlib.h>
#include "noxstring_format_abi.h"
*/
import "C"

import "unsafe"

func legacyFormatArguments(args *C.nox_format_args) formatArguments {
	return formatArguments{native: (*nativeFormatArgs)(unsafe.Pointer(args))}
}

func legacyFormat[T formatCodeUnit](dst *T, capacity uintptr, format *T, args *C.nox_format_args) int32 {
	return formatWithArgs(dst, capacity, format, legacyFormatArguments(args))
}

func formatFixedNumber(bits uint64, precision int32) (number [32]byte) {
	// Use the native rounding mode and preserve the caller's floating-point flags.
	C.nox_format_fixed_bits(C.uint64_t(bits), (*C.char)(unsafe.Pointer(&number[0])), C.size_t(len(number)), C.int(precision))
	return number
}

func formatInvalid(code uint16) { nox_format_abort(C.int(code)) }

//export nox_format_abort
func nox_format_abort(code C.int) {
	message := []byte("Unhandled format character: ' '")
	message[len(message)-2] = byte(code)
	C.fwrite(unsafe.Pointer(&message[0]), 1, C.size_t(len(message)), C.stdout)
	C.abort()
}

//export nox_format_narrow_go
func nox_format_narrow_go(dst *C.char, capacity C.size_t, format *C.nox_format_byte, args *C.nox_format_args) C.int {
	return C.int(legacyFormat((*byte)(unsafe.Pointer(dst)), uintptr(capacity), (*byte)(unsafe.Pointer(format)), args))
}

//export nox_format_wide_go
func nox_format_wide_go(dst *C.wchar2_t, capacity C.size_t, format *C.nox_format_word, args *C.nox_format_args) C.int {
	return C.int(legacyFormat((*uint16)(unsafe.Pointer(dst)), uintptr(capacity), (*uint16)(unsafe.Pointer(format)), args))
}
