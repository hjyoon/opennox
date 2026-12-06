package server

import (
	"math"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const (
	scriptFloatMagnitudeMask  = uint32(0x7fffffff)
	scriptFloatInfinity       = uint32(0x7f800000)
	scriptFloatQuietBit       = uint32(0x00400000)
	scriptFloatIndefiniteWord = uint32(0xffc00000) // x87 invalid arithmetic result.
)

func isScriptFloatNaN(word uint32) bool {
	return word&scriptFloatMagnitudeMask > scriptFloatInfinity
}

// The x87 FLD/FSTP pairs at 0050749A, 00507551 and 005088D3 quiet a
// signaling NaN while preserving its sign and remaining payload.
func scriptFloatLoadWord_50749A(word uint32) uint32 {
	if isScriptFloatNaN(word) {
		return word | scriptFloatQuietBit
	}
	return word
}

// scriptFloatArithmeticWord_50758D is shared by the arithmetic opcodes and
// compound assignments. The gameplay loop selects x87 rounding toward zero
// at 0043E2C1 with the 53-bit precision set at 004031F2.
func scriptFloatArithmeticWord_50758D(op asm.Op, leftWord, rightWord uint32) uint32 {
	if isScriptFloatNaN(leftWord) || isScriptFloatNaN(rightWord) {
		leftWord = scriptFloatLoadWord_50749A(leftWord)
		rightWord = scriptFloatLoadWord_50749A(rightWord)
		leftMagnitude := leftWord & scriptFloatMagnitudeMask
		rightMagnitude := rightWord & scriptFloatMagnitudeMask
		// The original chooses the larger NaN significand and the positive
		// sign on a tie.
		if rightMagnitude > leftMagnitude || (rightMagnitude == leftMagnitude && rightWord < leftWord) {
			return rightWord
		}
		return leftWord
	}

	left := float64(math.Float32frombits(leftWord))
	right := float64(math.Float32frombits(rightWord))
	var result float64
	switch op {
	case asm.OpFloatAdd, asm.OpStoreFloatAdd:
		result = legacycrt.Add53TowardZero(left, right)
	case asm.OpFloatSub, asm.OpStoreFloatSub:
		result = legacycrt.Add53TowardZero(left, -right)
	case asm.OpFloatMul, asm.OpStoreFloatMul:
		result = left * right // The product of two finite binary32 operands is exact in binary64.
	case asm.OpFloatDiv, asm.OpStoreFloatDiv:
		result = legacycrt.Div53TowardZero(left, right)
	}
	if math.IsNaN(result) {
		return scriptFloatIndefiniteWord
	}
	return math.Float32bits(legacycrt.Float32TowardZero(result))
}

// compareScriptFloatWords_5082AC follows the C0 and C3 tests after FCOM.
// Unordered operands set both bits, which the original comparisons consume
// in the same way as the bits for less-than and equality.
func compareScriptFloatWords_5082AC(op asm.Op, leftWord, rightWord uint32) bool {
	left, right := math.Float32frombits(leftWord), math.Float32frombits(rightWord)
	unordered := isScriptFloatNaN(leftWord) || isScriptFloatNaN(rightWord)
	lessOrUnordered := unordered || left < right
	equalOrUnordered := unordered || left == right
	switch op {
	case asm.OpFloatEq: // 005082C8 tests C3.
		return equalOrUnordered
	case asm.OpFloatLt: // 00508392 tests C0.
		return lessOrUnordered
	case asm.OpFloatGt: // 0050845C tests C0 and C3.
		return !lessOrUnordered && !equalOrUnordered
	case asm.OpFloatLte: // 00508526 tests C0 and C3.
		return lessOrUnordered || equalOrUnordered
	case asm.OpFloatGte: // 005085F0 tests C0.
		return !lessOrUnordered
	case asm.OpFloatNeq: // 005086BA tests C3.
		return !equalOrUnordered
	}
	return false
}
