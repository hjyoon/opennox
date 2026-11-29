.text

.macro nox_variadic_entry entry, handler, named
	.globl \entry
	.p2align 2
	.type \entry,@function
\entry:
	.cfi_startproc
	addi sp, sp, -80
	.cfi_def_cfa_offset 80
	sd ra, 8(sp)
	.cfi_offset 1, -72
	// Put the anonymous register slots immediately before the incoming stack.
.if \named == 1
	sd a1, 24(sp)
.endif
	sd a2, 32(sp)
	sd a3, 40(sp)
	sd a4, 48(sp)
	sd a5, 56(sp)
	sd a6, 64(sp)
	sd a7, 72(sp)
	addi t0, sp, (16 + 8 * \named)
	sd t0, 16(sp)
.if \named == 1
	addi a1, sp, 16
.else
	addi a2, sp, 16
.endif
	call \handler
	ld ra, 8(sp)
	.cfi_restore 1
	addi sp, sp, 80
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
	.size \entry, .-\entry
.endm

#include "nox_variadic_entries.h"

.section .note.GNU-stack,"",@progbits
