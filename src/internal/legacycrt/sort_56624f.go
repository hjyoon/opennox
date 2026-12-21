package legacycrt

import "github.com/opennox/libs/legacycrt"

// Sort_56624F follows GAME.EXE's qsort at 0056624F, including its order of
// comparisons and swaps when records compare equal.
func Sort_56624F[T any](entries []T, compare func(*T, *T) int) {
	legacycrt.Sort_56624F(entries, compare)
}
