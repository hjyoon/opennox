package noxrender

// FixedSineTable holds the 4096 signed samples initialized at GAME.EXE 0085E3E0.
type FixedSineTable [4096]int32

var fixedSineTable_85E3E0 FixedSineTable

// SetFixedSineTable_85E3E0 installs the samples during game startup.
func SetFixedSineTable_85E3E0(table FixedSineTable) {
	fixedSineTable_85E3E0 = table
}

// FixedSine_85E3E0 returns the sample for a normalized 12-bit angle index.
func FixedSine_85E3E0(index int) int32 {
	return fixedSineTable_85E3E0[index]
}
