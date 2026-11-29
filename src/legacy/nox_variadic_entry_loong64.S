.text

.macro nox_variadic_entry entry, handler, named
	.globl \entry
	.p2align 2
	.type \entry,@function
\entry:
	.cfi_startproc
	addi.d $sp, $sp, -80
	.cfi_def_cfa_offset 80
	st.d $ra, $sp, 8
	.cfi_offset 1, -72
	// Put the anonymous register slots immediately before the incoming stack.
.if \named == 1
	st.d $a1, $sp, 24
.endif
	st.d $a2, $sp, 32
	st.d $a3, $sp, 40
	st.d $a4, $sp, 48
	st.d $a5, $sp, 56
	st.d $a6, $sp, 64
	st.d $a7, $sp, 72
	addi.d $t0, $sp, (16 + 8 * \named)
	st.d $t0, $sp, 16
.if \named == 1
	addi.d $a1, $sp, 16
.else
	addi.d $a2, $sp, 16
.endif
	bl %plt(\handler)
	ld.d $ra, $sp, 8
	.cfi_restore 1
	addi.d $sp, $sp, 80
	.cfi_def_cfa_offset 0
	jr $ra
	.cfi_endproc
	.size \entry, .-\entry
.endm

#include "nox_variadic_entries.h"

.section .note.GNU-stack,"",@progbits
