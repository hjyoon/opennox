//go:build (linux && !android && 386) || amd64 || arm64

#define SYMBOL_(prefix) prefix##nox_openal_call_device_pause
#define SYMBOL(prefix) SYMBOL_(prefix)
#define DEVICE_PAUSE SYMBOL(__USER_LABEL_PREFIX__)

.text
.globl DEVICE_PAUSE
.p2align 2
#if defined(__ELF__)
.type DEVICE_PAUSE,%function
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
