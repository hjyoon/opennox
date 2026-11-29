//go:build mips || mipsle || mips64 || mips64le

.abicalls
.set noreorder
.set nomips16
.set nomicromips
.text
.globl nox_format_fixed_bits
.p2align 2
.type nox_format_fixed_bits,@function
.ent nox_format_fixed_bits
nox_format_fixed_bits:
	.cfi_startproc
#if _MIPS_SIM == _ABI64
	.frame $sp,16,$31
	.mask 0x90000000,-8
	daddiu $sp,$sp,-16
	.cfi_def_cfa_offset 16
	.cpsetup $25,0,nox_format_fixed_bits
	.cfi_offset 28,-16
	sd $31,8($sp)
	.cfi_offset 31,-8
	// N64 passes the anonymous double in the next general-purpose slot.
	move $8,$4
	move $4,$5
	move $5,$6
	ld $6,%got_page(.Lnox_format_fixed)($28)
	daddiu $6,$6,%got_ofst(.Lnox_format_fixed)
	ld $25,%call16(snprintf)($28)
	jalr $25
	nop
	ld $31,8($sp)
	.cfi_restore 31
	.cpreturn
	.cfi_restore 28
	jr $31
	daddiu $sp,$sp,16
#else
	.frame $sp,40,$31
	.mask 0x80000000,-4
	.cpload $25
	addiu $sp,$sp,-40
	.cfi_def_cfa_offset 40
	sw $31,36($sp)
	.cfi_offset 31,-4
	.cprestore 24
	// O32 passes the anonymous double in two native-order stack words.
	sw $4,16($sp)
	sw $5,20($sp)
	move $4,$6
	move $5,$7
	lw $6,%got(.Lnox_format_fixed)($28)
	addiu $6,$6,%lo(.Lnox_format_fixed)
	lw $7,56($sp)
	lw $25,%call16(snprintf)($28)
	jalr $25
	nop
	lw $31,36($sp)
	.cfi_restore 31
	jr $31
	addiu $sp,$sp,40
#endif
	.cfi_def_cfa_offset 0
	.cfi_endproc
.end nox_format_fixed_bits
.size nox_format_fixed_bits,.-nox_format_fixed_bits

.section .rodata
.Lnox_format_fixed:
	.asciz "%.*f"

.section .note.GNU-stack,"",@progbits
