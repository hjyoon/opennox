package opennox

import (
	"github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// popScriptJournalTarget reads the key index and recipient word. Zero
// selects all players. An unresolved nonzero word suppresses the command.
func (s *noxScript) popScriptJournalTarget() (*server.Object, string, bool) {
	keyIndex := s.PopU32()
	recipientHandle := s.PopI32()
	if recipientHandle == 0 {
		return nil, s.GetString(keyIndex), true
	}
	recipient := s.ScriptToObject(int(recipientHandle))
	if recipient == nil {
		return nil, "", false
	}
	return recipient, s.GetString(keyIndex), true
}

// GAME.EXE PE32 file offset 0x1154E0. The single-recipient branch plays
// sound 903 when any bit in the original 0x0B mask is set.
func addScriptJournalEntry_5154E0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	entryType := script.PopU32()
	recipient, message, ok := script.popScriptJournalTarget()
	if !ok {
		return 0
	}
	world := script.s
	if recipient == nil {
		for playerUnit := world.Players.FirstUnit(); playerUnit != nil; playerUnit = world.Players.NextUnit(playerUnit) {
			world.addPlayerJournalEntry_427500(playerUnit, message, uint16(entryType))
		}
		return 0
	}
	world.addPlayerJournalEntry_427500(recipient, message, uint16(entryType))
	if entryType&0x0B != 0 {
		world.Audio.EventObjNative501960(sound.SoundJournalEntryAdd, recipient, 0, 0)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x115550.
func deleteScriptJournalEntry_515550(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if recipient, message, ok := script.popScriptJournalTarget(); ok {
		api := script.s.noxScriptP()
		api.JournalDelete(api.toObj(recipient), message)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x1155A0.
func editScriptJournalEntry_5155A0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	entryType := script.PopU32()
	if recipient, message, ok := script.popScriptJournalTarget(); ok {
		api := script.s.noxScriptP()
		api.JournalEdit(api.toObj(recipient), message, ns.EntryType(int32(entryType)))
	}
	return 0
}
