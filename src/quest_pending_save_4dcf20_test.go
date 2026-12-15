package opennox

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestPendingQuestHostSaveUsesOriginalReadyOrder_4DCF20(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strMan)}
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	previousPath, previousPending := pendingQuestHostSavePath_75172C, questHostSavePending_751F40
	t.Cleanup(func() {
		noxServer = previousServer
		pendingQuestHostSavePath_75172C, questHostSavePending_751F40 = previousPath, previousPending
	})
	noxServer = s
	questHostSavePending_751F40 = false
	host := s.Players.ByIndRaw(server.HostPlayerIndex)
	host.Active = 1
	host.PlayerInd = 0
	s.applyPendingQuestHostSave_4DCF20()
	if host.Index() != server.HostPlayerIndex {
		t.Fatal("host was not resolved before the pending save check")
	}

	path := filepath.Join(t.TempDir(), "incoming-save.dat")
	if err := os.WriteFile(path, []byte("received save"), 0600); err != nil {
		t.Fatal(err)
	}
	setPendingQuestHostSavePath_4DCEE0(path)
	assertPending := func() {
		t.Helper()
		if !questHostSavePending_751F40 {
			t.Fatal("save was consumed before the host was ready")
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	s.setQuestStartDelay_4D6FB0(1)
	host.StatusFlags = server.PlayerStatusMapReady
	s.applyPendingQuestHostSave_4DCF20()
	assertPending()
	s.setQuestStartDelay_4D6FB0(0)
	host.Active = 0
	s.applyPendingQuestHostSave_4DCF20()
	assertPending()
	host.Active = 1
	host.StatusFlags = 0
	s.applyPendingQuestHostSave_4DCF20()
	assertPending()

	// A missing player unit makes the loader return an error. The original
	// still clears the pending flag and removes the consumed temporary save.
	host.StatusFlags = server.PlayerStatusMapReady
	s.applyPendingQuestHostSave_4DCF20()
	if questHostSavePending_751F40 {
		t.Fatal("save stayed pending after the load attempt")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("consumed save still exists: %v", err)
	}
}
