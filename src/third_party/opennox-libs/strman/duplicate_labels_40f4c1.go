package strman

import (
	"strings"

	"github.com/opennox/libs/legacycrt"
)

type sortedLabel struct {
	key   ID
	entry *Entry
}

// The duplicate selected at 0040F260 depends on the order of the full table
// after 0040F4C1, including entries whose keys are unique.
func (tab *stringTable) indexDuplicateLabels_40F4C1(duplicates map[ID]struct{}) {
	labels := make([]sortedLabel, len(tab.entries))
	for i := range tab.entries {
		entry := &tab.entries[i]
		labels[i] = sortedLabel{ID(legacycrt.ASCIINameKey_407B00(string(entry.ID))), entry}
	}
	legacycrt.Sort_56624F(labels, func(left, right *sortedLabel) int {
		return strings.Compare(string(left.key), string(right.key))
	})
	for key := range duplicates {
		label := legacycrt.Search_56641D(labels, func(label *sortedLabel) int {
			return strings.Compare(string(key), string(label.key))
		})
		tab.byID[key] = label.entry
	}
}
