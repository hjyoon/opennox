//go:build !386 && !amd64 && !arm && !arm64 && !loong64 && !ppc64le && !riscv64 && !s390x

#define NOX_CCALL_FALLBACK
#include "ccall_abi.h"
