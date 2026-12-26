package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type disconnectMatchTestHost struct {
	Server
	world *server.Server
}

func (h disconnectMatchTestHost) S() *server.Server                       { return h.world }
func (disconnectMatchTestHost) ClearMagicWallRecipientBits_4FF990(uint32) {}

func TestDisconnectUpdatesTheDepartingMatch(t *testing.T) {
	InitBlobData()
	oldServer, oldShutdown := GetServer, ShutdownRequested_446180
	t.Cleanup(func() { GetServer, ShutdownRequested_446180 = oldServer, oldShutdown })
	ShutdownRequested_446180 = func() int { return 0 }
	for _, finish := range []bool{false, true} {
		name := "no rivals resets the match"
		if finish {
			name = "one eligible survivor wins"
		}
		t.Run(name, func(t *testing.T) {
			active := server.New(nil, console.NewMultiPrinter(), strman.New())
			match := server.New(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(active.Close)
			t.Cleanup(match.Close)
			GetServer = func() Server { return disconnectMatchTestHost{world: active} }
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.GameFlags.Flags_5D53A4 = noxflags.GameModeArena | noxflags.GameHost
			match.GameFlags.Flags_5D53A4 = noxflags.GameModeElimination | noxflags.GameHost
			active.MatchTimer.Enabled_588234, match.MatchTimer.Enabled_588234 = 1, 1
			match.SetFrame(0x89abcdef)
			match.Elimination.StartFrame_5D5354 = 101
			activeTeam := active.Teams.GetOrCreate(2)
			activeTeam.Score = 12
			activePlayer := disconnectMatchTestPlayer(active, 3, 0)
			player := disconnectMatchTestPlayer(match, 3, 0)
			if finish {
				disconnectMatchTestPlayer(match, 4, server.PlayerStatusObserver|server.PlayerStatusEliminated)
			} else {
				disconnectMatchTestPlayer(active, 4, 0)
			}
			team := match.Teams.GetOrCreate(2)
			team.Score = 20
			active.NetSendPacketXxx = func(_ int, payload []byte, _ *server.Object, _, _ int) int {
				t.Errorf("departure queued a packet in the active match: %x", payload)
				return 1
			}
			var reports [][]byte
			match.NetSendPacketXxx = func(_ int, payload []byte, _ *server.Object, _, _ int) int {
				reports = append(reports, bytes.Clone(payload))
				return 1
			}
			updateMatchAfterDeparture_4DE99D(match)
			if activePlayer.Score != 9 || activePlayer.DeathCount != 4 || activeTeam.Score != 12 ||
				active.MatchTimer.Enabled_588234 != 1 || active.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded) {
				t.Error("departure changed the active match")
			}
			if finish {
				wantWinner := []byte{byte(netmsg.MSG_REPORT_DEATHMATCH_WINNER), 0x03, 0x12, 1, 0xef, 0xcd, 0xab, 0x89}
				if !match.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded) || len(reports) != 1 || !bytes.Equal(reports[0], wantWinner) {
					t.Errorf("survivor winner flags %#x, reports %x, want %x", uint32(match.GameFlags.Flags_5D53A4), reports, wantWinner)
				}
				if match.MatchTimer.Enabled_588234 != 1 || player.Score != 9 || player.DeathCount != 4 || team.Score != 20 {
					t.Error("winning round reset the timer or scores")
				}
				return
			}
			if match.MatchTimer.Enabled_588234 != 0 || player.Score != 0 || player.DeathCount != 0 || team.Score != 0 ||
				match.Elimination.StartFrame_5D5354 != match.Frame() {
				t.Error("the departing match did not reset its round")
			}
			wantScore := []byte{byte(netmsg.MSG_REPORT_LESSON), 0x03, 0x12, 0, 0, 0, 0, 0, 0, 0, 0}
			wantTeam := []byte{byte(netmsg.MSG_TEAM_MSG), server.TeamScoreResetOperation}
			if len(reports) != 2 || !bytes.Equal(reports[0], wantScore) || !bytes.Equal(reports[1], wantTeam) {
				t.Errorf("reset reports %x, want %x then %x", reports, wantScore, wantTeam)
			}
		})
	}
}

func disconnectMatchTestPlayer(world *server.Server, index ntype.PlayerInd, status uint32) *server.Player {
	player := world.Players.ResetInd(index)
	player.Active, player.StatusFlags = 1, status
	player.Score, player.DeathCount = 9, 4
	player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, NetCode: 0x1200 | uint32(index),
		UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: player})}
	return player
}
