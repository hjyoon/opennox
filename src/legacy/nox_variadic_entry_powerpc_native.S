//go:build ppc64le || (linux && ppc64)

.abiversion 2
.text

.macro nox_variadic_entry entry, handler, named
	.globl \entry
	.p2align 2
	.type \entry,@function
\entry:
	.cfi_startproc
.Ltoc\@:
	addis 2,12,.TOC.-.Ltoc\@@ha
	addi 2,2,.TOC.-.Ltoc\@@l
	.localentry \entry,.-\entry
	mflr 0
	std 0,16(1)
	.cfi_offset 65,16
	stdu 1,-48(1)
	.cfi_def_cfa_offset 48
	// Save the anonymous registers in the caller's parameter area.
.if \named == 1
	std 4,88(1)
.endif
	std 5,96(1)
	std 6,104(1)
	std 7,112(1)
	std 8,120(1)
	std 9,128(1)
	std 10,136(1)
	addi 11,1,(80+8*\named)
	std 11,32(1)
.if \named == 1
	addi 4,1,32
.else
	addi 5,1,32
.endif
	bl \handler
	nop
	addi 1,1,48
	.cfi_def_cfa_offset 0
	ld 0,16(1)
	mtlr 0
	.cfi_restore 65
	blr
	.cfi_endproc
	.size \entry,.-\entry
.endm

#include "nox_variadic_entries.h"

.section .note.GNU-stack,"",@progbits
