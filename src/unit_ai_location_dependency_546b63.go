package opennox

import (
	"math"

	"github.com/opennox/opennox/v1/server"
)

// These operations model GAME.EXE's gameplay x87 environment: CRT startup
// 004031F2 selects 53-bit precision and each main-loop iteration at 0043E2C1
// selects round-toward-zero. The location conditions retain each arithmetic
// result in binary64 through FCOMP. Float32 coordinates bound the differences,
// squares and exact residuals well within binary64's exponent range. These
// helpers adjust the rounding result locally.

//go:noinline
func aiDependencyAddChop53_546B63(left, right float64) float64 {
	sum := float64(left + right)
	// TwoSum recovers the exact rounding residual even for operands
	// separated by more than 53 bits. Nonfinite inputs give an unordered
	// residual and keep their original infinity or NaN result.
	rightVirtual := float64(sum - left)
	roundingResidual := float64(float64(left-float64(sum-rightVirtual)) + float64(right-rightVirtual))
	if sum > 0 && roundingResidual < 0 || sum < 0 && roundingResidual > 0 {
		return math.Nextafter(sum, 0)
	}
	return sum
}

//go:noinline
func aiDependencySquareChop53_546B63(value float64) float64 {
	square := float64(value * value)
	// FMA is used only to obtain the exact multiplication residual, never
	// to contract the original separate square and addition instructions.
	if math.FMA(value, value, -square) < 0 {
		return math.Nextafter(square, 0)
	}
	return square
}

//go:noinline
func aiDependencySqrtChop53_546B63(square float64) float64 {
	root := math.Sqrt(square)
	if math.FMA(root, root, -square) > 0 {
		return math.Nextafter(root, 0)
	}
	return root
}

// monsterDependencyLocationDistance_546B63 preserves conditions 51 and 52 of 00546A70.
// Read X at PE32 +0x0C before monster X, then Y at +0x10 before monster Y.
// Read the limit at +0x04 after the retained Y-square, X-square, sum and FSQRT.
// Direct WorldPosition reads preserve the original fault when the monster pointer is nil.
func monsterDependencyLocationDistance_546B63(monster *server.Object, condition *server.AIStackItem, closer bool) bool {
	horizontalDelta := aiDependencyAddChop53_546B63(float64(condition.ArgF32(2)), -float64(monster.WorldPosition.X))
	verticalDelta := aiDependencyAddChop53_546B63(float64(condition.ArgF32(3)), -float64(monster.WorldPosition.Y))
	ySquare := aiDependencySquareChop53_546B63(verticalDelta)
	xSquare := aiDependencySquareChop53_546B63(horizontalDelta)
	distance := aiDependencySqrtChop53_546B63(aiDependencyAddChop53_546B63(ySquare, xSquare))
	distanceLimit := float64(condition.ArgF32(0))
	if closer {
		// FCOMP 00546BAE tests C0|C3: less, equal and unordered all pass.
		return !(distance > distanceLimit)
	}
	// FCOMP 00546B7F tests C0 only: only ordered >= passes.
	return distance >= distanceLimit
}
