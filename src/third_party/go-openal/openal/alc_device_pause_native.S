//go:build !aix

#define SYMBOL_(prefix) prefix##nox_openal_call_device_pause
#define SYMBOL(prefix) SYMBOL_(prefix)
#define DEVICE_PAUSE SYMBOL(__USER_LABEL_PREFIX__)

#if defined(_WIN32) && defined(__i386__)
// This leaf has no exception handlers and is compatible with SafeSEH.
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
.globl DEVICE_PAUSE
.p2align 2
#if defined(__ELF__)
.type DEVICE_PAUSE,%function
#endif
#if defined(__arm__) && defined(__thumb__)
.thumb_func
#endif
DEVICE_PAUSE:
#if defined(__ELF__) || defined(__APPLE__)
	.cfi_startproc
#endif
	// Forward the device to an ALC_APIENTRY callback.
#if defined(__x86_64__)
#if defined(_WIN32)
	movq %rcx,%rax
	movq %rdx,%rcx
#else
	movq %rdi,%rax
	movq %rsi,%rdi
#endif
	jmp *%rax
#elif defined(__i386__)
	movl 4(%esp),%eax
	movl 8(%esp),%edx
	movl %edx,4(%esp)
	jmp *%eax
#elif defined(__aarch64__)
	mov x16,x0
	mov x0,x1
	br x16
#elif defined(__arm__)
	mov ip,r0
	mov r0,r1
	bx ip
#elif defined(__riscv) && __riscv_xlen == 64
	mv t1,a0
	mv a0,a1
	jr t1
#elif defined(__loongarch__) && __loongarch_grlen == 64
	move $t0,$a0
	move $a0,$a1
	jr $t0
#elif defined(__mips__)
	move $25,$4
	jr $25
	move $4,$5
#elif defined(__s390x__)
	lgr %r1,%r2
	lgr %r2,%r3
	br %r1
#elif defined(__powerpc64__) && _CALL_ELF == 2
	// The global entry can change r2, so restore the caller's TOC on return.
	mflr 0
	std 0,16(1)
	.cfi_offset 65,16
	stdu 1,-32(1)
	.cfi_def_cfa_offset 32
	std 2,24(1)
	mr 12,3
	mr 3,4
	mtctr 12
	bctrl
	ld 2,24(1)
	addi 1,1,32
	.cfi_def_cfa_offset 0
	ld 0,16(1)
	mtlr 0
	.cfi_restore 65
	blr
#else
#error "unsupported OpenAL device call ABI"
#endif
#if defined(__ELF__) || defined(__APPLE__)
	.cfi_endproc
#endif
#if defined(__ELF__)
.size DEVICE_PAUSE,.-DEVICE_PAUSE
.section .note.GNU-stack,"",%progbits
#endif
