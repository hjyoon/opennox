.abicalls
.set noreorder
.set nomips16
.set nomicromips
.text

.macro nox_ccall_entry entry, count
	.globl \entry
	.p2align 2
	.type \entry,@function
	.ent \entry
\entry:
	.cfi_startproc
#if _MIPS_SIM == _ABI64
	.frame $sp,16,$31
	.mask 0x80000000,-8
	daddiu $sp,$sp,-16
	.cfi_def_cfa_offset 16
	sd $31,8($sp)
	.cfi_offset 31,-8
#else
	.frame $sp,32,$31
	.mask 0x80000000,-4
	addiu $sp,$sp,-32
	.cfi_def_cfa_offset 32
	sw $31,28($sp)
	.cfi_offset 31,-4
#endif
	// A position-independent callee takes its entry address in t9.
	move $25,$4
.if \count >= 1
	move $4,$5
.endif
.if \count >= 2
	move $5,$6
.endif
.if \count >= 3
	move $6,$7
.endif
#if _MIPS_SIM == _ABI64
.if \count >= 4
	move $7,$8
.endif
.if \count >= 5
	move $8,$9
.endif
.if \count >= 6
	move $9,$10
.endif
	jalr $25
	nop
	ld $31,8($sp)
	.cfi_restore 31
	jr $31
	daddiu $sp,$sp,16
#else
	// O32 has four register slots and a caller-provided argument area.
.if \count >= 4
	lw $7,48($sp)
.endif
.if \count >= 5
	lw $24,52($sp)
	sw $24,16($sp)
.endif
.if \count >= 6
	lw $24,56($sp)
	sw $24,20($sp)
.endif
	jalr $25
	nop
	lw $31,28($sp)
	.cfi_restore 31
	jr $31
	addiu $sp,$sp,32
#endif
	.cfi_def_cfa_offset 0
	.cfi_endproc
	.end \entry
	.size \entry,.-\entry
.endm
