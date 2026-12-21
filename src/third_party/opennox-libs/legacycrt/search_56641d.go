package legacycrt

// Search_56641D starts at the lower middle entry and returns immediately on
// equality. Compare the search key against the supplied entry.
func Search_56641D[T any](entries []T, compare func(*T) int) *T {
	for len(entries) != 0 {
		middle := (len(entries) - 1) / 2
		switch order := compare(&entries[middle]); {
		case order < 0:
			entries = entries[:middle]
		case order > 0:
			entries = entries[middle+1:]
		default:
			return &entries[middle]
		}
	}
	return nil
}
