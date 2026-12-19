package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Standalone legacy tests run before the application loads the original blob.
func installOriginalBuffIterationTable(t *testing.T) {
	t.Helper()
	order := [...]uint32{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
		16, 17, 18, 19, 20, 21, 22, 24, 25, 27, 29, 26, 23, 0,
	}
	count := &worldWordStorage.buffIterationTableCount_597244
	previousCount := *count
	var previous [len(order)]uint32
	for index, value := range order {
		entry := memmap.PtrUint32(0x587000, buffIterationTableOffset_5971D0+4*uintptr(index))
		previous[index] = *entry
		*entry = value
	}
	*count = uint32(len(order))
	t.Cleanup(func() {
		*count = previousCount
		for index, value := range previous {
			*memmap.PtrUint32(0x587000, buffIterationTableOffset_5971D0+4*uintptr(index)) = value
		}
	})
}
