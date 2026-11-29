.text

// The function address takes a0. Shift the callback's C argument slots down.
.macro nox_ccall_entry entry, count
	.globl \entry
	.p2align 2
	.type \entry,@function
\entry:
	.cfi_startproc
	addi.d $sp, $sp, -16
	.cfi_def_cfa_offset 16
	st.d $ra, $sp, 8
	.cfi_offset 1, -8
	move $t0, $a0
.if \count >= 1
	move $a0, $a1
.endif
.if \count >= 2
	move $a1, $a2
.endif
.if \count >= 3
	move $a2, $a3
.endif
.if \count >= 4
	move $a3, $a4
.endif
.if \count >= 5
	move $a4, $a5
.endif
.if \count >= 6
	move $a5, $a6
.endif
	jirl $ra, $t0, 0
	ld.d $ra, $sp, 8
	.cfi_restore 1
	addi.d $sp, $sp, 16
	.cfi_def_cfa_offset 0
	jr $ra
	.cfi_endproc
	.size \entry, .-\entry
.endm
