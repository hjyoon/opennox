package opennox

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/platform"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestEliminationCountdownUsesTheMatchBalanceMode(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousData, previousPlatform := noxServer, datapath.Data(), platform.Get()
	t.Cleanup(func() {
		noxServer = previousServer
		datapath.SetData(previousData)
		platform.Set(previousPlatform)
	})
	platform.Set(&frameLimitTestClock{Platform: previousPlatform, now: time.Second})
	now := platformTicks()

	dataDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dataDir, "gamedata.yml"), []byte("SuddenDeathCountdown:\n  SOLO: 21\n  ARENA: 5\n"), 0600); err != nil {
		t.Fatal(err)
	}
	datapath.SetData(dataDir)
	active := &Server{Server: server.New(nil, nil, nil)}
	match := &Server{Server: server.New(nil, nil, nil)}
	t.Cleanup(active.Server.Close)
	t.Cleanup(match.Server.Close)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	if err := match.Balance.Read(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		activeFlags noxflags.GameFlag
		matchFlags  noxflags.GameFlag
		wantMillis  uint64
	}{
		{name: "competitive match beside a campaign", activeFlags: noxflags.GameModeCoop, matchFlags: noxflags.GameModeElimination, wantMillis: 5000},
		{name: "editor match beside an Arena", activeFlags: noxflags.GameModeArena, matchFlags: noxflags.GameModeElimination | noxflags.GameMapEditor, wantMillis: 21000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active.GameFlags.Flags_5D53A4 = tc.activeFlags
			match.GameFlags.Flags_5D53A4 = tc.matchFlags
			match.startEliminationCountdown_4D2F19()
			if deadline := match.MatchTimer.DeadlineMillis(); deadline != now+tc.wantMillis {
				t.Errorf("deadline = %d, want %d", deadline, now+tc.wantMillis)
			}
		})
	}
}
