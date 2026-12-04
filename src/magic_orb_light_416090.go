//go:build !server

package opennox

import "math"

// Magic orbs and trails store light intensity with FSTPS under gameplay's
// round-toward-zero control word. The trails store at 004B5ED3 and 004B5FEF.
func magicDrawSpill32_4B98A0(value float64) float32 {
	stored := float32(value)
	if math.Abs(float64(stored)) > math.Abs(value) {
		stored = math.Nextafter32(stored, 0)
	}
	return stored
}
