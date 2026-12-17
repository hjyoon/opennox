package opennox

import (
	"testing"

	"github.com/opennox/libs/player"
)

func TestOriginalControlCodeClassification42D460(t *testing.T) {
	var magicMismatches, repeatMismatches []int
	for raw := range 256 {
		code := player.CtrlCode(raw)
		// The original 0042D460 and 0042D4B0 branches use DWORD comparisons.
		magic := (raw >= 20 && raw <= 30) || (raw >= 42 && raw <= 45)
		repeat := raw >= 6 && raw <= 56 && raw != 36 && raw != 37 && raw != 50
		if code.IsMagicRelated() != magic {
			magicMismatches = append(magicMismatches, raw)
		}
		if code.CanPauseMode() != repeat {
			repeatMismatches = append(repeatMismatches, raw)
		}
	}
	if len(magicMismatches) != 0 {
		t.Errorf("magic classification differs at %v", magicMismatches)
	}
	if len(repeatMismatches) != 0 {
		t.Errorf("repeat suppression differs for %d codes, starting at %d", len(repeatMismatches), repeatMismatches[0])
	}
}
