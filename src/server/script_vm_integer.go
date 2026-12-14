package server

import (
	"fmt"

	"github.com/opennox/noxscript/ns/asm"
)

// classicScriptIntegerArithmetic_507310 applies the same signed DWORD
// operations to stack operands and compound assignments. The dispatcher
// controls when operands are popped and when a destination is written.
func classicScriptIntegerArithmetic_507310(op asm.Op, left, right int32) int32 {
	switch op {
	case asm.OpIntAdd, asm.OpStoreIntAdd:
		return left + right
	case asm.OpIntSub, asm.OpStoreIntSub:
		return left - right
	case asm.OpIntMul, asm.OpStoreIntMul:
		return left * right
	case asm.OpIntDiv, asm.OpStoreIntDiv:
		return left / right
	case asm.OpIntMod, asm.OpStoreIntMod:
		return left % right
	case asm.OpIntLSh, asm.OpStoreIntLSh:
		return left << (uint32(right) & 31) // GAME.EXE 00507743 and 00507F50 use CL.
	case asm.OpIntRSh, asm.OpStoreIntRSh:
		return left >> (uint32(right) & 31) // GAME.EXE 00507761 uses an arithmetic shift.
	case asm.OpIntAnd, asm.OpStoreIntAnd:
		return left & right
	case asm.OpIntOr, asm.OpStoreIntOr:
		return left | right
	case asm.OpIntXOr, asm.OpStoreIntXOr:
		return left ^ right
	default:
		panic(fmt.Sprintf("invalid classic integer arithmetic opcode %d", op))
	}
}
