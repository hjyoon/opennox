//go:build !386 && !amd64 && !arm && !arm64 && !loong64 && !mips && !mipsle && !mips64 && !mips64le && !ppc64le && !riscv64 && !s390x && (!linux || !ppc64)

package legacy

// #include "noxstring_format_abi.h"
import "C"

import "unsafe"

func nativeFormatInteger(args *nativeFormatArgs, unsigned bool) int32 {
	if unsigned {
		return int32(C.nox_format_arg_uint(args))
	}
	return int32(C.nox_format_arg_int(args))
}

func nativeFormatStringPointer(args *nativeFormatArgs, wide bool) unsafe.Pointer {
	if wide {
		return unsafe.Pointer(C.nox_format_arg_wide(args))
	}
	return unsafe.Pointer(C.nox_format_arg_narrow(args))
}

func nativeFormatDoubleBits(args *nativeFormatArgs) uint64 {
	return uint64(C.nox_format_arg_double_bits(args))
}

func nox_format_host_narrow(args *nativeFormatArgs, out *C.char, capacity C.size_t, format *C.nox_format_byte) {
	C.nox_format_host_narrow(args, out, capacity, format)
}
