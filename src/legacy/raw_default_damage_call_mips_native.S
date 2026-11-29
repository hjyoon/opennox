//go:build mips || mipsle || mips64 || mips64le

#include "common/ccall/ccall_mips_abi.h"

#define nox_damage_call nox_ccall_entry
#include "raw_default_damage_calls_4e0b30.h"

.section .note.GNU-stack,"",@progbits
