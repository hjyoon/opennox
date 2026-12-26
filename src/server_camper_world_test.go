package opennox

import (
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMatchCamperAlarmUsesMatchModeAndRule(t *testing.T) {
	const online = noxflags.GameOnline
	const arena = noxflags.GameModeArena
	const chat = noxflags.GameModeChat
	const ctf = noxflags.GameModeCTF
	const elimination = noxflags.GameModeElimination
	const ended = noxflags.GameRoundEnded
	const camperAlarm = legacy.ServerRuleCamperAlarm

	for _, tc := range []struct {
		name               string
		activeFlags, flags noxflags.GameFlag
		activeRules, rules uint32
		wantUpdate         bool
	}{
		{name: "enabled in online arena", activeFlags: arena, flags: arena | online, rules: camperAlarm, wantUpdate: true},
		{name: "offline arena", activeFlags: arena | online, flags: arena, activeRules: camperAlarm, rules: camperAlarm},
		{name: "disabled in online arena", activeFlags: arena | online, flags: arena | online, activeRules: camperAlarm},
		{name: "CTF forces the alarm", activeFlags: arena, flags: ctf | online, wantUpdate: true},
		{name: "Elimination forces the alarm", activeFlags: arena, flags: elimination | online, wantUpdate: true},
		{name: "Chat skips the alarm", activeFlags: arena | online, flags: chat | online, activeRules: camperAlarm, rules: camperAlarm},
		{name: "active round ended", activeFlags: arena | ended, flags: ctf | online, wantUpdate: true},
		{name: "ticking round ended", activeFlags: arena | online, flags: arena | online | ended, activeRules: camperAlarm, rules: camperAlarm},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy.InitBlobData()
			consoleCommandTestFlags(t)
			lastReport := memmap.PtrUint64(0x5D4594, lastLatencyReportTickOffset_74E728)
			oldActive, oldReport := noxServer, *lastReport
			*lastReport = 0
			t.Cleanup(func() { noxServer, *lastReport = oldActive, oldReport })

			active := &Server{Server: server.New(nil, nil, nil)}
			match := &Server{Server: server.New(nil, nil, nil)}
			t.Cleanup(active.Server.Close)
			t.Cleanup(match.Server.Close)
			active.GameFlags.Flags_5D53A4 = tc.activeFlags | noxflags.GameHost
			active.ServerRuleWords().Flags_5D5330 = tc.activeRules
			noxServer = active
			t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))
			match.GameFlags.Flags_5D53A4 = tc.flags | noxflags.GameHost
			match.ServerRuleWords().Flags_5D5330 = tc.rules
			match.SetFrame(100)
			match.Players.Camper.LastCheck = 25
			match.Players.Camper.StartTime = 10

			match.updateServerMatch_4D2DA0(0)
			wantCheck := uint32(25)
			if tc.wantUpdate {
				wantCheck = 100
			}
			if got := match.Players.Camper.LastCheck; got != wantCheck {
				t.Fatalf("camper check frame = %d, want %d", got, wantCheck)
			}
			if got := active.Players.Camper.LastCheck; got != 0 {
				t.Fatalf("secondary tick updated the active camper check to %d", got)
			}
		})
	}
}
