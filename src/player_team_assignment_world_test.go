package opennox

import (
	"encoding/hex"
	"slices"
	"testing"
	"unicode/utf16"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerTeamAssignmentMissingRecords4DF3C0(t *testing.T) {
	legacy.InitBlobData()
	match := newObserverTestWorld(t)
	team := match.Teams.GetOrCreate(1)
	p := match.Players.ResetInd(3)
	p.Active, p.PlayerInd = 1, 3
	legacy.AssignPlayerTeamInWorld_4DF3C0(match.Server, nil)
	legacy.AssignPlayerTeamInWorld_4DF3C0(match.Server, p)
	if p.PlayerUnit != nil || match.Teams.FirstObjectTeam(team) != nil || match.Teams.MemberCount(team) != 0 {
		t.Fatal("missing player or unit changed team membership")
	}
}

func TestPlayerTeamAssignmentUsesItsMatch_4DF3C0(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })

	const registeredID = 0x80000003
	for _, tc := range []struct {
		name        string
		mode        noxflags.GameFlag
		useTeams    bool
		private     bool
		limit       byte
		flagCount   uint32
		registered  [2]uint32
		previous    server.TeamID
		wantTeam    server.TeamID
		wantPackets []string
	}{
		{
			name: "public team with fewer members", mode: noxflags.GameModeArena, wantTeam: 5,
			wantPackets: []string{"c4010500000003120000", "36"},
		},
		{
			name: "private Chat publishes reused slot", mode: noxflags.GameModeChat, private: true, limit: 1, wantTeam: 2,
			wantPackets: []string{"c4000200000003000080000000000005010052006500640020000326", "c4010200000003120000", "36"},
		},
		{
			name: "ladder changes existing membership at the limit", mode: noxflags.GameModeArena | noxflags.GameClanLadder,
			// GAME.EXE sends a 0x36 while detaching and another while attaching.
			registered: [2]uint32{9, registeredID}, previous: 2, wantTeam: 5,
			wantPackets: []string{"c4030500000003120000", "36", "36"},
		},
		{
			name: "CTF limit uses the flag count", mode: noxflags.GameModeCTF | noxflags.GameClanLadder,
			limit: 16, flagCount: 1, registered: [2]uint32{9},
		},
		{
			name: "FlagBall treats the flag count as signed", mode: noxflags.GameModeFlagBall | noxflags.GameClanLadder,
			limit: 16, flagCount: 0x80000000,
		},
		{
			name: "team KOTR is capped at two", mode: noxflags.GameModeKOTR | noxflags.GameClanLadder, useTeams: true,
			limit: 16, registered: [2]uint32{9, 10},
		},
		{
			name: "solo KOTR can allocate a third team", mode: noxflags.GameModeKOTR | noxflags.GameClanLadder,
			limit: 16, registered: [2]uint32{9, 10}, wantTeam: 1,
			wantPackets: []string{"c4000100000003000080000000000005030052006500640020000326", "c4010100000003120000", "36"},
		},
		{
			name: "CoopTeam descriptor has the auto-join bit", mode: noxflags.GameModeCoopTeam | noxflags.GameClanLadder,
			limit: 16, registered: [2]uint32{9, 10}, wantTeam: 1,
			wantPackets: []string{"c4000100000003000080000000000105030052006500640020000326", "c4010100000003120000", "36"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, match := newObserverTestWorld(t), newObserverTestWorld(t)
			noxServer = active
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeChat
			legacy.ActiveGameSettingsRecordInWorld_4165B0(active.Server).GameFlags = 0x8000
			active.PublishedSettings_62F0D0().PrivateTeamLimit = 0
			activeTeam := active.Teams.Create(2)
			activeTeam.SetPrivateTeamID(10)
			activePlayer := addObserverTestPlayer(t, active, 3)
			active.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				t.Errorf("team assignment sent a packet to the active match: %d %x", recipient, packet)
				return 1
			}

			match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameOnline | tc.mode
			if tc.useTeams {
				match.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
			}
			if tc.private {
				legacy.ActiveGameSettingsRecordInWorld_4165B0(match.Server).GameFlags = 0x8000
			}
			match.PublishedSettings_62F0D0().PrivateTeamLimit = tc.limit
			legacy.SetFlagObjectCountInWorld_417EC0(match.Server, tc.flagCount)
			teamTwo := match.Teams.Create(2)
			teamFive := match.Teams.Create(5)
			teamTwo.SetPrivateTeamID(tc.registered[0])
			teamFive.SetPrivateTeamID(tc.registered[1])
			player := addObserverTestPlayer(t, match, 3)
			player.PrivateTeamID = registeredID
			copy(player.PrivateTeamName[:], utf16.Encode([]rune("Red ☃")))
			peer := addObserverTestPlayer(t, match, 5)
			match.Teams.CommitObjectAttach(match.Teams.LinkObject(&peer.PlayerUnit.TeamVal, 2))
			if tc.previous != 0 {
				match.Teams.CommitObjectAttach(match.Teams.LinkObject(&player.PlayerUnit.TeamVal, tc.previous))
			}

			var packets []string
			match.NetSendPacketXxx = func(recipient int, packet []byte, obj *server.Object, disconnected, sequence int) int {
				wantRecipient := server.ImportantExcludeRecipient | server.HostPlayerIndex
				if packet[0] == 0x36 {
					wantRecipient = player.Index()
				}
				if recipient != wantRecipient || obj != nil || disconnected != 1 || sequence != server.ImportantPacketSequenced {
					t.Errorf("packet %x parameters = %d, %p, %d, %d", packet, recipient, obj, disconnected, sequence)
				}
				if packet[0] == 0xc4 && packet[1] == 0 && player.PlayerUnit.TeamVal.ID != tc.previous {
					t.Error("team descriptor was sent after the player joined")
				}
				packets = append(packets, hex.EncodeToString(packet))
				return 1
			}

			legacy.AssignPlayerTeamInWorld_4DF3C0(match.Server, player)

			if got := player.PlayerUnit.TeamVal.ID; got != tc.wantTeam ||
				got != 0 && !match.Teams.ContainsLinkedObject_419180(&player.PlayerUnit.TeamVal, got) {
				t.Errorf("player membership = %d, want %d in the match", got, tc.wantTeam)
			}
			if !slices.Equal(packets, tc.wantPackets) {
				t.Errorf("team packets = %v, want %v", packets, tc.wantPackets)
			}
			if activePlayer.PlayerUnit.TeamVal.Has() || active.Teams.Count() != 1 || activeTeam.PrivateTeamID() != 10 ||
				active.Teams.MemberCount(activeTeam) != 0 {
				t.Error("team assignment changed the active match")
			}
			if peer.PlayerUnit.TeamVal.ID != 2 || !match.Teams.ContainsLinkedObject_419180(&peer.PlayerUnit.TeamVal, 2) {
				t.Error("team assignment changed the other player")
			}
		})
	}
}
