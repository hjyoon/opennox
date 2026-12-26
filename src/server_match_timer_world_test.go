package opennox

import (
	"bytes"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMatchTimeLimitUsesTheTickingMatch(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousPlatform := noxServer, platform.Get()
	t.Cleanup(func() {
		noxServer = previousServer
		platform.Set(previousPlatform)
	})
	platform.Set(&frameLimitTestClock{Platform: previousPlatform, now: time.Duration(0x100000020) * time.Millisecond})
	now := platformTicks()
	const arena, ctf, flagball, elimination = noxflags.GameModeArena, noxflags.GameModeCTF, noxflags.GameModeFlagBall, noxflags.GameModeElimination
	for _, tc := range []struct {
		name       string
		mode       noxflags.GameFlag
		minutes    uint8
		enabled    uint32
		deadline   uint64
		override   bool
		wantExpire bool
		wantPacket []byte
		teamScores []int32
	}{
		{name: "disabled match timer", mode: arena, minutes: 1, deadline: now - 1},
		{name: "no mode limit and no override", mode: arena, enabled: 1, deadline: now - 1},
		{name: "exact deadline", mode: arena, minutes: 1, enabled: 1, deadline: now},
		{name: "future high DWORD", mode: arena, minutes: 1, enabled: 1, deadline: now + 1<<32},
		{name: "Arena high score", mode: arena, minutes: 1, enabled: 0x100, deadline: now - 1, wantExpire: true,
			wantPacket: []byte{byte(netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER), 2, 0, 1, 0xef, 0xcd, 0xab, 0x89}},
		{name: "Elimination low score", mode: elimination, minutes: 1, enabled: 1, deadline: now - 1, wantExpire: true,
			wantPacket: []byte{byte(netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER), 3, 0, 1, 0xef, 0xcd, 0xab, 0x89}},
		{name: "CTF result", mode: ctf, minutes: 1, enabled: 1, deadline: now - 1, wantExpire: true,
			wantPacket: []byte{byte(netmsg.MSG_REPORT_FLAG_WINNER), 2, 0, 1, 0xef, 0xcd, 0xab, 0x89}},
		{name: "FlagBall result", mode: flagball, minutes: 1, enabled: 1, deadline: now - 1, wantExpire: true,
			wantPacket: []byte{byte(netmsg.MSG_REPORT_FLAG_BALL_WINNER), 2, 0, 0, 0xef, 0xcd, 0xab, 0x89}},
		{name: "FlagBall tie", mode: flagball, minutes: 1, enabled: 1, deadline: now - 1, wantExpire: true, teamScores: []int32{5, 5},
			wantPacket: []byte{byte(netmsg.MSG_REPORT_FLAG_BALL_WINNER), 0, 0, 0, 0xef, 0xcd, 0xab, 0x89}},
		{name: "FlagBall without teams", mode: flagball, minutes: 1, enabled: 1, deadline: now - 1, wantExpire: true, teamScores: []int32{},
			wantPacket: []byte{byte(netmsg.MSG_REPORT_FLAG_BALL_WINNER), 0, 0, 0, 0xef, 0xcd, 0xab, 0x89}},
		{name: "sudden death override", mode: elimination, enabled: 1, deadline: now - 1, override: true, wantExpire: true},
		{name: "Quest progression belongs to the app", mode: noxflags.GameModeQuest, minutes: 1, enabled: 1, deadline: now - 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newWorld := func() *Server {
				world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
				t.Cleanup(world.Server.Close)
				return world
			}
			active, world := newWorld(), newWorld()
			noxServer = active
			active.GameFlags.Flags_5D53A4 = arena | noxflags.GameHost
			world.GameFlags.Flags_5D53A4 = tc.mode | noxflags.GameHost
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.SetFrame(7)
			world.SetFrame(0x89abcdef)
			world.lastLatencyReportMillis_74E728 = now
			active.ServerRuleWords().TimeLimitMinutes_5D5340[legacy.GameModeRuleIndex_409A70(int(arena))] = 1
			world.ServerRuleWords().TimeLimitMinutes_5D5340[legacy.GameModeRuleIndex_409A70(int(tc.mode))] = tc.minutes
			active.MatchTimer.SetDeadlineMillis(now - 1)
			world.MatchTimer.SetDeadlineMillis(tc.deadline)
			world.MatchTimer.Enabled_588234 = tc.enabled
			world.GameFlags.CountdownOverride_5D539C = tc.override
			active.Teams.GetOrCreate(7).Score = 10
			scores := tc.teamScores
			if scores == nil {
				scores = []int32{5, 2}
			}
			for i, score := range scores {
				world.Teams.GetOrCreate(server.TeamID(i + 2)).Score = score
			}
			const recipient = 3
			if tc.override {
				world.NetList.Init()
				t.Cleanup(world.NetList.Free)
				p := world.Players.ResetInd(recipient)
				p.Active, p.PlayerInd = 1, recipient
				p.ViewCenterPos.X, p.ViewCenterPos.Y = -2.9, 65537.9
				p.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, NetCode: 0x1234,
					UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: p})}
			}
			active.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
				t.Errorf("the secondary tick submitted an active packet: %x", packet)
				return 1
			}
			var reports [][]byte
			world.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
				reports = append(reports, bytes.Clone(packet))
				return 1
			}
			world.updateServerMatch_4D2DA0(now)
			if active.MatchTimer.Enabled_588234 != 1 || active.GameFlags.Flags_5D53A4 != arena|noxflags.GameHost {
				t.Error("the secondary tick changed the active timer or round")
			}
			wantEnabled := tc.enabled
			if tc.wantExpire {
				wantEnabled = 0
			}
			if got := world.MatchTimer.Enabled_588234; got != wantEnabled {
				t.Errorf("timer enabled word = %#x, want %#x", got, wantEnabled)
			}
			ended := world.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded)
			suddenDeath := world.GameFlags.Flags_5D53A4.Has(noxflags.GameSuddenDeath)
			if ended != (tc.wantPacket != nil) || suddenDeath != tc.override {
				t.Errorf("round flags = %s", world.GameFlags.Flags_5D53A4)
			}
			if tc.wantPacket == nil {
				if len(reports) != 0 {
					t.Errorf("unexpected winner reports: %x", reports)
				}
			} else if len(reports) != 1 || !bytes.Equal(reports[0], tc.wantPacket) {
				t.Errorf("winner reports = %x, want %x", reports, tc.wantPacket)
			}
			if tc.override {
				queue := world.NetList.ByInd(recipient, netlist.Kind1)
				wantNotice := append([]byte{byte(netmsg.MSG_INFORM), server.InformSign, 0}, "Settings.c:SuddenDeathStart\x00"...)
				wantFlash := []byte{byte(netmsg.MSG_FX_WHITE_FLASH), 0xfe, 0xff, 0x01, 0x00}
				if notice, flash := queue.Get(), queue.Get(); !bytes.Equal(notice, wantNotice) || !bytes.Equal(flash, wantFlash) || queue.Count() != 0 {
					t.Errorf("sudden death messages = %x and %x, want %x then %x", notice, flash, wantNotice, wantFlash)
				}
			}
		})
	}
}
