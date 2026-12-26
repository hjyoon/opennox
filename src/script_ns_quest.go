package opennox

import (
	"github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s noxScriptNS) GetQuestStatus(name string) int {
	return int(legacy.QuestJournalGetIntInWorld_500750(s.s.Server, name))
}

func (s noxScriptNS) GetQuestStatusFloat(name string) float32 {
	return legacy.QuestJournalGetFloatInWorld_500770(s.s.Server, name)
}

func (s noxScriptNS) SetQuestStatus(status int, name string) {
	legacy.QuestJournalSetIntInWorld_500540(s.s.Server, name, int32(status))
}

func (s noxScriptNS) SetQuestStatusFloat(status float32, name string) {
	legacy.QuestJournalSetFloatInWorld_5006B0(s.s.Server, name, status)
}

func (s noxScriptNS) ResetQuestStatus(name string) {
	legacy.QuestJournalDeleteInWorld_5007E0(s.s.Server, name)
}

func (s noxScriptNS) JournalEntry(obj ns.Obj, msg ns.StringID, typ ns.EntryType) {
	if obj == nil {
		rebuild := false
		for _, it := range s.s.Players.ListUnits() {
			if entry := s.s.JournalEntryAdd427500(it, string(msg), uint16(typ)); entry != nil && journalHostObjectNS(it) {
				rebuild = true
			}
		}
		if rebuild {
			legacy.RebuildClientJournalHeight_469BC0()
		}
		return
	}
	unit := journalObjectNS(obj)
	if unit == nil {
		return
	}
	s.s.addPlayerJournalEntry_427500(unit, string(msg), uint16(typ))
	if (typ & 0xB) != 0 {
		s.s.Audio.EventObj(sound.SoundJournalEntryAdd, unit, 0, 0)
	}
}

// addPlayerJournalEntry_427500 refreshes the local host's journal after
// insertion, as at GAME.EXE 00427545. PE32 file offset 0x027500.
func (s *Server) addPlayerJournalEntry_427500(unit *server.Object, message string, entryType uint16) {
	if entry := s.JournalEntryAdd427500(unit, message, entryType); entry != nil && journalHostObjectNS(unit) {
		legacy.RebuildClientJournalHeight_469BC0()
	}
}

func (s noxScriptNS) JournalEdit(obj ns.Obj, message ns.StringID, typ ns.EntryType) {
	if obj == nil {
		s.s.JournalEntryUpdateAll427770(string(message), uint16(typ))
		return
	}
	s.s.JournalEntryUpdate427720(journalObjectNS(obj), string(message), uint16(typ))
}

func (s noxScriptNS) JournalDelete(obj ns.Obj, message ns.StringID) {
	if obj == nil {
		s.s.JournalEntryRemoveAll427680(string(message), legacy.RebuildClientJournalHeight_469BC0)
		return
	}
	unit := journalObjectNS(obj)
	if s.s.JournalEntryRemove427630(unit, string(message)) && journalHostObjectNS(unit) {
		legacy.RebuildClientJournalHeight_469BC0()
	}
}

func (s noxScriptNS) JournalEntryStr(obj ns.Obj, msg string, typ ns.EntryType) {
	s.JournalEntry(obj, ns.StringID(msg), typ)
}

func (s noxScriptNS) JournalEditStr(obj ns.Obj, message string, typ ns.EntryType) {
	s.JournalEdit(obj, ns.StringID(message), typ)
}

func (s noxScriptNS) JournalDeleteStr(obj ns.Obj, message string) {
	s.JournalDelete(obj, ns.StringID(message))
}

func journalObjectNS(obj ns.Obj) *server.Object {
	if obj == nil {
		return nil
	}
	serverObj, ok := obj.(server.Obj)
	if !ok {
		return nil
	}
	return server.ToObject(serverObj)
}

func journalHostObjectNS(unit *server.Object) bool {
	return unit != nil && unit.ControllingPlayer().PlayerInd == server.HostPlayerIndex
}
