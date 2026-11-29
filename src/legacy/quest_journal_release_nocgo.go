//go:build !cgo

package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

func releaseQuestJournalEntry(entry *questJournalEntry) {
	alloc.Free(entry)
}
