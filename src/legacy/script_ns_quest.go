package legacy

import (
	"github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_comJournalEntryAdd_427500(playerUnit *server.Object, messageID ns.StringID, entryType ns.EntryType) {
	journalEntryAddLegacy427500(playerUnit, string(messageID), uint16(entryType))
}
