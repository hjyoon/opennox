package legacy

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestHammerGameplayConversions538960(t *testing.T) {
	for _, tc := range []struct {
		strength, want int32
	}{
		{5, 0},
		{37, 3},
		{255, 25},
		{-37, -3},
		{math.MaxInt32, 214748352},
		{math.MinInt32, -214748368},
	} {
		if got := hammerQuakeMagnitude_539767(tc.strength); got != tc.want {
			t.Errorf("quake strength %d = %d, want %d", tc.strength, got, tc.want)
		}
	}

	origin := types.Ptf(2047.998046875, 5851.341796875)
	cosine := math.Float32frombits(0x3f7fec43)
	sine := math.Float32frombits(0x3cc90ab1)
	impact := hammerImpactPoint_539703(origin, cosine, sine)
	want := types.Ptf(math.Float32frombits(0x45022fcc), math.Float32frombits(0x45b6e19b))
	if impact != want {
		t.Fatalf("hammer impact = %v, want %v", impact, want)
	}
}
