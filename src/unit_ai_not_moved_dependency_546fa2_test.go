package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

func TestAINotMovedDependency546FA2OriginalCoordinateComparison(t *testing.T) {
	nan := float32(math.NaN())
	for _, test := range []struct {
		name              string
		current, previous types.Pointf
		pass              bool
	}{
		{"same", types.Ptf(10, 20), types.Ptf(10, 20), true},
		{"different X", types.Ptf(11, 20), types.Ptf(10, 20), false},
		{"different Y", types.Ptf(10, 21), types.Ptf(10, 20), false},
		{"unordered X", types.Ptf(nan, 20), types.Ptf(10, 20), true},
		{"unordered Y", types.Ptf(10, 20), types.Ptf(10, nan), true},
		{"unordered X and different Y", types.Ptf(nan, 21), types.Ptf(10, 20), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			s, unit, _, _ := aiAliveDependencyNative546A70(t)
			unit.WorldPosition, unit.PreviousPosition = test.current, test.previous
			update := unit.UpdateDataMonster()
			update.AIStack[0] = server.AIStackItem{Action: uint32(ai.ACTION_WAIT), Args: [4]uintptr{7}}
			update.AIStack[1] = server.AIStackItem{Action: uint32(ai.DEPENDENCY_NOT_MOVED)}
			update.AIStack[2] = server.AIStackItem{Action: uint32(ai.ACTION_WAIT), Args: [4]uintptr{900}}
			update.AIStackIndex = 2

			(&aiData{s: s}).applyMonsterActionDependencies_546A70(unit)

			wantIndex := int8(0)
			if test.pass {
				wantIndex = 2
			}
			if update.AIStackIndex != wantIndex {
				t.Fatalf("action stack index = %d, want %d", update.AIStackIndex, wantIndex)
			}
		})
	}
}
