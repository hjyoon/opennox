package server

import (
	"encoding/hex"
	"testing"
)

func TestLegacyQuestPlayerDetails4D9DB0(t *testing.T) {
	s := new(Server)
	for _, tc := range []struct {
		recipient     int
		code, details uint32
		want          string
	}{
		{7, 0x12347654, 0xabcdef01, "f01501efcdab5476"},
		{3, 0x8000ffff, 0, "f01500000000ffff"},
		{0, 0, 0xffffffff, "f015ffffffff0000"},
	} {
		calls := 0
		s.NetSendPacketXxx = func(to int, data []byte, related *Object, remove, sequence int) int {
			calls++
			if to != tc.recipient || related != nil || remove != 1 || sequence != ImportantPacketUnsequenced || hex.EncodeToString(data) != tc.want {
				t.Fatalf("queued details %d %x %p %d %d, want recipient %d, packet %s", to, data, related, remove, sequence, tc.recipient, tc.want)
			}
			return 77
		}
		if got := s.sendQuestPlayerDetails_4D9DB0(tc.recipient, &Object{NetCode: tc.code}, tc.details); got != 77 || calls != 1 {
			t.Fatalf("send returned %d, calls = %d", got, calls)
		}
	}
}

func TestLegacyQuestReports4D6290(t *testing.T) {
	s, updates, units := newQuestStatsServer4D6540(make([]questStatsPlayerFixture4D6540, 8))
	p := updates[7].Player
	p.questStagesCleared, p.questReportReservedWord = 0xffff1234, 0x10002
	p.questAnkhsUsed, p.questMonsterKills = 0x8000ffff, 0x13572468
	p.questGeneratorsDestroyed, p.questSecretsFound = 0x1234abcd, 0xfff08000
	p.questStageSecrets, p.questScoreboardSecrets = 0x1111, 0x2222
	p.questBonusPoints, p.questScoreStage = 0xdead5678, 0x3333

	// Inputs and packets from toolchain/oracle/game_exe_quest_stat_packets.py.
	for _, tc := range []struct {
		send func(*Object) int
		want string
	}{
		{s.sendQuestStagesCleared_4D6360, "f0053412"},
		{s.sendQuestAnkhsUsed_4D63B0, "f006ffff"},
		{s.sendQuestMonsterKills_4D6400, "f0076824"},
		{s.sendQuestGeneratorsDestroyed_4D6450, "f008cdab"},
		{s.sendQuestSecretsFound_4D64A0, "f0090080"},
		{s.sendQuestBonusPoints_4D64F0, "f00a7856"},
		{s.sendQuestStatSummary_4D6290, "f00b34120200ffff6824cdab00807856"},
	} {
		var calls int
		s.NetSendPacketXxx = func(to int, data []byte, related *Object, remove, sequence int) int {
			calls++
			if to != 7 || related != nil || remove != 1 || sequence != ImportantPacketUnsequenced {
				t.Fatalf("%s: queue args %d %p %d %d", tc.want, to, related, remove, sequence)
			}
			if hex.EncodeToString(data) != tc.want {
				t.Fatalf("sent %x, want %s", data, tc.want)
			}
			return 77
		}
		if got := tc.send(nil); got != 0 || calls != 0 {
			t.Fatalf("%s: nil unit returned %d with %d calls", tc.want, got, calls)
		}
		if got := tc.send(&units[7]); got != 77 || calls != 1 {
			t.Fatalf("%s: returned %d with %d calls", tc.want, got, calls)
		}
	}

	var calls int
	s.NetSendPacketXxx = func(to int, data []byte, related *Object, remove, sequence int) int {
		calls++
		if to != 7 || len(data) != 90 || data[0] != 0xf0 || data[1] != 0x0c || sequence != ImportantPacketSequenced {
			t.Fatalf("unexpected automatic report to %d: %x, sequence %d", to, data, sequence)
		}
		return 1
	}
	s.SendQuestStats4D6770(7, 1, 1)
	if calls != 1 {
		t.Fatalf("normal scoreboard made %d sends, want one", calls)
	}
}
