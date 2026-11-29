//go:build 386 || amd64 || arm || arm64 || loong64 || mips || mipsle || mips64 || mips64le || ppc64le || riscv64 || s390x || (linux && ppc64)

#define SYMBOL_(prefix, name) prefix##name
#define SYMBOL(prefix, name) SYMBOL_(prefix, name)
#define C_SYMBOL(name) SYMBOL(__USER_LABEL_PREFIX__, name)

#if defined(_WIN32) && defined(__i386__)
// The Windows leaves are compatible with SafeSEH.
.globl @feat.00
.set @feat.00,1
#endif

#if defined(__arm__)
.syntax unified
#if defined(__thumb__)
.thumb
#else
.arm
#endif
#elif defined(__mips__)
.abicalls
.set noreorder
.set nomips16
.set nomicromips
#elif defined(__powerpc64__)
.abiversion 2
#endif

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
#if defined(__mips__)
	.ent \entry
#elif defined(__arm__) && defined(__thumb__)
	.thumb_func
#endif
\entry:
#if defined(__ELF__) || defined(__APPLE__)
	.cfi_startproc
#endif
#if defined(__i386__) && defined(__ELF__)
	call .Lmixed_get_pc
	addl $_GLOBAL_OFFSET_TABLE_,%eax
	jmp *\handler@GOT(%eax)
#elif defined(__i386__) || defined(__x86_64__)
	jmp \handler
#elif defined(__aarch64__) || defined(__arm__)
	b \handler
#elif defined(__riscv) && __riscv_xlen == 64
	tail \handler
#elif defined(__loongarch__) && __loongarch_grlen == 64
	la.global $t1,\handler
	jr $t1
#elif defined(__s390x__)
	jg \handler@PLT
#elif defined(__powerpc64__) && _CALL_ELF == 2
	addis 2,12,.TOC.-\entry@ha
	addi 2,2,.TOC.-\entry@l
	.localentry \entry,.-\entry
	mflr 0
	std 0,16(1)
	.cfi_offset 65,16
	stdu 1,-32(1)
	.cfi_def_cfa_offset 32
	bl \handler
	nop
	addi 1,1,32
	.cfi_def_cfa_offset 0
	ld 0,16(1)
	mtlr 0
	.cfi_restore 65
	blr
#elif defined(__mips__)
#if _MIPS_SIM == _ABI64
	.frame $sp,16,$31
	.mask 0x90000000,-8
	daddiu $sp,$sp,-16
	.cfi_def_cfa_offset 16
	.cpsetup $25,0,\entry
	.cfi_offset 28,-16
	sd $31,8($sp)
	.cfi_offset 31,-8
	ld $25,%call16(\handler)($28)
	jalr $25
	nop
	ld $31,8($sp)
	.cfi_restore 31
	.cpreturn
	.cfi_restore 28
	daddiu $sp,$sp,16
#else
	.frame $sp,32,$31
	.mask 0x80000000,-4
	.cpload $25
	addiu $sp,$sp,-32
	.cfi_def_cfa_offset 32
	sw $31,28($sp)
	.cfi_offset 31,-4
	lw $25,%call16(\handler)($28)
	jalr $25
	nop
	lw $31,28($sp)
	.cfi_restore 31
	addiu $sp,$sp,32
#endif
	.cfi_def_cfa_offset 0
	jr $31
	nop
#else
#error "unsupported mixed result call ABI"
#endif
#if defined(__ELF__) || defined(__APPLE__)
	.cfi_endproc
#endif
#if defined(__mips__)
	.end \entry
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
