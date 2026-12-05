package opennox

import (
	"math"

	"github.com/opennox/opennox/v1/server"
)

// monsterCollisionBoxHalfHeight_4E6C54 models the m32real spills at 004E6C54
// and 004E6CA1 in GAME.EXE's round-toward-zero environment. Binary64 exactly
// represents half of every finite binary32 height. Correct the binary32
// store if it rounded away from zero.
func monsterCollisionBoxHalfHeight_4E6C54(boxHeight float32) float64 {
	half := float64(boxHeight) * 0.5
	rounded := float32(half)
	if half > 0 && float64(rounded) > half || half < 0 && float64(rounded) < half {
		rounded = math.Nextafter32(rounded, 0)
	}
	return float64(rounded)
}

func subtractMonsterCollisionExtent_4E6C00(distance float64, shape *server.Shape, kind server.ShapeKind) float64 {
	switch kind {
	case server.ShapeKindCircle:
		return aiDependencyAddChop53_546B63(distance, -float64(shape.Circle.Radius))
	case server.ShapeKindBox:
		halfWidth := float64(shape.Box.Width) * 0.5
		halfHeight := monsterCollisionBoxHalfHeight_4E6C54(shape.Box.Height)
		// The original C0/C3 check selects the half-width on ordered strict >.
		extent := halfHeight
		if halfWidth > halfHeight {
			extent = halfWidth
		}
		return aiDependencyAddChop53_546B63(distance, -extent)
	default:
		return distance
	}
}

// monsterCollisionSurfaceDistance_4E6C00 retains the x87 return of GAME.EXE
// 004E6C00 (PE32 file offset 0x0E6C00) through the FCOMP at 00546B25.
// The original uses 53-bit precision and rounds toward zero.
func monsterCollisionSurfaceDistance_4E6C00(monster, target *server.Object) float64 {
	horizontalDelta := aiDependencyAddChop53_546B63(float64(monster.WorldPosition.X), -float64(target.WorldPosition.X))
	verticalDelta := aiDependencyAddChop53_546B63(float64(monster.WorldPosition.Y), -float64(target.WorldPosition.Y))
	monsterShapeKind := monster.Shape.Kind // 004E6C14 precedes the retained arithmetic.
	ySquare := aiDependencySquareChop53_546B63(verticalDelta)
	xSquare := aiDependencySquareChop53_546B63(horizontalDelta)
	distance := aiDependencySqrtChop53_546B63(aiDependencyAddChop53_546B63(ySquare, xSquare))
	distance = subtractMonsterCollisionExtent_4E6C00(distance, &monster.Shape, monsterShapeKind)
	distance = subtractMonsterCollisionExtent_4E6C00(distance, &target.Shape, target.Shape.Kind)
	minimum := float64(float32(0.01)) // Original DWORD at 00583A9C.
	// The clamp tests C0 only, so less and unordered both use minimum.
	if !(distance >= minimum) {
		return minimum
	}
	return distance
}

func monsterDependencyObjectDistance_546B13(monster *server.Object, condition *server.AIStackItem, closer bool) bool {
	target := condition.ArgObj(2)
	if target == nil {
		return false
	}
	// GAME.EXE reads the distance limit at PE32 +0x04 after the collision-distance call.
	distance := monsterCollisionSurfaceDistance_4E6C00(monster, target)
	distanceLimit := float64(condition.ArgF32(0))
	if closer {
		return !(distance > distanceLimit) // 00546B55: less/equal/unordered pass.
	}
	return distance > distanceLimit // 00546B2D: only ordered strict greater passes.
}
