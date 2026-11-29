.text
.globl nox_format_fixed_bits
.p2align 3
.type nox_format_fixed_bits,@function
nox_format_fixed_bits:
	.cfi_startproc
	stmg %r14,%r15,112(%r15)
	.cfi_offset 14,-48
	.cfi_offset 15,-40
	lay %r15,-160(%r15)
	.cfi_def_cfa_offset 320
	ldgr %f0,%r2
	lgr %r2,%r3
	lgr %r3,%r4
	larl %r4,.Lnox_format_fixed
	brasl %r14,snprintf@PLT
	lmg %r14,%r15,272(%r15)
	.cfi_restore 15
	.cfi_restore 14
	.cfi_def_cfa_offset 160
	br %r14
	.cfi_endproc
.size nox_format_fixed_bits,.-nox_format_fixed_bits

.section .rodata
.p2align 1
.Lnox_format_fixed:
	.asciz "%.*f"

.section .note.GNU-stack,"",@progbits
