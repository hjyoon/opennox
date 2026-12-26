package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectiveMapAssignsPlayersInTheLoadingWorld(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldServer := noxServer
	oldLocalNetCode := legacy.ClientPlayerNetCode()
	t.Cleanup(func() {
		noxServer = oldServer
		legacy.ClientSetPlayerNetCode(oldLocalNetCode)
	})

	for _, scenario := range []struct {
		name string
		mode noxflags.GameFlag
	}{
		{"CTF", noxflags.GameModeCTF},
		{"FlagBall", noxflags.GameModeFlagBall},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			active := server.New(nil, console.NewMultiPrinter(), strman.New())
			loading := server.New(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(active.Close)
			t.Cleanup(loading.Close)
			noxServer = &Server{Server: active}
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
			loading.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameOnline | scenario.mode
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()

			const netCode = 0x10042
			const playerType = 0x73
			addPlayer := func(world *server.Server) *server.Object {
				unit := &server.Object{ObjClass: object.ClassPlayer, NetCode: netCode, TypeInd: playerType}
				player := world.Players.ResetInd(0)
				player.Active, player.NetCodeVal, player.PlayerUnit = 1, netCode, unit
				world.Objs.SetObjects(unit)
				return unit
			}
			activePlayer, loadingPlayer := addPlayer(active), addPlayer(loading)
			activeTeam, loadingTeam := active.Teams.GetOrCreate(1), loading.Teams.GetOrCreate(2)
			active.Map.FlagObjectCount_654D58 = 9
			loading.Objs.SetObjects(&server.Object{ObjClass: object.ClassFlag, ObjNext: loadingPlayer})
			active.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int {
				t.Error("assignment sent an update through the active world")
				return 0
			}
			packets := 0
			loading.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				want := []byte{byte(netmsg.MSG_TEAM_MSG), 1, 2, 0, 0, 0, 0x42, 0, playerType, 0}
				if !bytes.Equal(packet, want) || recipient != server.ImportantExcludeRecipient|server.HostPlayerIndex ||
					related != nil || remove != 1 || sequence != server.ImportantPacketSequenced {
					t.Errorf("team announcement: %x to %d (%p, %d, %d)", packet, recipient, related, remove, sequence)
				}
				if loadingPlayer.TeamVal.ID != loadingTeam.ID() {
					t.Error("the roster packet must follow attachment")
				}
				packets++
				return 1
			}

			s := &Server{Server: loading}
			if !s.MapInfoSetFlags417EC0() || loading.Map.FlagObjectCount_654D58 != 1 || active.Map.FlagObjectCount_654D58 != 9 {
				t.Fatal("map flags were not counted in the loading world")
			}
			if loadingPlayer.TeamVal.ID != loadingTeam.ID() || loading.Teams.MemberCount(loadingTeam) != 1 || packets != 1 {
				t.Errorf("loading world: player team %d, members %d, packets %d",
					loadingPlayer.TeamVal.ID, loading.Teams.MemberCount(loadingTeam), packets)
			}
			if activePlayer.TeamVal.Has() || active.Teams.MemberCount(activeTeam) != 0 {
				t.Error("map setup assigned the active world's player")
			}

			t.Run("reset and reassign before loading", func(t *testing.T) {
				oldEngine := noxflags.GetEngine()
				noxflags.SetEngine(noxflags.EngineNoRendering)
				defer noxflags.UnsetEngine(noxflags.GetEngine() &^ oldEngine)
				legacy.ClientSetPlayerNetCode(netCode)
				loading.Players.ByIndRaw(server.HostPlayerIndex).NetCodeVal = 0x10040
				loading.GameFlags.GameplayFlags_654D60 = noxflags.GameplayAutoAssignTeams | noxflags.GameplayUseTeams
				want := [][]byte{
					{byte(netmsg.MSG_TEAM_MSG), 5, 2, 0, 0, 0},
					{54},
					{byte(netmsg.MSG_TEAM_MSG), 1, 2, 0, 0, 0, 0x42, 0, playerType, 0},
				}
				packetIndex := 0
				loading.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
					if packetIndex >= len(want) {
						t.Fatalf("unexpected packet %x", packet)
					}
					teamID := loadingTeam.ID()
					wantRecipient := server.ImportantExcludeRecipient | server.HostPlayerIndex
					if packetIndex == 1 {
						teamID, wantRecipient = 0, 0
					}
					if !bytes.Equal(packet, want[packetIndex]) || recipient != wantRecipient ||
						related != nil || remove != 1 || sequence != server.ImportantPacketSequenced ||
						loadingPlayer.TeamVal.ID != teamID {
						t.Errorf("packet %d: %x to %d (%p, %d, %d), player team %d", packetIndex,
							packet, recipient, related, remove, sequence, loadingPlayer.TeamVal.ID)
					}
					packetIndex++
					return 1
				}
				s.reassignTeamsBeforeMapLoad_4D2886()
				if packetIndex != len(want) || loadingPlayer.TeamVal.ID != loadingTeam.ID() ||
					loading.Teams.MemberCount(loadingTeam) != 1 || activePlayer.TeamVal.Has() {
					t.Error("only the loading world must detach and reassign its player")
				}
				loading.GameFlags.Flags_5D53A4 |= noxflags.GameClanLadder
				s.reassignTeamsBeforeMapLoad_4D2886()
			})
		})
	}
}
