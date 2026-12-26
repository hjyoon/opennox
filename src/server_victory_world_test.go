package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestScoreVictoryUsesTheTickingMatch(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	const arena, elimination, coop = noxflags.GameModeArena, noxflags.GameModeElimination, noxflags.GameModeCoopTeam
	const player, team = netmsg.MSG_REPORT_DEATHMATCH_WINNER, netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER
	for _, tc := range []struct {
		name       string
		mode       noxflags.GameFlag
		limit      uint16
		teamScore  int32
		deaths     uint32
		rival      bool
		wantReport netmsg.Op
	}{
		{name: "tick below its limit", mode: arena, limit: 6, teamScore: 4},
		{name: "team precedes an eligible player", mode: arena, limit: 5, teamScore: 5, wantReport: team},
		{name: "player reaches Arena limit", mode: arena, limit: 5, teamScore: 4, wantReport: player},
		{name: "team co-op skips the check", mode: coop, limit: 5, teamScore: 5},
		{name: "Elimination has a rival", mode: elimination, limit: 3, deaths: 2, rival: true, wantReport: player},
		{name: "Elimination has no rival", mode: elimination, limit: 3, deaths: 2},
		{name: "Elimination compares signed deaths", mode: elimination, limit: 3, deaths: 0x80000000, rival: true, wantReport: player},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newWorld := func() *Server {
				world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
				t.Cleanup(world.Server.Close)
				world.Map.Init()
				t.Cleanup(world.Map.Free)
				return world
			}
			active, world := newWorld(), newWorld()
			noxServer = active
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | arena
			world.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.mode
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.SetFrame(7)
			world.SetFrame(0x89abcdef)
			legacy.SetGameModeScoreLimitInWorld_409FB0(active.Server, uint16(arena), 1)
			legacy.SetGameModeScoreLimitInWorld_409FB0(world.Server, uint16(tc.mode), tc.limit)
			active.Teams.GetOrCreate(7).Score = 10
			world.Teams.GetOrCreate(2).Score = tc.teamScore
			p := world.Players.ResetInd(3)
			p.Active, p.PlayerInd, p.Score, p.DeathCount = 1, 3, 5, tc.deaths
			p.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, NetCode: 0x1234, UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: p})}
			if tc.rival {
				rival := world.Players.ResetInd(4)
				rival.Active, rival.PlayerInd, rival.DeathCount = 1, 4, uint32(tc.limit)
				rival.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, NetCode: 0x2345, UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: rival})}
			}
			active.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
				t.Errorf("other match emitted an active winner report: %x", packet)
				return 1
			}
			var reports [][]byte
			world.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				if recipient != 255 || related != nil || remove != 1 || sequence != 1 {
					t.Errorf("winner report queue arguments = %d/%p/%d/%d", recipient, related, remove, sequence)
				}
				if !world.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded) {
					t.Error("winner report was sent before setting the round-ended flag")
				}
				reports = append(reports, bytes.Clone(packet))
				return 1
			}
			world.updateWorldObjects_51B100()
			if active.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded) {
				t.Error("ticking match ended the active round")
			}
			wantWin := tc.wantReport != 0
			if ended := world.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded); ended != wantWin {
				t.Errorf("ticking match ended = %t, want %t", ended, wantWin)
			}
			if !wantWin {
				if len(reports) != 0 {
					t.Fatalf("unexpected winner report: %x", reports)
				}
				return
			}
			want := []byte{byte(tc.wantReport), 0x34, 0x12, 0, 0xef, 0xcd, 0xab, 0x89}
			if tc.wantReport == team {
				want[1], want[2] = 2, 0
			}
			if len(reports) != 1 || !bytes.Equal(reports[0], want) {
				t.Errorf("winner report = %x, want %x", reports, want)
			}
		})
	}
}
