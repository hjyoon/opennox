.text

.macro nox_variadic_entry entry, handler, named
	.globl \entry
	.p2align 3
	.type \entry,@function
\entry:
	.cfi_startproc
	// Save general-purpose and floating-point registers in the incoming frame.
	stmg %r3,%r6,24(%r15)
	std %f0,128(%r15)
	std %f2,136(%r15)
	std %f4,144(%r15)
	std %f6,152(%r15)
	stmg %r14,%r15,112(%r15)
	.cfi_offset 14,-48
	.cfi_offset 15,-40
	lay %r15,-192(%r15)
	.cfi_def_cfa_offset 352
	// The cursor follows the outgoing frame's register save area.
	mvghi 160(%r15),\named
	mvghi 168(%r15),0
	la %r1,352(%r15)
	stg %r1,176(%r15)
	la %r1,192(%r15)
	stg %r1,184(%r15)
.if \named == 1
	la %r3,160(%r15)
.else
	la %r4,160(%r15)
.endif
	brasl %r14,\handler@PLT
	lmg %r14,%r15,304(%r15)
	.cfi_restore 15
	.cfi_restore 14
	.cfi_def_cfa_offset 160
	br %r14
	.cfi_endproc
	.size \entry,.-\entry
.endm

#include "nox_variadic_entries.h"

.section .note.GNU-stack,"",@progbits
