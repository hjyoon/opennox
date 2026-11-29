.text

// The function address takes a0. Shift the callback's C argument slots down.
.macro nox_ccall_entry entry, count
	.globl \entry
	.p2align 2
	.type \entry,@function
\entry:
	.cfi_startproc
	addi sp, sp, -16
	.cfi_def_cfa_offset 16
	sd ra, 8(sp)
	.cfi_offset 1, -8
	mv t0, a0
.if \count >= 1
	mv a0, a1
.endif
.if \count >= 2
	mv a1, a2
.endif
.if \count >= 3
	mv a2, a3
.endif
.if \count >= 4
	mv a3, a4
.endif
.if \count >= 5
	mv a4, a5
.endif
.if \count >= 6
	mv a5, a6
.endif
	jalr ra, 0(t0)
	ld ra, 8(sp)
	.cfi_restore 1
	addi sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
	.size \entry, .-\entry
.endm
