//go:build mips || mipsle || mips64 || mips64le

.abicalls
.set noreorder
.set nomips16
.set nomicromips
.text

.macro nox_variadic_entry entry, handler, named
	.globl \entry
	.p2align 2
	.type \entry,@function
	.ent \entry
\entry:
	.cfi_startproc
#if _MIPS_SIM == _ABI64
	.frame $sp,80,$31
	.mask 0x90000000,-64
	daddiu $sp,$sp,-80
	.cfi_def_cfa_offset 80
	.cpsetup $25,8,\entry
	.cfi_offset 28,-72
	sd $31,16($sp)
	.cfi_offset 31,-64
	// The register save area ends at the first incoming stack argument.
.if \named == 1
	sd $5,24($sp)
.endif
	sd $6,32($sp)
	sd $7,40($sp)
	sd $8,48($sp)
	sd $9,56($sp)
	sd $10,64($sp)
	sd $11,72($sp)
	daddiu $2,$sp,(16+8*\named)
	sd $2,0($sp)
.if \named == 1
	move $5,$sp
.else
	move $6,$sp
.endif
	ld $25,%call16(\handler)($28)
	jalr $25
	nop
	ld $31,16($sp)
	.cfi_restore 31
	.cpreturn
	.cfi_restore 28
	jr $31
	daddiu $sp,$sp,80
#else
	.frame $sp,40,$31
	.mask 0x80000000,-4
	.cpload $25
	addiu $sp,$sp,-40
	.cfi_def_cfa_offset 40
	sw $31,36($sp)
	.cfi_offset 31,-4
	.cprestore 16
	// O32 uses the caller's argument area directly before the stack words.
.if \named == 1
	sw $5,44($sp)
.endif
	sw $6,48($sp)
	sw $7,52($sp)
	addiu $2,$sp,(40+4*\named)
	sw $2,24($sp)
.if \named == 1
	addiu $5,$sp,24
.else
	addiu $6,$sp,24
.endif
	lw $25,%call16(\handler)($28)
	jalr $25
	nop
	lw $31,36($sp)
	.cfi_restore 31
	jr $31
	addiu $sp,$sp,40
#endif
	.cfi_def_cfa_offset 0
	.cfi_endproc
	.end \entry
	.size \entry,.-\entry
.endm

#include "nox_variadic_entries.h"

.section .note.GNU-stack,"",@progbits
