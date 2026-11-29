//go:build ppc64le || (linux && ppc64)

.abiversion 2
.text
.globl nox_format_fixed_bits
.p2align 2
.type nox_format_fixed_bits,@function
nox_format_fixed_bits:
	.cfi_startproc
.Lfixed_toc:
	addis 2,12,.TOC.-.Lfixed_toc@ha
	addi 2,2,.TOC.-.Lfixed_toc@l
	.localentry nox_format_fixed_bits,.-nox_format_fixed_bits
	mflr 0
	std 0,16(1)
	.cfi_offset 65,16
	stdu 1,-96(1)
	.cfi_def_cfa_offset 96
	// Duplicate the anonymous double in the general and floating registers.
	mr 7,3
	mtvsrd 1,7
	mr 3,4
	mr 4,5
	addis 5,2,.Lnox_format_fixed@toc@ha
	addi 5,5,.Lnox_format_fixed@toc@l
	bl snprintf
	nop
	addi 1,1,96
	.cfi_def_cfa_offset 0
	ld 0,16(1)
	mtlr 0
	.cfi_restore 65
	blr
	.cfi_endproc
.size nox_format_fixed_bits,.-nox_format_fixed_bits

.section .rodata
.Lnox_format_fixed:
	.asciz "%.*f"

.section .note.GNU-stack,"",@progbits
