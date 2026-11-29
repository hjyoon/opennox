//go:build 386 || amd64 || arm64

package legacy

/*
#include <stdio.h>
#include "noxstring_format_abi.h"

#if defined(__x86_64__) && !defined(_WIN32)
// GCC can give cgo a different struct tag for its built-in va_list.
// The adjusted CRT parameter is a pointer to the cursor array element.
typedef void* nox_crt_format_list_arg;
#define NOX_VPRINTF_STRINGIFY_(x) #x
#define NOX_VPRINTF_STRINGIFY(x) NOX_VPRINTF_STRINGIFY_(x)
int nox_crt_vsnprintf(char*, size_t, const char*, nox_crt_format_list_arg)
	__asm__(NOX_VPRINTF_STRINGIFY(__USER_LABEL_PREFIX__) "vsnprintf");
#undef NOX_VPRINTF_STRINGIFY
#undef NOX_VPRINTF_STRINGIFY_
#else
typedef nox_format_list_arg nox_crt_format_list_arg;
#define nox_crt_vsnprintf vsnprintf
#endif
*/
import "C"

import (
	"runtime"
	"unsafe"
)

const (
	nativeFormatListByPointer = runtime.GOARCH == "amd64" && runtime.GOOS != "windows"
	narrowFormatMaximum       = 0x7fffffff
	wideFormatMaximum         = 0x3fffffff
)

// These ABIs copy the cursor by value and have no va_end work after the
// copy. A va_list array parameter points to its first element.
// Any register-save and stack storage stays borrowed through the call.
func copyNativeFormatArgs(arg C.nox_format_list_arg) C.nox_format_args {
	source := unsafe.Pointer(&arg)
	if nativeFormatListByPointer {
		source = *(*unsafe.Pointer)(source)
	}
	return *(*C.nox_format_args)(source)
}

func nativeFormatArgsForCRT(args *C.nox_format_args) C.nox_crt_format_list_arg {
	cursor := unsafe.Pointer(args)
	if nativeFormatListByPointer {
		return *(*C.nox_crt_format_list_arg)(unsafe.Pointer(&cursor))
	}
	return *(*C.nox_crt_format_list_arg)(cursor)
}

//export nox_vsnprintf
func nox_vsnprintf(out *C.char, capacity C.size_t, format *C.nox_format_byte, arg C.nox_format_list_arg) C.int {
	args := copyNativeFormatArgs(arg)
	return nox_format_narrow_go(out, capacity, format, &args)
}

//export nox_vsnwprintf
func nox_vsnwprintf(out *C.wchar2_t, capacity C.size_t, format *C.nox_format_word, arg C.nox_format_list_arg) C.int {
	args := copyNativeFormatArgs(arg)
	return nox_format_wide_go(out, capacity, format, &args)
}

//export nox_vsprintf
func nox_vsprintf(out *C.char, format *C.nox_format_byte, arg C.nox_format_list_arg) C.int {
	return nox_vsnprintf(out, narrowFormatMaximum, format, arg)
}

//export nox_vswprintf
func nox_vswprintf(out *C.wchar2_t, format *C.nox_format_word, arg C.nox_format_list_arg) C.int {
	return nox_vsnwprintf(out, wideFormatMaximum, format, arg)
}

//export nox_sprintf_args_go
func nox_sprintf_args_go(out *C.char, format *C.nox_format_byte, args *C.nox_format_args) C.int {
	return nox_format_narrow_go(out, narrowFormatMaximum, format, args)
}

//export nox_swprintf_args_go
func nox_swprintf_args_go(out *C.wchar2_t, format *C.nox_format_word, args *C.nox_format_args) C.int {
	return nox_format_wide_go(out, wideFormatMaximum, format, args)
}

//export nox_format_host_narrow
func nox_format_host_narrow(args *C.nox_format_args, out *C.char, capacity C.size_t, format *C.nox_format_byte) {
	C.nox_crt_vsnprintf(out, capacity, (*C.char)(unsafe.Pointer(format)), nativeFormatArgsForCRT(args))
}
