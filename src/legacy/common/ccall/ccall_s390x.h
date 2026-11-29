.text

.macro nox_ccall_entry entry, count
	.globl \entry
	.p2align 3
	.type \entry,@function
\entry:
	.cfi_startproc
.if \count >= 5
	stg %r6,48(%r15)
	.cfi_offset 6,-112
.endif
	stmg %r14,%r15,112(%r15)
	.cfi_offset 14,-48
	.cfi_offset 15,-40
	lay %r15,-168(%r15)
	.cfi_def_cfa_offset 328
	// The sixth callback argument remains on the stack. The fifth moves to r6.
.if \count >= 6
	lg %r0,336(%r15)
	stg %r0,160(%r15)
.endif
	lgr %r1,%r2
.if \count >= 1
	lgr %r2,%r3
.endif
.if \count >= 2
	lgr %r3,%r4
.endif
.if \count >= 3
	lgr %r4,%r5
.endif
.if \count >= 4
	lgr %r5,%r6
.endif
.if \count >= 5
	lg %r6,328(%r15)
.endif
	basr %r14,%r1
.if \count >= 5
	lg %r6,216(%r15)
	.cfi_restore 6
.endif
	lmg %r14,%r15,280(%r15)
	.cfi_restore 15
	.cfi_restore 14
	.cfi_def_cfa_offset 160
	br %r14
	.cfi_endproc
	.size \entry,.-\entry
.endm
