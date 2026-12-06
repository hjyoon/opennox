package server

import (
	"math"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// RandomInt415FA0 samples the original logic stream from signed DWORD bounds.
// The inclusive span wraps at DWORD width. A zero span returns the maximum
// without consuming a table word. GAME.EXE PE32 file offset 0x015FA0.
func (s *Server) RandomInt415FA0(minimum, maximum int32) int32 {
	span := maximum - minimum + 1
	if span == 0 {
		return maximum
	}
	word := int32(s.Rand.Logic.Int(0, logicRandomFloatTableMax416030))
	return minimum + word%span
}

// ScriptRandomFloatWord_512D8F stores the logic sampler's retained result as
// binary32 in the gameplay rounding mode. GAME.EXE PE32 file offset 0x112D8F.
func (s *Server) ScriptRandomFloatWord_512D8F(minimum, maximum uint32) uint32 {
	if isScriptFloatNaN(maximum) {
		// An unordered range reloads the original upper bound at 0041604F.
		return scriptFloatLoadWord_50749A(maximum)
	}
	value := s.RandomFloat416030(math.Float32frombits(minimum), math.Float32frombits(maximum))
	if math.IsNaN(value) {
		return scriptFloatIndefiniteWord
	}
	return math.Float32bits(legacycrt.Float32TowardZero(value))
}

// ScriptPointDistance_513E47 retains both deltas, squares and square root in
// x87 precision-53 before the sole binary32 store at 00513E67. GAME.EXE PE32
// file offset 0x113E47.
func ScriptPointDistance_513E47(origin, target types.Pointf) float32 {
	// FLD loads the origin. FSUB reads the target directly from memory,
	// where a signaling NaN keeps its original encoding until subtraction.
	dx := objectForceSub53_52DF80(float64(origin.X), objectForceMemory32_52DF80(target.X))
	dy := objectForceSub53_52DF80(float64(origin.Y), objectForceMemory32_52DF80(target.Y))
	squareY := objectForceMul53_52DF80(dy, dy)
	squareX := objectForceMul53_52DF80(dx, dx)
	sum := objectForceAdd53_52DF80(squareY, squareX)
	return legacycrt.Float32TowardZero(monsterMoveForceSqrtChop53_50D50C(sum))
}
