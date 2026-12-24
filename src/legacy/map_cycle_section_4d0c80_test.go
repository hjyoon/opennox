package legacy

import "testing"

func TestMapCycleSection4D0C80OriginalCaseComparison(t *testing.T) {
	// Run through the stock header table. The C-locale comparison at
	// 004D0C92 folds ASCII and leaves non-ASCII UTF-8 bytes distinct.
	for _, test := range []struct {
		header string
		mode   int32
	}{
		{"[ELIMINATION]", 0},
		{"[DEATHMATCH]", 1},
		{"[CAPTURE THE FLAG]", 2},
		{"[KING OF THE REALM]", 3},
		{"[king of the realm]", 3},
		{"[KING OF THE REALM]", -1},
		{"[FLAGBALL]", 4},
		{"[QUEST]", 5},
		{"[QUEſT]", -1},
	} {
		if got := mapCycleSectionMode_4D0C80(test.header); got != test.mode {
			t.Errorf("header %q: mode %d, want %d", test.header, got, test.mode)
		}
	}
}
