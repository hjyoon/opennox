//go:build (linux && !android && 386) || amd64 || arm64

#define SYMBOL_(prefix, name) prefix##name
#define SYMBOL(prefix, name) SYMBOL_(prefix, name)
#define C_SYMBOL(name) SYMBOL(__USER_LABEL_PREFIX__, name)

.text

// The public C entries expose pointer returns. Both fields and sentinel words
// travel in the integer result register, so the Go entries can return uintptr
// without materializing a non-address Go pointer.
.macro nox_mixed_result entry, handler
	.globl \entry
	.p2align 2
#if defined(__ELF__)
	.type \entry,%function
#endif
\entry:
#if defined(__ELF__) || defined(__APPLE__)
	.cfi_startproc
#endif
#if defined(__i386__) && defined(__ELF__)
	call .Lmixed_get_pc
	addl $_GLOBAL_OFFSET_TABLE_,%eax
	jmp *\handler@GOT(%eax)
#elif defined(__x86_64__)
	jmp \handler
#elif defined(__aarch64__)
	b \handler
#else
#error "unsupported mixed result call ABI"
#endif
#if defined(__ELF__) || defined(__APPLE__)
	.cfi_endproc
#endif
#if defined(__ELF__)
	.size \entry,.-\entry
#endif
.endm

nox_mixed_result C_SYMBOL(nox_xxx_monsterLookAt_5125A0), C_SYMBOL(nox_server_monster_look_at_5125a0)
nox_mixed_result C_SYMBOL(sub_516F90), C_SYMBOL(nox_server_pending_owner_result_516f90)

#if defined(__i386__) && defined(__ELF__)
.Lmixed_get_pc:
	.cfi_startproc
	movl (%esp),%eax
	ret
	.cfi_endproc
#endif

#if defined(__ELF__)
.section .note.GNU-stack,"",%progbits
#endif
