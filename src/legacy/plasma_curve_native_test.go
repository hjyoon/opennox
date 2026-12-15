package legacy

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestPlasmaCurveUsesOriginalForwardDifferenceTable(t *testing.T) {
	basis := memmap.PtrT[[4][4]int32](0x581450, plasmaHermiteBasisOffset_583AE0)
	oldBasis := *basis
	t.Cleanup(func() { *basis = oldBasis })
	*basis = [4][4]int32{{2, -2, 1, 1}, {-3, 3, -2, -1}, {0, 0, 1, 0}, {1, 0, 0, 0}}

	steps := memmap.PtrT[[4][4]float32](0x587000, plasmaForwardDifferenceMatrixOffset_5B30EC)
	oldSteps := *steps
	oldSquared, oldCubed := legacyWords.plasmaSquaredStepBits_5B3100, legacyWords.plasmaCubicStepBits_5B30FC
	t.Cleanup(func() {
		*steps = oldSteps
		legacyWords.plasmaSquaredStepBits_5B3100, legacyWords.plasmaCubicStepBits_5B30FC = oldSquared, oldCubed
	})
	*steps = [4][4]float32{{0, 0, 0, 1}}

	a := plasmaCurvePoint{}
	b := plasmaCurvePoint{x: 100}
	c := plasmaCurvePoint{y: 100}
	d := plasmaCurvePoint{y: -100}
	x, y := plasmaCurveCoefficients(a, b, c, d)
	dx, dy := plasmaCurveForwardDeltas(4, x, y)
	wantSteps := [4][4]float32{{0, 0, 0, 1}, {1.0 / 64, 1.0 / 16, 1.0 / 4, 0}, {6.0 / 64, 2.0 / 16, 0, 0}, {6.0 / 64, 0, 0, 0}}
	if *steps != wantSteps {
		t.Fatalf("PE32 forward difference matrix = %v, want %v", *steps, wantSteps)
	}
	if uint32(legacyWords.plasmaSquaredStepBits_5B3100) != math.Float32bits(1.0/16) ||
		uint32(legacyWords.plasmaCubicStepBits_5B30FC) != math.Float32bits(1.0/64) {
		t.Fatal("PE32 squared and cubed step words do not match the matrix")
	}
	want := []plasmaCurvePoint{{x: 15, y: 18}, {x: 50, y: 25},
		{x: 84, y: 18}, {x: 100}}
	for i, p := range want {
		for j := 0; j < 3; j++ {
			dx[j] += dx[j+1]
			dy[j] += dy[j+1]
		}
		got := plasmaCurvePoint{x: plasmaCurveFloatToInt(dx[0]), y: plasmaCurveFloatToInt(dy[0])}
		if got != p {
			t.Errorf("forward point %d = %+v, want %+v", i, got, p)
		}
	}
	previous := a
	count := 0
	samplePlasmaSpline_4BEDE0(a, b, c, d, 4, 0, func(from, to *plasmaCurvePoint) {
		if count >= len(want) || *from != previous || *to != want[count] {
			t.Fatalf("spline segment %d = %+v -> %+v", count, *from, *to)
		}
		previous = *to
		count++
	})
	if count != len(want) {
		t.Fatalf("spline produced %d segments, want %d", count, len(want))
	}
}
