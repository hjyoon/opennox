package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestQuestJournalUsesTheScriptWorldAcrossMapChanges(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	const journalMapNameOffset = 0x753A6C - 0x5D4594
	mapNameBuffer := memmap.Slice(0x5D4594, journalMapNameOffset)[:132]
	oldJournalMap := bytes.Clone(mapNameBuffer)
	oldServer, oldMap, oldDirty := noxServer, legacy.CurrentMapFilename_409B30(), legacy.ServerSettingsDirty_40A680()
	oldRestore := *legacy.SoloMapRestoreInWorld(nil)
	*legacy.SoloMapRestoreInWorld(nil) = server.SoloMapRestoreState{}
	const counter = "WorldJournalIsolationCount"
	const fraction = "WorldJournalFixture:Fraction"
	t.Cleanup(func() {
		legacy.QuestJournalDelete5007E0("*:WorldJournalIsolationCount")
		legacy.QuestJournalDelete5007E0("WorldJournalFixture:*")
		copy(mapNameBuffer, oldJournalMap)
		*legacy.SoloMapRestoreInWorld(nil) = oldRestore
		noxServer = oldServer
		legacy.SetCurrentMapFilename_409D70(oldMap)
		if oldDirty == 0 {
			legacy.ClearServerSettingsDirty_40A690()
		}
	})
	active, other := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(other.Close)
	noxServer = active
	activeScript, otherScript := active.noxScriptP(), other.noxScriptP()
	active.setCurrentMapFilename_409D70("mapalpha.map")
	active.restoreMapEntryState_4D1DD0()
	activeScript.SetQuestStatus(31, counter)
	activeScript.SetQuestStatusFloat(1.25, fraction)

	other.setCurrentMapFilename_409D70("mapbeta.map")
	other.restoreMapEntryState_4D1DD0()
	otherScript.SetQuestStatus(47, counter)
	otherScript.SetQuestStatusFloat(-3.5, fraction)
	if got := activeScript.GetQuestStatus(counter); got != 31 {
		t.Errorf("another map's entry replaced the active unqualified value with %d", got)
	}
	if got := activeScript.GetQuestStatusFloat(fraction); got != 1.25 {
		t.Errorf("the active qualified value = %v, want 1.25", got)
	}
	if got := otherScript.GetQuestStatus("MapBETA:" + counter); got != 47 {
		t.Errorf("the other map's qualified value = %d, want 47", got)
	}

	other.setCurrentMapFilename_409D70("MapAlpha.map")
	other.restoreMapEntryState_4D1DD0()
	if got := otherScript.GetQuestStatus(counter); got != 0 {
		t.Errorf("the second match read value %d from the first match on the same map", got)
	}
	otherScript.SetQuestStatus(53, counter)
	otherScript.ResetQuestStatus("WorldJournalFixture:*")
	if got := activeScript.GetQuestStatus(counter); got != 31 {
		t.Errorf("the active match's value on the same map = %d, want 31", got)
	}
	if activeScript.GetQuestStatusFloat(fraction) != 1.25 || otherScript.GetQuestStatusFloat(fraction) != 0 {
		t.Error("the wildcard reset did not stay within the other match")
	}
	if got := otherScript.GetQuestStatus("mapbeta:" + counter); got != 47 {
		t.Errorf("old map entry = %d after switching maps, want 47", got)
	}
}
