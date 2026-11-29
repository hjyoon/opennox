.text
.globl nox_format_fixed_bits
.p2align 2
.type nox_format_fixed_bits,@function
nox_format_fixed_bits:
	.cfi_startproc
	addi sp, sp, -16
	.cfi_def_cfa_offset 16
	sd ra, 8(sp)
	.cfi_offset 1, -8
	// The anonymous double is passed in a general-purpose register.
	mv a4, a0
	mv a0, a1
	mv a1, a2
	lla a2, .Lnox_format_fixed
	call snprintf@plt
	ld ra, 8(sp)
	.cfi_restore 1
	addi sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.size nox_format_fixed_bits, .-nox_format_fixed_bits

.section .rodata
.Lnox_format_fixed:
	.asciz "%.*f"

.section .note.GNU-stack,"",@progbits
