//go:build cgo

package legacy

import "testing"

func TestLegacyQuestStateWordsRetainSignedValuesAndPreviousStage(t *testing.T) {
	for _, offset := range []uintptr{
		SoloQuestMenuRequestOffset_75041C, questWarpEntryFrameOffset_750420,
		questMapTransitionReadyOffset_750428, questRestoreQueuedOffset_750430,
		questPreviousRegionCountOffset_750438, QuestModeSelectionOffset_750454,
		QuestJoinSelectionOffset_750458, QuestDisconnectAfterSaveOffset_7504E0,
	} {
		cell := legacyQuestStateWord(offset)
		previous := *cell
		t.Cleanup(func() { *cell = previous })
	}
	for _, result := range []struct {
		name     string
		set, get int32
		want     int32
	}{
		{"quest mode", int32(nox_xxx_setQuest_4D6F60(-17)), int32(nox_xxx_isQuest_4D6F50()), -17},
		{"quest selection", int32(sub_4D6F80(0x71345678)), int32(sub_4D6F70()), 0x71345678},
		{"retry setting", int32(sub_4D7440(-201)), int32(sub_4D7430()), -201},
		{"warp setting", int32(sub_4D76E0(-1073741824)), int32(sub_4D76F0()), -1073741824},
	} {
		if result.set != result.want || result.get != result.want {
			t.Errorf("%s setter=%#x getter=%#x, want %#x", result.name, result.set, result.get, result.want)
		}
	}
	*legacyQuestStateWord(SoloQuestMenuRequestOffset_75041C) = 0xc3470001
	if got := uint32(sub_4D6FA0()); got != 0xc3470001 {
		t.Errorf("quest startup word %#x, want %#x", got, uint32(0xc3470001))
	}
	if got := sub_4D75F0(-2); got != -2 || *legacyQuestStateWord(questWarpEntryFrameOffset_750420) != 0xfffffffe {
		t.Errorf("quest timer return %d, word %#x", got, *legacyQuestStateWord(questWarpEntryFrameOffset_750420))
	}

	initialStage := sub_4D72D0(-52763)
	t.Cleanup(func() { sub_4D72D0(initialStage) })
	if got := sub_4D7300(); got != initialStage {
		t.Fatalf("previous-stage word %d, want %d", got, initialStage)
	}
	if got := sub_4D72D0(0x7c987654); got != -52763 || sub_4D7300() != -52763 {
		t.Fatalf("stage rotation return %d, previous word %d", got, sub_4D7300())
	}

	players := legacyQuestStateWord(QuestDisconnectAfterSaveOffset_7504E0)
	*players = ^uint32(0)
	if mask := uint32(sub_4D79A0(-1)); mask != 0x7fffffff || *players != 0x7fffffff {
		t.Fatalf("client 31 mask %#x, stored %#x", mask, *players)
	}
	if mask := uint32(sub_4D79A0(33)); mask != 0xfffffffd || *players != 0x7ffffffd {
		t.Fatalf("wrapped client 1 mask %#x, stored %#x", mask, *players)
	}
}

func TestQuestStageAndWarpPacketsRetainTheirQueueModes(t *testing.T) {
	objectStatusTestServer(t, 2)
	setImportantRecipientMaskC(1 << 6)
	if result := sub_4D7280(6, -5); result != 1 {
		t.Fatalf("warp status result %d", result)
	}
	if result := sub_4D7450(6, -260); result != 1 {
		t.Fatalf("quest stage result %d", result)
	}
	first, _ := importantNativeListC()
	checkObjectStatusPacket(t, first, 6, []byte{0xf0, 29, 0xfc, 0xfe}, 0, 1)
	checkObjectStatusPacket(t, importantPacketNextC(first), 6, []byte{0xf0, 24, 0xfb}, 1, 1)
}

func TestQuestSilverKeySharingCABIStoresFullWord(t *testing.T) {
	srv := objectStatusTestServer(t, 1)
	for _, tc := range []struct {
		set     func()
		word    uint32
		enabled bool
	}{
		{func() { sub_4D72B0(0) }, 0, false},
		{func() { sub_4D72B0(1) }, 1, true},
		{func() { sub_4D72B0(2) }, 2, false},
		{func() { sub_4D72B0(-2147483648) }, 0x80000000, false},
		{func() { sub_4D72B0(-1) }, 0xffffffff, false},
	} {
		tc.set()
		if got := uint32(sub_4D72C0()); got != tc.word {
			t.Errorf("state word %#x, want %#x", got, tc.word)
		}
		if got := srv.Doors.QuestSilverKeySharing_4D72C0(); got != tc.enabled {
			t.Errorf("for state %#x, enabled is %v, want %v", tc.word, got, tc.enabled)
		}
	}
}
