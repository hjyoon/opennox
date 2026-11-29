.abiversion 2
.text

// The ELFv2 global entry of the callback takes its address in r12.
.macro nox_ccall_entry entry, count
	.globl \entry
	.p2align 2
	.type \entry,@function
\entry:
	.cfi_startproc
	mflr 0
	std 0,16(1)
	.cfi_offset 65,16
	stdu 1,-32(1)
	.cfi_def_cfa_offset 32
	std 2,24(1)
	mr 12,3
	mtctr 12
.if \count >= 1
	mr 3,4
.endif
.if \count >= 2
	mr 4,5
.endif
.if \count >= 3
	mr 5,6
.endif
.if \count >= 4
	mr 6,7
.endif
.if \count >= 5
	mr 7,8
.endif
.if \count >= 6
	mr 8,9
.endif
	bctrl
	ld 2,24(1)
	addi 1,1,32
	.cfi_def_cfa_offset 0
	ld 0,16(1)
	mtlr 0
	.cfi_restore 65
	blr
	.cfi_endproc
	.size \entry,.-\entry
.endm
