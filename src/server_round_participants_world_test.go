package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestEliminationCountdownUsesTheMatchParticipants(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousData := noxServer, datapath.Data()
	threshold := memmap.PtrUint32(0x5D4594, 0x5D5328-0x5D4594)
	previousThreshold := *threshold
	t.Cleanup(func() {
		noxServer = previousServer
		datapath.SetData(previousData)
		*threshold = previousThreshold
	})
	*threshold = 2
	dataDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dataDir, "gamedata.yml"), []byte("SuddenDeathCountdown: 5\n"), 0600); err != nil {
		t.Fatal(err)
	}
	datapath.SetData(dataDir)

	for _, tc := range []struct {
		name               string
		activeParticipants int
		activeTeams        bool
		matchTeams         bool
		wantCountdown      bool
	}{
		{name: "own roster is below threshold", activeParticipants: 3, wantCountdown: true},
		{name: "active match uses teams", activeParticipants: 3, activeTeams: true, wantCountdown: true},
		{name: "ticking team match has no lone team member", matchTeams: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := &Server{Server: server.New(nil, nil, nil)}
			match := &Server{Server: server.New(nil, nil, nil)}
			t.Cleanup(active.Server.Close)
			t.Cleanup(match.Server.Close)
			noxServer = active
			active.GameFlags.Flags_5D53A4 = noxflags.GameModeElimination
			match.GameFlags.Flags_5D53A4 = noxflags.GameModeElimination
			match.Elimination.PlayerThreshold_5D5328 = 2
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			if tc.activeTeams {
				active.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
			}
			if tc.matchTeams {
				match.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
			}
			for i := range tc.activeParticipants {
				active.Players.ResetInd(ntype.PlayerInd(i)).Active = 1
			}
			match.Players.ResetInd(0).Active = 1
			if err := match.Balance.Read(); err != nil {
				t.Fatal(err)
			}
			match.maybeStartEliminationCountdown_4D2EA3()
			if got := match.MatchCountdownOverrideActive_40A300(); got != tc.wantCountdown {
				t.Errorf("countdown started = %t, want %t", got, tc.wantCountdown)
			}
			if active.MatchCountdownOverrideActive_40A300() {
				t.Error("secondary match changed the active countdown")
			}
		})
	}
}
