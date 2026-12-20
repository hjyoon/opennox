package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenHallExpansionChoiceAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004D5D20 compares the signed dimensions before drawing.
	data, err := os.ReadFile("testdata/mapgen_hall_expansion_choice_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Kind            uint32
		Cells, Rates    [2]int32
		Seed, FinalSeed uint32
		Expansion       int32
		Draws           []int32
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 288 {
		t.Fatalf("original expansion choices=%d, want 288", len(samples))
	}
	InitBlobData()
	branchRate := memmap.PtrInt32(0x5D4594, 0x74EB90-0x5D4594)
	roomRate := memmap.PtrInt32(0x5D4594, 0x74EB94-0x5D4594)
	savedBranch, savedRoom := *branchRate, *roomRate
	legacyCRTRand.Lock()
	savedSeed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	t.Cleanup(func() {
		*branchRate, *roomRate = savedBranch, savedRoom
		legacyCRTRand.Lock()
		legacyCRTRand.state = savedSeed
		legacyCRTRand.Unlock()
	})
	draws := 0
	for _, sample := range samples {
		name := fmt.Sprintf("kind-%d-cells-%d-%d-rates-%d-%d-seed-%d",
			sample.Kind, sample.Cells[0], sample.Cells[1], sample.Rates[0], sample.Rates[1], sample.Seed)
		draws += len(sample.Draws)
		t.Run(name, func(t *testing.T) {
			*branchRate, *roomRate = sample.Rates[0], sample.Rates[1]
			legacyCRTRand.Lock()
			legacyCRTRand.state = sample.Seed
			legacyCRTRand.Unlock()
			room := mapgenRoomGeometry{
				kind: legacyUint32(sample.Kind),
				cellDimensions: [2]mapgenDimension{
					mapgenDimension(sample.Cells[0]), mapgenDimension(sample.Cells[1]),
				},
			}
			result := int32(chooseMapgenHallExpansion_4D5D20(&room, activeMapgenThemeAlgorithm_74EB78()))
			legacyCRTRand.Lock()
			finalSeed := legacyCRTRand.state
			legacyCRTRand.Unlock()
			if result != sample.Expansion || finalSeed != sample.FinalSeed {
				t.Errorf("expansion=%d final random state=%08x, want %d, %08x after draws %v",
					result, finalSeed, sample.Expansion, sample.FinalSeed, sample.Draws)
			}
		})
	}
	if draws != 300 {
		t.Errorf("original total draws=%d, want 300", draws)
	}
}
