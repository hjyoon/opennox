.text
.globl nox_format_fixed_bits
.p2align 2
.type nox_format_fixed_bits,@function
nox_format_fixed_bits:
	.cfi_startproc
	addi.d $sp, $sp, -16
	.cfi_def_cfa_offset 16
	st.d $ra, $sp, 8
	.cfi_offset 1, -8
	// The anonymous double is passed in a general-purpose register.
	move $a4, $a0
	move $a0, $a1
	move $a1, $a2
	la.local $a2, .Lnox_format_fixed
	bl %plt(snprintf)
	ld.d $ra, $sp, 8
	.cfi_restore 1
	addi.d $sp, $sp, 16
	.cfi_def_cfa_offset 0
	jr $ra
	.cfi_endproc
.size nox_format_fixed_bits, .-nox_format_fixed_bits

.section .rodata
.Lnox_format_fixed:
	.asciz "%.*f"

.section .note.GNU-stack,"",@progbits
