package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestEliminationMatchCountdown_4D2E28(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	noxflags.SetGame(noxflags.GameModeElimination)
	previousGamePlay := noxflags.GetGamePlay()
	noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
	t.Cleanup(func() { noxflags.SetGamePlay(previousGamePlay) })

	s := &Server{Server: server.New(nil, nil, strMan)}
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })
	s.SetTickRate(30)

	dataDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dataDir, "gamedata.yml"), []byte("SuddenDeathCountdown: 16777217\n"), 0600); err != nil {
		t.Fatal(err)
	}
	previousData := datapath.Data()
	datapath.SetData(dataDir)
	t.Cleanup(func() { datapath.SetData(previousData) })
	if err := s.Balance.Read(); err != nil {
		t.Fatal(err)
	}

	graceStart := memmap.PtrUint32(0x5D4594, 0x5D5354-0x5D4594)
	threshold := memmap.PtrUint32(0x5D4594, 0x5D5328-0x5D4594)
	deadline := memmap.PtrUint64(0x5D4594, legacy.MatchTimerDeadlineMillisOffset_5D5320)
	enabled := memmap.PtrUint32(0x587000, legacy.MatchTimerEnabledOffset_588234)
	previousStart, previousThreshold, previousDeadline, previousEnabled := *graceStart, *threshold, *deadline, *enabled
	t.Cleanup(func() {
		*graceStart, *threshold, *deadline, *enabled = previousStart, previousThreshold, previousDeadline, previousEnabled
	})
	*graceStart, *threshold = 10, 3

	first, second := s.Players.ResetInd(0), s.Players.ResetInd(1)
	first.Active, second.Active = 1, 1
	for _, tc := range []struct {
		name           string
		frame          uint32
		firstDeaths    uint32
		secondDeaths   uint32
		startCountdown bool
	}{
		{"grace equality", 610, 1, 0, false},
		{"signed death count", 611, 0x80000000, 0xffffffff, false},
		{"live scan finds later positive count", 611, 0xffffffff, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.SetFrame(tc.frame)
			s.eliminationObserverRulesApplied_74E734 = true
			s.matchCountdownOverride_5D539C = false
			*deadline = 0
			first.DeathCount, second.DeathCount = tc.firstDeaths, tc.secondDeaths

			before := platformTicks()
			s.updateEliminationMatch_4D2E28()
			after := platformTicks()
			if s.matchCountdownOverride_5D539C != tc.startCountdown {
				t.Fatalf("countdown started = %t, want %t", s.matchCountdownOverride_5D539C, tc.startCountdown)
			}
			if tc.startCountdown {
				// Binary32 stores 16777216 seconds. EAX multiplication
				// then leaves 0xe8000000, or -402653184 ms.
				want := before - 402653184
				if *deadline-want > after-before {
					t.Fatalf("deadline = %x, want %x plus elapsed clock ticks", *deadline, want)
				}
			} else if *deadline != 0 {
				t.Fatalf("deadline changed without a countdown: %d", *deadline)
			}
		})
	}
}
